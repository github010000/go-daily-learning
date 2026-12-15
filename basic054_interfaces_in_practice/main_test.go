package main

import "testing"

// Greet 이 작은 가짜 구현과 진짜 Store 양쪽에서 같은 규칙으로 동작하는지 검증합니다.
// 인터페이스를 쓰는 이유(테스트에서 가짜로 바꿔 끼우기)를 직접 확인하는 테이블 테스트입니다.
func TestGreet(t *testing.T) {
	real := NewStore()
	real.Put(1, "하늘")

	tests := []struct {
		name string
		g    UserGetter
		id   int
		want string
	}{
		{"가짜 존재", fakeGetter{names: map[int]string{5: "나무"}}, 5, "안녕하세요, 나무님"},
		{"가짜 없음", fakeGetter{names: map[int]string{}}, 5, "누구세요? (id=5)"},
		{"진짜 존재", real, 1, "안녕하세요, 하늘님"},
		{"진짜 없음", real, 2, "누구세요? (id=2)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Greet(tc.g, tc.id); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// Store 의 기본 동작(Put, Delete, List 정렬, Len)을 검증합니다.
// List 가 정렬된 결과를 주는지는 map 순서에 의존하지 않기 위해 중요합니다.
func TestStoreBasics(t *testing.T) {
	s := NewStore()
	s.Put(2, "나")
	s.Put(1, "가")
	s.Put(3, "다")
	got := s.List()
	want := []string{"가", "나", "다"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("List[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	s.Delete(2)
	if s.Len() != 2 {
		t.Errorf("Len = %d, want 2", s.Len())
	}
}

// 고친 버전 lookupGood 은 없을 때 진짜 nil 을, 있을 때 nil 이 아닌 값을 돌려주는지 검증합니다.
func TestLookupGood(t *testing.T) {
	if lookupGood(false) != nil {
		t.Error("false 일 때 nil 이어야 합니다")
	}
	if lookupGood(true) == nil {
		t.Error("true 일 때 nil 이 아니어야 합니다")
	}
}

// 큰 인터페이스용 가짜도 작은 인터페이스와 같은 결과를 내지만, 구현할 메서드가 더 많다는 점을
// 메서드 수가 아니라 동작 동일성으로 확인합니다.
func TestGreetBigSameResult(t *testing.T) {
	f := fakeGetter{names: map[int]string{1: "x"}}
	if Greet(f, 1) != GreetBig(fakeBig{f}, 1) {
		t.Error("결과가 같아야 합니다")
	}
}