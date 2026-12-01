package main

import "testing"

// Sum 이 int 와 사용자 정의 타입(Celsius) 모두에서 동작하는지 확인한다.
// ~ 제약이 실제로 효과가 있는지 보는 테스트다.
func TestSum(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		if got := Sum([]int{1, 2, 3}); got != 6 {
			t.Errorf("got %d, want 6", got)
		}
	})
	t.Run("celsius", func(t *testing.T) {
		if got := Sum([]Celsius{1.5, 2.5}); got != 4 {
			t.Errorf("got %v, want 4", got)
		}
	})
	t.Run("empty", func(t *testing.T) {
		if got := Sum([]int{}); got != 0 {
			t.Errorf("got %d, want 0", got)
		}
	})
}

// Max 를 테이블 주도 방식으로 검증한다. 빈 입력의 ok=false 가 핵심이다.
func TestMax(t *testing.T) {
	tests := []struct {
		name   string
		in     []int
		want   int
		wantOK bool
	}{
		{"여러 개", []int{3, 9, 2}, 9, true},
		{"하나", []int{5}, 5, true},
		{"빈 슬라이스", nil, 0, false},
		{"음수", []int{-3, -1, -2}, -1, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Max(tc.in)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("got (%d,%v), want (%d,%v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// Map 과 Filter 가 타입을 바꾸고 걸러내는 결과를 확인한다.
func TestMapFilter(t *testing.T) {
	lens := Map([]string{"a", "bbb"}, func(s string) int { return len(s) })
	if len(lens) != 2 || lens[0] != 1 || lens[1] != 3 {
		t.Errorf("Map 결과 이상: %v", lens)
	}
	odd := Filter([]int{1, 2, 3, 4, 5}, func(n int) bool { return n%2 == 1 })
	if len(odd) != 3 || odd[0] != 1 || odd[2] != 5 {
		t.Errorf("Filter 결과 이상: %v", odd)
	}
}

// Contains 와 고친 버전(ContainsFunc 기반)이 기대대로 동작하는지 확인한다.
func TestContains(t *testing.T) {
	if !Contains([]string{"a", "b"}, "b") {
		t.Error("b 를 찾아야 한다")
	}
	if Contains([]int{1, 2}, 9) {
		t.Error("9 는 없어야 한다")
	}
	if !containsAnyFixed() {
		t.Error("고친 버전은 []int{1} 을 찾아야 한다")
	}
}

// Stack 의 LIFO 순서와 빈 스택의 zero value 반환을 검증한다.
func TestStack(t *testing.T) {
	var s Stack[int]
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("빈 스택 Pop: (%d,%v)", v, ok)
	}
	s.Push(1)
	s.Push(2)
	if v, _ := s.Pop(); v != 2 {
		t.Errorf("got %d, want 2", v)
	}
	if v, _ := s.Pop(); v != 1 {
		t.Errorf("got %d, want 1", v)
	}
}

// SortedKeys 가 항상 정렬된 순서를 돌려주는지 확인한다.
func TestSortedKeys(t *testing.T) {
	got := SortedKeys(map[string]int{"b": 1, "a": 2, "c": 3})
	want := []string{"a", "b", "c"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// 인터페이스 버전 JoinNames 가 서로 다른 타입을 한 슬라이스로 다루는지 확인한다.
func TestJoinNames(t *testing.T) {
	got := JoinNames([]Named{User{"kim"}, Team{"infra"}})
	if got != "kim, infra" {
		t.Errorf("got %q", got)
	}
}