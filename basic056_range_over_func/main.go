package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Countdown 은 n 부터 1 까지 내려가는 이터레이터입니다.
// yield 가 false 를 돌려주면(호출자가 break 했다는 뜻) 즉시 return 해야 합니다.
func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

// Filter 는 조건을 만족하는 값만 통과시킵니다. 이터레이터끼리 조립하는 전형적인 모양입니다.
func Filter[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			// 안쪽 yield 의 false 도 반드시 바깥으로 전파해야 중단이 끝까지 전달됩니다.
			if pred(v) && !yield(v) {
				return
			}
		}
	}
}

// Map 은 각 값을 변환합니다.
func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Take 는 앞에서 n 개만 꺼냅니다. 무한 이터레이터를 안전하게 자르는 데 씁니다.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count >= n {
				return
			}
		}
	}
}

// SortedPairs 는 맵을 키 순서대로 (키, 값) 쌍으로 내놓는 iter.Seq2 입니다.
// 맵 순회 순서는 매번 달라지므로 키를 정렬해서 결정적으로 만듭니다.
func SortedPairs(m map[string]int) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k, m[k]) {
				return
			}
		}
	}
}

// BadCount 는 실수 버전입니다: yield 의 반환값을 무시합니다.
// produced 는 yield 를 몇 번 호출했는지 세기 위한 카운터입니다.
func BadCount(n int, produced *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			*produced++
			yield(i) // false 여도 계속 돈다 -> 런타임이 panic 을 일으킨다
		}
	}
}

// GoodCount 는 고친 버전입니다: false 를 받으면 바로 멈춥니다.
func GoodCount(n int, produced *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			*produced++
			if !yield(i) {
				return
			}
		}
	}
}

// RunBad 는 실수 버전을 break 와 함께 쓰고, 발생한 panic 메시지를 돌려줍니다.
func RunBad() (got []int, msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	produced := 0
	for v := range BadCount(5, &produced) {
		got = append(got, v)
		if v == 1 {
			break
		}
	}
	return got, ""
}

// RunGood 는 고친 버전을 같은 방식으로 쓰고, 받은 값과 yield 호출 횟수를 돌려줍니다.
func RunGood() (got []int, produced int) {
	for v := range GoodCount(5, &produced) {
		got = append(got, v)
		if v == 1 {
			break
		}
	}
	return got, produced
}

// FirstTwoPulled 는 iter.Pull 로 push 형 이터레이터를 pull 형(next)으로 바꿔 두 개만 꺼냅니다.
func FirstTwoPulled(seq iter.Seq[int]) []int {
	next, stop := iter.Pull(seq)
	defer stop() // 안 부르면 내부 자원이 정리되지 않습니다
	var out []int
	for range 2 {
		v, ok := next()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

func main() {
	fmt.Println("Countdown(5):", slices.Collect(Countdown(5)))

	evens := Filter(Countdown(10), func(x int) bool { return x%2 == 0 })
	squares := Map(evens, func(x int) string { return fmt.Sprintf("%d^2=%d", x, x*x) })
	fmt.Println("짝수만 골라 제곱 표기:", slices.Collect(squares))
	fmt.Println("Take(Countdown(100), 3):", slices.Collect(Take(Countdown(100), 3)))

	xs := []string{"a", "b", "c"}
	for i, v := range slices.All(xs) {
		fmt.Println("slices.All ->", i, v)
	}
	fmt.Println("slices.Values 로 모으기:", slices.Collect(slices.Values(xs)))

	for k, v := range SortedPairs(map[string]int{"b": 2, "a": 1, "c": 3}) {
		fmt.Println("SortedPairs ->", k, v)
	}

	fmt.Println("iter.Pull 로 앞 두 개:", FirstTwoPulled(Countdown(9)))

	got, msg := RunBad()
	fmt.Println("실수 버전: 받은 값", got, "/ panic 발생:", msg)

	got, produced := RunGood()
	fmt.Println("고친 버전: 받은 값", got, "/ yield 호출 횟수", produced)
}