package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// grep 관례를 따르는 종료 코드. 셸 스크립트가 $? 로 결과를 구분할 수 있게 한다.
const (
	exitMatch   = 0 // 한 줄 이상 일치
	exitNoMatch = 1 // 오류는 없지만 일치하는 줄이 없음
	exitUsage   = 2 // 잘못된 사용법 또는 입출력 오류
)

type options struct {
	ignoreCase bool
	showNum    bool
	countOnly  bool
	pattern    string
	files      []string
}

var errNoPattern = errors.New("패턴이 필요합니다")

// parseArgs 는 전역 flag.CommandLine 대신 새 FlagSet 을 쓴다.
// ContinueOnError 로 두어야 잘못된 플래그에서도 프로세스가 죽지 않고 에러를 돌려주므로 테스트할 수 있다.
func parseArgs(args []string, stderr io.Writer) (options, error) {
	fs := flag.NewFlagSet("mgrep", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o options
	fs.BoolVar(&o.ignoreCase, "i", false, "대소문자 무시")
	fs.BoolVar(&o.showNum, "n", false, "줄 번호 표시")
	fs.BoolVar(&o.countOnly, "c", false, "일치하는 줄 수만 출력")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() < 1 {
		return options{}, errNoPattern
	}
	o.pattern = fs.Arg(0)
	o.files = fs.Args()[1:]
	return o, nil
}

// search 는 io.Reader 하나만 받는다. 파일이든 stdin 이든 문자열이든 같은 코드로 처리하려는 것이다.
func search(r io.Reader, label string, o options, out io.Writer) (int, error) {
	sc := bufio.NewScanner(r)
	// 기본 한 줄 한도(64KB)를 넘는 줄에서 조용히 멈추지 않도록 한도를 늘린다.
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	pat := o.pattern
	if o.ignoreCase {
		pat = strings.ToLower(pat)
	}
	n, lineNo := 0, 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		hay := line
		if o.ignoreCase {
			hay = strings.ToLower(line)
		}
		if !strings.Contains(hay, pat) {
			continue
		}
		n++
		if o.countOnly {
			continue
		}
		prefix := ""
		if label != "" {
			prefix = label + ":"
		}
		if o.showNum {
			prefix += fmt.Sprintf("%d:", lineNo)
		}
		fmt.Fprintln(out, prefix+line)
	}
	return n, sc.Err()
}

func report(r io.Reader, label string, o options, stdout io.Writer) (int, error) {
	n, err := search(r, label, o, stdout)
	if o.countOnly && err == nil {
		if label != "" {
			fmt.Fprintf(stdout, "%s:%d\n", label, n)
		} else {
			fmt.Fprintln(stdout, n)
		}
	}
	return n, err
}

// searchFile 로 분리한 이유: defer f.Close() 는 함수가 끝날 때 실행되므로
// 반복문 안에서 직접 열면 모든 파일이 끝까지 열려 있게 된다.
func searchFile(path, label string, o options, stdout io.Writer) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return report(f, label, o, stdout)
}

// run 은 os.Args·os.Stdin·os.Exit 에 직접 의존하지 않는다.
// 입력과 출력을 인자로 받아 종료 코드를 돌려주므로 테스트에서 그대로 부를 수 있다.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	o, err := parseArgs(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitMatch
		}
		if errors.Is(err, errNoPattern) {
			fmt.Fprintln(stderr, "mgrep:", err)
		}
		return exitUsage
	}
	total, failed := 0, false
	if len(o.files) == 0 {
		n, err := report(stdin, "", o, stdout)
		total += n
		if err != nil {
			fmt.Fprintln(stderr, "mgrep: stdin:", err)
			failed = true
		}
	}
	for _, path := range o.files {
		label := ""
		if len(o.files) > 1 {
			label = path
		}
		n, err := searchFile(path, label, o, stdout)
		total += n
		if err != nil {
			// 오류 메시지는 stderr 로. stdout 은 파이프로 다음 프로그램에 넘어가기 때문이다.
			fmt.Fprintln(stderr, "mgrep:", err)
			failed = true
		}
	}
	switch {
	case failed:
		return exitUsage
	case total > 0:
		return exitMatch
	default:
		return exitNoMatch
	}
}

// 실수 버전: 위치 인자 뒤에 플래그를 둔다. flag 는 첫 위치 인자에서 파싱을 멈춘다.
func mistakeFlagOrder() (options, error) {
	return parseArgs([]string{"go", "-i"}, io.Discard)
}

// 고친 버전: 플래그를 먼저, 위치 인자를 나중에.
func fixedFlagOrder() (options, error) {
	return parseArgs([]string{"-i", "go"}, io.Discard)
}

// 실수 버전: Buffer 를 늘리지 않은 Scanner. 긴 줄을 만나면 에러를 내고 멈춘다.
func mistakeLongLine(r io.Reader) error {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
	}
	return sc.Err()
}

func demoExitCodes() {
	fmt.Println("== 종료 코드 (stdin 을 문자열로 대신함) ==")
	for _, args := range [][]string{{"go"}, {"zzz"}, {}} {
		var out, errb bytes.Buffer
		code := run(args, strings.NewReader("hello go\nbye\n"), &out, &errb)
		fmt.Printf("인자 %q -> 종료 코드 %d, stdout %q, stderr %q\n", args, code, out.String(), errb.String())
	}
}

func demoFlagOrder() {
	fmt.Println("== 플래그 위치 ==")
	m, _ := mistakeFlagOrder()
	fmt.Printf("실수 버전: ignoreCase=%v, files=%q\n", m.ignoreCase, m.files)
	f, _ := fixedFlagOrder()
	fmt.Printf("고친 버전: ignoreCase=%v, files=%q\n", f.ignoreCase, f.files)
}

func demoLongLine() {
	fmt.Println("== 아주 긴 줄 ==")
	long := strings.Repeat("a", 70000) + "x\n"
	fmt.Println("실수 버전 에러:", mistakeLongLine(strings.NewReader(long)))
	n, err := search(strings.NewReader(long), "", options{pattern: "x"}, io.Discard)
	fmt.Println("고친 버전: 일치", n, "줄, 에러:", err)
}

func demoFiles() {
	fmt.Println("== 임시 파일 ==")
	dir, err := os.MkdirTemp("", "mgrep")
	if err != nil {
		fmt.Println("임시 디렉터리 실패:", err)
		return
	}
	defer os.RemoveAll(dir)
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("foo\nbar\n"), 0o600); err != nil {
		fmt.Println("쓰기 실패:", err)
		return
	}
	if err := os.WriteFile(b, []byte("food\n"), 0o600); err != nil {
		fmt.Println("쓰기 실패:", err)
		return
	}
	var out, errb bytes.Buffer
	code := run([]string{"-n", "foo", a, b, filepath.Join(dir, "none.txt")}, nil, &out, &errb)
	fmt.Println("종료 코드:", code)
	fmt.Print("stdout:\n", strings.ReplaceAll(out.String(), dir, "<tmp>"))
	fmt.Print("stderr:\n", strings.ReplaceAll(errb.String(), dir, "<tmp>"))
}

func main() {
	// 인자가 있으면 진짜 도구로, 없으면 시연 모드로 동작한다(go run . 이 종료 코드 0 으로 끝나게).
	if len(os.Args) > 1 {
		os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	demoExitCodes()
	demoFlagOrder()
	demoLongLine()
	demoFiles()
}