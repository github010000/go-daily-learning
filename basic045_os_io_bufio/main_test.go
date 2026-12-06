package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 긴 줄이 있어도 maxLine 을 넉넉히 주면 모든 줄을 센다는 것,
// 한도가 모자라면 에러로 드러난다는 것을 검증합니다.
func TestCountLinesFixed(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		maxLine int
		want    int
		wantErr bool
	}{
		{"짧은 줄", "a\nb\nc\n", 1024, 3, false},
		{"긴 줄 한도 확장", makeLongInput(), 1 << 20, 3, false},
		{"긴 줄 한도 부족", makeLongInput(), 64 * 1024, 1, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countLinesFixed(strings.NewReader(tc.input), tc.maxLine)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

// writeFileSafe 로 쓴 내용이 그대로 읽히는지 확인합니다(기본 동작).
func TestWriteFileSafe(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.txt")
	if err := writeFileSafe(p, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "hello" {
		t.Errorf("got %q, %v", b, err)
	}
}

// Close 가 실패하면 saveFixed 가 그 에러를 반환해야 합니다.
func TestSaveFixedReturnsCloseError(t *testing.T) {
	err := saveFixed(&flakyFile{}, []byte("data"))
	if err == nil {
		t.Fatal("Close 에러가 전달되어야 합니다")
	}
	if errors.Is(err, os.ErrNotExist) {
		t.Error("엉뚱한 에러입니다")
	}
}

// Flush 를 하면 모든 바이트가 파일에 닿습니다. "one\ntwo\n" 은 8바이트입니다.
func TestWriteBufferedFlush(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.txt")
	size, err := writeBuffered(p, []string{"one", "two"}, true)
	if err != nil || size != 8 {
		t.Errorf("size=%d err=%v", size, err)
	}
}

// 복사된 내용, 바이트 수, 알려진 sha256("abc") 값을 검증합니다.
func TestCopyAndHash(t *testing.T) {
	var sb strings.Builder
	n, sum, err := copyAndHash(&sb, strings.NewReader("abc"))
	if err != nil || n != 3 || sb.String() != "abc" {
		t.Fatalf("n=%d s=%q err=%v", n, sb.String(), err)
	}
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if sum != want {
		t.Errorf("sum = %s", sum)
	}
}

// LimitReader 로 앞부분만 읽히는지 검증합니다.
func TestReadHead(t *testing.T) {
	got, err := readHead(strings.NewReader("hello, world"), 5)
	if err != nil || got != "hello" {
		t.Errorf("got %q, %v", got, err)
	}
}