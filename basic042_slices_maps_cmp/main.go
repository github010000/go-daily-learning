package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Person 은 여러 기준으로 정렬하는 시연에 쓰는 구조체다.
type Person struct {
	Name string
	Age  int
}

// sortedKeys 는 맵의 키를 정렬된 슬라이스로 돌려준다.
// 맵 순회 순서는 일부러 매번 달라지므로, 출력이나 테스트에 쓰려면 먼저 정렬해야 한다.
func sortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

// unsortedKeys 는 정렬 없이 키를 모은다(실수 버전의 재료). 순서는 실행마다 다를 수 있다.
func unsortedKeys(m map[string]int) []string {
	return slices.Collect(maps.Keys(m))
}

// wordCount 는 공백으로 나눈 단어의 개수를 센다.
func wordCount(text string) map[string]int {
	m := map[string]int{}
	for _, w := range strings.Fields(text) {
		m[w]++
	}
	return m
}

// rankByCount 는 횟수 내림차순, 같으면 이름 오름차순으로 키를 정렬한다.
// cmp.Or 는 첫 번째로 0 이 아닌 값을 고르므로 "1차 기준이 같을 때만 2차 기준" 을 한 줄로 쓸 수 있다.
func rankByCount(m map[string]int) []string {
	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(m[b], m[a]), // 내림차순: a 와 b 를 뒤집는다
			cmp.Compare(a, b),
		)
	})
	return keys
}

// sortPeople 은 나이순, 같으면 이름순으로 정렬한 "복사본" 을 돌려준다.
func sortPeople(ps []Person) []Person {
	out := slices.Clone(ps) // 원본을 건드리지 않기 위해 복사
	slices.SortFunc(out, func(a, b Person) int {
		return cmp.Or(
			cmp.Compare(a.Age, b.Age),
			cmp.Compare(a.Name, b.Name),
		)
	})
	return out
}

// topThreeMistake 는 slices.Sort 가 제자리(in place)에서 정렬한다는 것을 잊은 버전이다.
// 호출한 쪽의 슬라이스 순서까지 바뀐다.
func topThreeMistake(xs []int) []int {
	slices.Sort(xs)
	slices.Reverse(xs)
	return xs[:min(3, len(xs))]
}

// topThreeFixed 는 복사본을 정렬하므로 원본이 그대로 남는다.
func topThreeFixed(xs []int) []int {
	c := slices.Clone(xs)
	slices.SortFunc(c, func(a, b int) int { return cmp.Compare(b, a) })
	return c[:min(3, len(c))]
}

// lookupMistake 는 slices.Index 가 못 찾으면 -1 을 돌려준다는 것을 확인하지 않는다.
func lookupMistake(xs []string, target string) (res string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic 발생:", r)
			res = ""
		}
	}()
	i := slices.Index(xs, target)
	return xs[i]
}

// lookupFixed 는 -1 을 먼저 검사한다.
func lookupFixed(xs []string, target string) (string, bool) {
	i := slices.Index(xs, target)
	if i < 0 {
		return "", false
	}
	return xs[i], true
}

// showBasics 는 자주 쓰는 함수들을 한 번씩 보여 준다.
func showBasics() {
	nums := []int{42, 7, 19, 3, 25}
	fmt.Println("Contains(19):", slices.Contains(nums, 19))
	fmt.Println("Index(25):", slices.Index(nums, 25), " Index(100):", slices.Index(nums, 100))
	fmt.Println("Max/Min:", slices.Max(nums), slices.Min(nums))

	slices.Sort(nums)
	fmt.Println("정렬 후:", nums)
	pos, found := slices.BinarySearch(nums, 19)
	fmt.Println("BinarySearch(19):", pos, found)
	fmt.Println("cmp.Compare(1, 2), (2, 2), (3, 2):", cmp.Compare(1, 2), cmp.Compare(2, 2), cmp.Compare(3, 2))
}

func showMapDemo() {
	m := wordCount("go is fun go is fast go go rust is")
	fmt.Println("[실수 버전] 정렬 없는 키 순서(실행마다 다를 수 있음):", unsortedKeys(m))
	fmt.Println("[고친 버전] 정렬된 키:", sortedKeys(m))
	for _, k := range sortedKeys(m) {
		fmt.Printf("  %s=%d\n", k, m[k])
	}
	fmt.Println("횟수 내림차순:", rankByCount(m))
}

func showSortMistake() {
	a := []int{5, 1, 9, 3, 7}
	fmt.Println("실수 버전 결과:", topThreeMistake(a), "/ 호출 뒤 원본:", a)
	b := []int{5, 1, 9, 3, 7}
	fmt.Println("고친 버전 결과:", topThreeFixed(b), "/ 호출 뒤 원본:", b)
}

func showLookupMistake() {
	names := []string{"kim", "lee", "park"}
	fmt.Println("실수 버전:", lookupMistake(names, "choi"))
	v, ok := lookupFixed(names, "choi")
	fmt.Printf("고친 버전: %q, 찾음=%v\n", v, ok)
}

func main() {
	fmt.Println("== 기본 ==")
	showBasics()
	fmt.Println("== 맵 ==")
	showMapDemo()
	fmt.Println("== 구조체 정렬 ==")
	fmt.Println(sortPeople([]Person{{"kim", 30}, {"lee", 25}, {"an", 30}}))
	fmt.Println("== 실수: 원본이 바뀐다 ==")
	showSortMistake()
	fmt.Println("== 실수: Index 의 -1 ==")
	showLookupMistake()
}