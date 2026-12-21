package main

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// ageChecked 가 정상 값은 통과시키고, 잘못된 입력은 에러로 돌려주는지 검증한다.
// 에러를 버리는 습관을 고쳤을 때 실제로 실패가 드러나는지 확인하려는 것이다.
func TestAgeChecked(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int
		wantErr bool
	}{
		{"정상", "30", 30, false},
		{"문자", "abc", 0, true},
		{"음수", "-5", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ageChecked(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// %w 로 감싼 에러에서 errors.Is 가 원인과 sentinel 을 찾아내는지 검증한다.
func TestErrorWrapping(t *testing.T) {
	_, err := ageChecked("abc")
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("ErrSyntax 를 찾지 못함: %v", err)
	}
	_, err = findUser(map[string]int{"kim": 1}, "lee")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ErrNotFound 를 찾지 못함: %v", err)
	}
	id, err := findUser(map[string]int{"kim": 1}, "kim")
	if err != nil || id != 1 {
		t.Errorf("id=%d err=%v", id, err)
	}
}

// 중첩 버전과 early return 버전이 동작은 같고 모양만 다르다는 것을 검증한다.
func TestGradeEquivalent(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{-1, "범위 오류"}, {0, "불합격"}, {59, "불합격"},
		{60, "합격"}, {100, "합격"}, {101, "범위 오류"},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.score), func(t *testing.T) {
			if got := gradeEarly(tt.score); got != tt.want {
				t.Errorf("gradeEarly = %q, want %q", got, tt.want)
			}
			if got := gradeNested(tt.score); got != tt.want {
				t.Errorf("gradeNested = %q, want %q", got, tt.want)
			}
		})
	}
}

// 고친 버전들(make 로 만든 map, 함수로 분리한 defer, Clip 한 append,
// 포인터 receiver)이 의도대로 동작하는지 검증한다.
func TestFixedVersions(t *testing.T) {
	t.Run("map", func(t *testing.T) {
		m := countFixed([]string{"a", "b", "a"})
		if m["a"] != 2 || m["b"] != 1 {
			t.Errorf("m = %v", m)
		}
	})
	t.Run("defer 분리", func(t *testing.T) {
		p := &pool{}
		useAllFixed(p, 5)
		if p.maxOpen != 1 || p.open != 0 {
			t.Errorf("maxOpen=%d open=%d", p.maxOpen, p.open)
		}
	})
	t.Run("append 복사", func(t *testing.T) {
		a, b := aliasDemo(appendSafe)
		if a != 1 || b != 2 {
			t.Errorf("a=%d b=%d", a, b)
		}
	})
	t.Run("포인터 receiver", func(t *testing.T) {
		var c Counter
		c.Inc()
		c.Inc()
		if c.n != 2 {
			t.Errorf("n = %d", c.n)
		}
	})
}

// io.Reader 를 받는 함수가 문자열로도 테스트되고, 제로값 Buffer 가
// 바로 쓰이는지 검증한다.
func TestReaderAndZeroValue(t *testing.T) {
	n, err := countLines(strings.NewReader("a\nb\nc\n"))
	if err != nil || n != 3 {
		t.Errorf("n=%d err=%v", n, err)
	}
	if got := zeroValueBuffer(); !strings.HasPrefix(got, "안녕") {
		t.Errorf("got %q", got)
	}
}