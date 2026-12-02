package main

import (
	"reflect"
	"testing"
)

// 테이블 주도로 Sum 이 ~ 제약 덕분에 int, 사용자 정의 정수, 실수에서
// 모두 동작하는지 확인합니다. 빈 슬라이스는 zero value 가 나와야 합니다.
func TestSum(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		tests := []struct {
			name string
			in   []int
			want int
		}{
			{"빈 슬라이스", nil, 0},
			{"세 개", []int{1, 2, 3}, 6},
			{"음수 포함", []int{-5, 5, 7}, 7},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := Sum(tc.in); got != tc.want {
					t.Errorf("Sum(%v) = %v, want %v", tc.in, got, tc.want)
				}
			})
		}
	})
	t.Run("사용자 정의 타입", func(t *testing.T) {
		if got := Sum([]ID{4, 5}); got != ID(9) {
			t.Errorf("Sum([]ID) = %v, want 9", got)
		}
		if got := Sum([]Celsius{1.5, 2.5}); got != Celsius(4) {
			t.Errorf("Sum([]Celsius) = %v, want 4", got)
		}
	})
}

// 스택은 LIFO, 큐는 FIFO 이고, 비었을 때 ok 가 false 인지 검증합니다.
func TestStackQueueOrder(t *testing.T) {
	s := NewStack[int]()
	q := &Queue[int]{}
	for i := 1; i <= 3; i++ {
		s.Push(i)
		q.Enqueue(i)
	}
	if got, want := DrainStack(s), []int{3, 2, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("스택 = %v, want %v", got, want)
	}
	if got, want := DrainQueue(q), []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("큐 = %v, want %v", got, want)
	}
	if _, ok := s.Pop(); ok {
		t.Error("빈 스택에서 ok 가 true")
	}
	if _, ok := q.Dequeue(); ok {
		t.Error("빈 큐에서 ok 가 true")
	}
}

// 0 을 실제로 넣은 경우와 빈 경우를 ok 로 구별하는지,
// 포인터 리시버 Push 가 원본을 바꾸는지 확인합니다.
func TestPopZeroValueAndLen(t *testing.T) {
	s := NewStack[int]()
	s.Push(0)
	if s.Len() != 1 {
		t.Fatalf("Len = %d, want 1", s.Len())
	}
	v, ok := s.Pop()
	if v != 0 || !ok {
		t.Errorf("Pop = %v, %v; want 0, true", v, ok)
	}
}

// 명시적 인스턴스화와 Map 의 타입 추론 결과를 검증합니다.
func TestZeroAndMap(t *testing.T) {
	if Zero[int]() != 0 || Zero[string]() != "" {
		t.Error("Zero 가 zero value 를 돌려주지 않음")
	}
	got := Map([]int{1, 2, 3}, func(n int) int { return n * n })
	if want := []int{1, 4, 9}; !reflect.DeepEqual(got, want) {
		t.Errorf("Map = %v, want %v", got, want)
	}
}