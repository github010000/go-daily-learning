package main

import (
	"errors"
	"strings"
	"testing"
)

// formatRow 가 폭·정밀도·정렬대로 정확히 채우는지 테이블로 검증한다.
// 열 정렬은 눈으로 보기 쉽게 깨지므로 회귀 테스트가 특히 유용하다.
func TestFormatRow(t *testing.T) {
	tests := []struct {
		name string
		in   Item
		want string
	}{
		{"기본", Item{"apple", 1.5, 3}, "apple   |    1.50|   3"},
		{"반올림", Item{"kiwi", 2.0, 12}, "kiwi    |    2.00|  12"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatRow(tc.in); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// flagsDemo 의 각 서식이 문서대로의 문자열을 만드는지 순서대로 검증한다.
func TestFlagsDemo(t *testing.T) {
	want := []string{"  3.14", "0003.142", "+5", "ff", `"hi"`, "gol", "   42", "3.14"}
	got := flagsDemo()
	if len(got) != len(want) {
		t.Fatalf("개수 = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] got %q, want %q", i, got[i], want[i])
		}
	}
}

// writeReport 는 io.Writer 에 쓰므로 strings.Builder 로 출력을 잡아 검증한다.
func TestWriteReport(t *testing.T) {
	var sb strings.Builder
	items := []Item{{"a", 1, 1}, {"b", 2, 2}}
	if err := writeReport(&sb, items); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("줄 수 = %d, want 2", len(lines))
	}
	if !strings.HasPrefix(lines[1], "b       |") {
		t.Errorf("둘째 줄이 예상과 다름: %q", lines[1])
	}
}

// %w 로 감싼 에러는 errors.Is 로 원인을 찾을 수 있어야 한다.
func TestFindWrapped(t *testing.T) {
	err := findWrapped(7)
	if !errors.Is(err, ErrNotFound) {
		t.Error("errors.Is 가 원인을 찾지 못함")
	}
	if err.Error() != "find 7: not found" {
		t.Errorf("메시지 = %q", err.Error())
	}
}

// parseStrict 는 정수 전체가 아니면 에러를 돌려줘야 한다.
func TestParseStrict(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"42", 42, false},
		{" 7 ", 7, false},
		{"12abc", 0, true},
		{"abc", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := parseStrict(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

// Sscan 은 개행을 공백처럼 넘기고, Sscanln 은 개행에서 멈추는 차이를 검증한다.
func TestScanNewline(t *testing.T) {
	a, b, n, err := scanTwo("1\n2")
	if err != nil || n != 2 || a != 1 || b != 2 {
		t.Errorf("Sscan: %d %d n=%d err=%v", a, b, n, err)
	}
	_, _, n, err = scanlnTwo("1\n2")
	if err == nil || n != 1 {
		t.Errorf("Sscanln: n=%d err=%v, 에러와 n=1 을 기대", n, err)
	}
}