package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run 이 stdin·플래그·종료 코드를 올바르게 다루는지 테이블로 검증한다.
// os.Exit 을 부르지 않는 구조라서 프로세스를 띄우지 않고도 확인할 수 있다.
func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		stdin    string
		wantCode int
		wantOut  string
	}{
		{"일치", []string{"go"}, "hello go\nbye\n", 0, "hello go\n"},
		{"불일치", []string{"zzz"}, "hello go\n", 1, ""},
		{"줄 번호", []string{"-n", "go"}, "a\ngo\n", 0, "2:go\n"},
		{"대소문자 무시", []string{"-i", "GO"}, "go\nGo\nx\n", 0, "go\nGo\n"},
		{"개수만", []string{"-c", "a"}, "a\nb\na\n", 0, "2\n"},
		{"패턴 없음", []string{}, "", 2, ""},
		{"모르는 플래그", []string{"-z", "x"}, "", 2, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := run(tc.args, strings.NewReader(tc.stdin), &out, &errb)
			if code != tc.wantCode {
				t.Errorf("종료 코드 = %d, want %d", code, tc.wantCode)
			}
			if out.String() != tc.wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), tc.wantOut)
			}
		})
	}
}

// 파일 입력: 여러 파일이면 파일 이름이 붙고, 없는 파일이 섞이면 종료 코드 2 가 되는지 확인한다.
func TestRunFiles(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("foo\nbar\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("foo2\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("여러 파일", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := run([]string{"foo", a, b}, nil, &out, &errb)
		want := a + ":foo\n" + b + ":foo2\n"
		if code != 0 || out.String() != want {
			t.Errorf("code=%d out=%q want=%q", code, out.String(), want)
		}
	})
	t.Run("없는 파일", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := run([]string{"foo", filepath.Join(dir, "none.txt")}, nil, &out, &errb)
		if code != 2 || errb.Len() == 0 {
			t.Errorf("code=%d stderr=%q", code, errb.String())
		}
	})
}

// 플래그는 위치 인자보다 앞에 둬야 인식된다. 고친 순서만 단정한다.
func TestParseArgsFlagFirst(t *testing.T) {
	o, err := fixedFlagOrder()
	if err != nil {
		t.Fatal(err)
	}
	if !o.ignoreCase || o.pattern != "go" || len(o.files) != 0 {
		t.Errorf("예상과 다른 결과: %+v", o)
	}
}

// Buffer 를 늘린 search 는 64KB 가 넘는 줄도 처리해야 한다.
func TestSearchLongLine(t *testing.T) {
	long := strings.Repeat("a", 70000) + "x\n"
	n, err := search(strings.NewReader(long), "", options{pattern: "x"}, &bytes.Buffer{})
	if err != nil || n != 1 {
		t.Errorf("n=%d err=%v", n, err)
	}
}