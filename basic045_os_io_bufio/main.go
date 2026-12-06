package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// writeFileSafe 는 파일에 쓰고 Close 에러까지 호출자에게 돌려줍니다.
// 쓰기용 파일은 Close 때 비로소 에러(디스크 가득 참, 네트워크 파일시스템 실패 등)가
// 드러날 수 있어서, defer f.Close() 만 쓰면 "성공"으로 오해한 채 데이터를 잃습니다.
// 그래서 이름 있는 반환값 err 를 defer 안에서 갱신합니다.
func writeFileSafe(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		// 쓰기 자체가 이미 실패했다면 그 에러를 우선 보존합니다.
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = f.Write(data)
	return err
}

// flakyFile 은 Close 에서 항상 실패하는 가짜 파일입니다.
// 실제 디스크 오류는 재현하기 어려우므로 io.WriteCloser 인터페이스로 흉내 냅니다.
type flakyFile struct{ buf strings.Builder }

func (f *flakyFile) Write(p []byte) (int, error) { return f.buf.Write(p) }
func (f *flakyFile) Close() error                { return errors.New("디스크 가득 참(시뮬레이션)") }

// saveBuggy: Close 에러를 버리는 실수 버전.
func saveBuggy(w io.WriteCloser, data []byte) error {
	defer w.Close() // 반환값이 사라집니다
	_, err := w.Write(data)
	return err
}

// saveFixed: Close 에러를 반환값에 합치는 고친 버전.
func saveFixed(w io.WriteCloser, data []byte) (err error) {
	defer func() {
		if cerr := w.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = w.Write(data)
	return err
}

// countLinesBuggy: Scanner 의 Err() 를 확인하지 않는 실수 버전.
// 줄이 너무 길면 Scan 이 조용히 false 를 돌려주고 루프가 끝나 버립니다.
func countLinesBuggy(r io.Reader) int {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	return n
}

// countLinesFixed: 버퍼 한도를 늘리고 Err() 도 확인하는 고친 버전.
func countLinesFixed(r io.Reader, maxLine int) (int, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLine)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

// copyAndHash 는 src 를 dst 로 복사하면서 동시에 SHA-256 을 계산합니다.
// io.Reader/io.Writer 만 알면 되므로 파일·네트워크·메모리 어디에나 붙습니다.
func copyAndHash(dst io.Writer, src io.Reader) (int64, string, error) {
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), src)
	return n, hex.EncodeToString(h.Sum(nil)), err
}

// readHead 는 앞쪽 n 바이트만 읽습니다. 큰 입력을 통째로 메모리에 올리지 않으려는 용도입니다.
func readHead(r io.Reader, n int64) (string, error) {
	b, err := io.ReadAll(io.LimitReader(r, n))
	return string(b), err
}

// writeBuffered 는 bufio.Writer 로 쓴 뒤 디스크 파일 크기를 돌려줍니다.
// flush 가 false 이면 버퍼에 남은 데이터가 파일에 닿지 않는 실수를 재현합니다.
func writeBuffered(path string, lines []string, flush bool) (size int64, err error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	bw := bufio.NewWriter(f)
	for _, l := range lines {
		if _, err = bw.WriteString(l + "\n"); err != nil {
			f.Close()
			return 0, err
		}
	}
	if flush {
		if err = bw.Flush(); err != nil {
			f.Close()
			return 0, err
		}
	}
	if err = f.Close(); err != nil {
		return 0, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// makeLongInput 은 짧은 줄 사이에 기본 한도를 넘는 긴 줄을 끼운 입력을 만듭니다.
func makeLongInput() string {
	return "a\n" + strings.Repeat("x", 70000) + "\nb\n"
}

func demoCloseError() {
	fmt.Println("== Close 에러 ==")
	fmt.Println("실수 버전 결과:", saveBuggy(&flakyFile{}, []byte("hello")))
	fmt.Println("고친 버전 결과:", saveFixed(&flakyFile{}, []byte("hello")))
}

func demoScanner() {
	fmt.Println("== Scanner 줄 길이 한계 ==")
	fmt.Println("실수 버전 줄 수(실제는 3줄):", countLinesBuggy(strings.NewReader(makeLongInput())))
	_, err := countLinesFixed(strings.NewReader(makeLongInput()), 64*1024)
	fmt.Println("한도 그대로 + Err 확인:", err, "/ ErrTooLong 인가:", errors.Is(err, bufio.ErrTooLong))
	n, err := countLinesFixed(strings.NewReader(makeLongInput()), 1<<20)
	fmt.Println("한도 확장:", n, "줄, 에러:", err)
}

func demoFlush(dir string) {
	fmt.Println("== bufio.Writer Flush ==")
	s1, _ := writeBuffered(filepath.Join(dir, "noflush.txt"), []string{"one", "two"}, false)
	s2, _ := writeBuffered(filepath.Join(dir, "flush.txt"), []string{"one", "two"}, true)
	fmt.Println("Flush 안 함, 파일 크기:", s1)
	fmt.Println("Flush 함, 파일 크기:", s2)
}

func demoCompose(dir string) error {
	fmt.Println("== Reader/Writer 조립 ==")
	if err := writeFileSafe(filepath.Join(dir, "a.txt"), []byte("abc")); err != nil {
		return err
	}
	src, err := os.Open(filepath.Join(dir, "a.txt"))
	if err != nil {
		return err
	}
	defer src.Close() // 읽기 전용이라 Close 에러는 무시해도 안전합니다
	var sb strings.Builder
	n, sum, err := copyAndHash(&sb, src)
	fmt.Println("복사한 바이트:", n, "내용:", sb.String(), "sha256 앞 8자:", sum[:8], "에러:", err)
	head, _ := readHead(strings.NewReader("hello, world"), 5)
	fmt.Println("LimitReader 로 앞 5바이트:", head)
	return nil
}

func main() {
	dir, err := os.MkdirTemp("", "iodemo")
	if err != nil {
		fmt.Println("임시 디렉터리 실패:", err)
		return
	}
	defer os.RemoveAll(dir)

	demoCloseError()
	demoScanner()
	demoFlush(dir)
	if err := demoCompose(dir); err != nil {
		fmt.Println("에러:", err)
	}
}