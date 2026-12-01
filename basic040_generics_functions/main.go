package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Number 제약: ~ 를 붙여야 type Celsius float64 같은 "새로 정의한 타입"도 받는다.
// ~ 가 없으면 float64 정확히 그 타입만 허용되어 사용자 정의 타입이 거부된다.
type Number interface {
	~int | ~int64 | ~float64
}

// Celsius 는 ~float64 제약을 통과하는지 보여 주기 위한 사용자 정의 타입이다.
type Celsius float64

// Sum 은 제약 Number 덕분에 += 연산을 쓸 수 있다.
// any 로는 + 가 허용되는지 컴파일러가 알 수 없어서 제약이 필요하다.
func Sum[T Number](xs []T) T {
	var total T // 타입 파라미터의 zero value 는 var 로 얻는다
	for _, x := range xs {
		total += x
	}
	return total
}

// Map 은 T 를 U 로 바꾼다. 호출할 때 타입 인자는 대개 추론되어 생략된다.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Filter 는 조건을 만족하는 원소만 새 슬라이스로 모은다.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Max 는 cmp.Ordered 제약으로 < 비교를 쓴다. 빈 슬라이스면 ok 가 false.
func Max[T cmp.Ordered](xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	best := xs[0]
	for _, x := range xs[1:] {
		if x > best {
			best = x
		}
	}
	return best, true
}

// Contains 는 == 가 필요하므로 comparable 제약을 쓴다.
func Contains[T comparable](xs []T, target T) bool {
	for _, x := range xs {
		if x == target {
			return true
		}
	}
	return false
}

// ContainsFunc 는 == 대신 호출자가 준 함수로 비교한다.
// 비교 불가능한 타입도 다룰 수 있어 comparable 의 함정을 피한다.
func ContainsFunc[T any](xs []T, match func(T) bool) bool {
	for _, x := range xs {
		if match(x) {
			return true
		}
	}
	return false
}

// SortedKeys 는 맵 키를 정렬해 돌려준다. 맵 순회 순서는 매번 달라지기 때문이다.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Stack 은 제네릭 타입이다. 메서드는 타입 파라미터를 받을 수만 있고 새로 만들 수는 없다.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

// containsAnyMistake 는 실수 버전이다.
// comparable 은 컴파일 때 통과해도, any 로 인스턴스화하면 실행 중에 panic 이 날 수 있다.
func containsAnyMistake() (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint("panic 발생: ", r)
		}
	}()
	xs := []any{[]int{1}}
	found := Contains(xs, any([]int{1}))
	return fmt.Sprint("panic 없음, 결과: ", found)
}

// containsAnyFixed 는 고친 버전이다. 비교 방법을 함수로 받아서 panic 이 나지 않는다.
func containsAnyFixed() bool {
	xs := []any{[]int{1}, 2}
	return ContainsFunc(xs, func(v any) bool {
		s, ok := v.([]int)
		return ok && slices.Equal(s, []int{1})
	})
}

// Named 는 인터페이스만으로 충분한 경우를 보여 준다.
type Named interface {
	Name() string
}

type User struct{ name string }
type Team struct{ title string }

func (u User) Name() string { return u.name }
func (t Team) Name() string { return t.title }

// JoinNames 는 제네릭이 필요 없다. 메서드만 호출하므로 인터페이스가 더 단순하다.
func JoinNames(xs []Named) string {
	names := make([]string, 0, len(xs))
	for _, x := range xs {
		names = append(names, x.Name())
	}
	return strings.Join(names, ", ")
}

func demoBasic() {
	fmt.Println("정수 합:", Sum([]int{1, 2, 3}))
	fmt.Println("Celsius 합:", Sum([]Celsius{1.5, 2.5}))
	lens := Map([]string{"go", "generic"}, func(s string) int { return len(s) })
	fmt.Println("문자열 길이:", lens)
	even := Filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
	fmt.Println("짝수만:", even)
	best, ok := Max([]string{"pear", "apple", "zebra"})
	fmt.Println("최댓값:", best, ok)
	fmt.Println("정렬된 키:", SortedKeys(map[string]int{"b": 2, "a": 1, "c": 3}))
}

func demoStack() {
	var s Stack[string]
	s.Push("first")
	s.Push("second")
	top, _ := s.Pop()
	fmt.Println("Pop:", top)
}

func demoMistake() {
	fmt.Println("실수 버전:", containsAnyMistake())
	fmt.Println("고친 버전:", containsAnyFixed())
}

func demoInterface() {
	fmt.Println("인터페이스로 충분:", JoinNames([]Named{User{"kim"}, Team{"infra"}}))
}

func main() {
	demoBasic()
	demoStack()
	demoMistake()
	demoInterface()
}