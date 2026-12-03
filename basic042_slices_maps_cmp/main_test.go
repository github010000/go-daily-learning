package main

import (
	"reflect"
	"testing"
)

// sortedKeys 가 항상 같은 순서로 키를 돌려주는지 확인한다.
// 맵 순회는 무작위라서, 정렬이 빠지면 이 테스트가 간헐적으로 실패한다.
func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want []string
	}{
		{"세 개", map[string]int{"b": 1, "a": 2, "c": 3}, []string{"a", "b", "c"}},
		{"하나", map[string]int{"x": 1}, []string{"x"}},
		{"빈 맵", map[string]int{}, []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sortedKeys(tc.in)
			if len(got) != len(tc.want) || (len(got) > 0 && !reflect.DeepEqual(got, tc.want)) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// 횟수 내림차순, 같으면 이름 오름차순으로 정렬되는지(cmp.Or 조합) 확인한다.
func TestRankByCount(t *testing.T) {
	m := map[string]int{"go": 3, "c": 1, "rust": 3, "zig": 1}
	want := []string{"go", "rust", "c", "zig"}
	if got := rankByCount(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// sortPeople 이 나이순 -> 이름순으로 정렬하고 원본을 바꾸지 않는지 확인한다.
func TestSortPeople(t *testing.T) {
	in := []Person{{"kim", 30}, {"lee", 25}, {"an", 30}}
	want := []Person{{"lee", 25}, {"an", 30}, {"kim", 30}}
	got := sortPeople(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if in[0].Name != "kim" {
		t.Fatalf("원본이 바뀌었다: %v", in)
	}
}

// topThreeFixed 가 상위 3개를 돌려주면서 원본 순서를 유지하는지 확인한다.
func TestTopThreeFixed(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"일반", []int{5, 1, 9, 3, 7}, []int{9, 7, 5}},
		{"두 개뿐", []int{2, 8}, []int{8, 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := append([]int(nil), tc.in...)
			got := topThreeFixed(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if !reflect.DeepEqual(tc.in, orig) {
				t.Fatalf("원본이 바뀌었다: %v", tc.in)
			}
		})
	}
}

// lookupFixed 가 없는 값에서 panic 대신 false 를 돌려주는지 확인한다.
func TestLookupFixed(t *testing.T) {
	xs := []string{"kim", "lee"}
	tests := []struct {
		target string
		want   string
		ok     bool
	}{
		{"lee", "lee", true},
		{"choi", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.target, func(t *testing.T) {
			got, ok := lookupFixed(xs, tc.target)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("got (%q, %v)", got, ok)
			}
		})
	}
}