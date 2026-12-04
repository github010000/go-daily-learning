package main

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// 두 이어 붙이기 방식이 같은 문자열을 만드는지 검증한다.
// 성능을 바꾸는 리팩터링이 결과까지 바꾸면 안 되기 때문이다.
func TestConcatSame(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		piece string
	}{
		{"0번", 0, "ab"},
		{"1번", 1, "ab"},
		{"여러 번", 50, "한글"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := strings.Repeat(tc.piece, tc.n)
			if got := concatPlus(tc.n, tc.piece); got != want {
				t.Errorf("concatPlus 불일치")
			}
			if got := concatBuilder(tc.n, tc.piece); got != want {
				t.Errorf("concatBuilder 불일치")
			}
		})
	}
}

// Fields 가 연속 공백·탭·개행을 하나의 구분자로 다루는지 검증한다.
func TestFieldsWords(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"일반", "a b c", []string{"a", "b", "c"}},
		{"연속 공백과 탭", "  go   is\tfun  ", []string{"go", "is", "fun"}},
		{"빈 입력", "   ", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := fieldsWords(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("길이 %d, 기대 %d", len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("%d번 조각 %q, 기대 %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

// parseCSV 가 정상 입력은 숫자로, 잘못된 입력은 원인을 구분할 수 있는 에러로 돌려주는지 검증한다.
func TestParseCSV(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []int
		wantErr error
	}{
		{"정상", "1,2,3", []int{1, 2, 3}, nil},
		{"공백 포함", "1, 2 ,3", []int{1, 2, 3}, nil},
		{"음수와 부호", "-5,+7", []int{-5, 7}, nil},
		{"빈 입력", "  ", nil, nil},
		{"문자 섞임", "1,abc", nil, strconv.ErrSyntax},
		{"빈 칸", "1,,3", nil, strconv.ErrSyntax},
		{"범위 초과", "99999999999999999999", nil, strconv.ErrRange},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseCSV(tc.in)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("에러 %v, 기대 %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("예상 못한 에러: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// TrimPrefix 는 접두사를 한 번만 지우고 TrimLeft 는 문자 집합을 계속 지운다는 점을 검증한다.
func TestTrimLeftVsPrefix(t *testing.T) {
	left, prefix := trimLeftDemo("gogopher", "go")
	if prefix != "gopher" {
		t.Errorf("TrimPrefix 결과 %q", prefix)
	}
	if left != "pher" {
		t.Errorf("TrimLeft 결과 %q", left)
	}
}