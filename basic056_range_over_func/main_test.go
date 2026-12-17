package main

import (
	"slices"
	"testing"
)

// Countdown 과 Filter, Take 를 조합한 결과가 기대와 같은지 테이블로 검증합니다.
// 이터레이터는 slices.Collect 로 슬라이스로 바꿔야 비교하기 쉽습니다.
func TestPipelines(t *testing.T) {
	isEven := func(x int) bool { return x%2 == 0 }
	tests := []struct {
		name string
		got  []int
		want []int
	}{
		{"countdown", slices.Collect(Countdown(3)), []int{3, 2, 1}},
		{"zero", slices.Collect(Countdown(0)), nil},
		{"filter", slices.Collect(Filter(Countdown(6), isEven)), []int{6, 4, 2}},
		{"take", slices.Collect(Take(Countdown(100), 2)), []int{100, 99}},
		{"take 0", slices.Collect(Take(Countdown(5), 0)), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !slices.Equal(tc.got, tc.want) {
				t.Fatalf("got %v, want %v", tc.got, tc.want)
			}
		})
	}
}

// 고친 버전은 break 이후 yield 를 더 부르지 않아야 합니다.
// 호출 횟수는 시간이 아니라 논리적으로 정해지는 값입니다(0, 1 두 번).
func TestGoodCountStopsEarly(t *testing.T) {
	got, produced := RunGood()
	if !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("got %v", got)
	}
	if produced != 2 {
		t.Fatalf("produced = %d, want 2", produced)
	}
}

// SortedPairs 는 키 순서가 항상 같아야 하고, Map 은 타입을 바꿀 수 있어야 하며,
// iter.Pull 은 필요한 만큼만 꺼내야 합니다.
func TestSortedPairsMapAndPull(t *testing.T) {
	var keys []string
	for k := range SortedPairs(map[string]int{"z": 1, "x": 2, "y": 3}) {
		keys = append(keys, k)
	}
	if !slices.Equal(keys, []string{"x", "y", "z"}) {
		t.Fatalf("keys = %v", keys)
	}

	strs := slices.Collect(Map(Countdown(2), func(i int) string { return string(rune('a' + i)) }))
	if !slices.Equal(strs, []string{"c", "b"}) {
		t.Fatalf("strs = %v", strs)
	}

	if got := FirstTwoPulled(Countdown(9)); !slices.Equal(got, []int{9, 8}) {
		t.Fatalf("pull = %v", got)
	}
	if got := FirstTwoPulled(Countdown(1)); !slices.Equal(got, []int{1}) {
		t.Fatalf("pull short = %v", got)
	}
}