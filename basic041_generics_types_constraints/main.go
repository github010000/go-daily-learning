package main

import (
	"fmt"
	"strings"
)

// Stack 은 제네릭 구조체입니다. 요소 타입을 T 로 열어 두면
// int 용, string 용 스택을 따로 복붙하지 않아도 됩니다.
type Stack[T any] struct {
	items []T
}

// NewStack 은 인자에서 T 를 추론할 단서가 없으므로
// 호출할 때 NewStack[int]() 처럼 타입을 직접 적어야 합니다.
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{}
}

// Push 는 포인터 리시버여야 합니다. 값 리시버면 복사본을 고치게 됩니다.
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop 은 (값, ok) 를 돌려줍니다. 빈 스택의 zero value 와
// 실제로 넣은 0 을 구별할 방법이 ok 뿐이기 때문입니다.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	// 포인터 요소를 들고 있으면 GC 가 수거하지 못하므로 비워 둡니다.
	s.items[last] = zero
	s.items = s.items[:last]
	return v, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// Queue 는 같은 방식의 FIFO 구조입니다.
type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	v := q.items[0]
	q.items[0] = zero
	q.items = q.items[1:]
	return v, true
}

func (q *Queue[T]) Len() int { return len(q.items) }

// BadStack 은 「실수한 버전」입니다. Push 가 값 리시버라서
// 복사본의 items 에 append 하고 버립니다. 컴파일은 되지만 원본은 그대로입니다.
type BadStack[T any] struct {
	items []T
}

func (s BadStack[T]) Push(v T) { s.items = append(s.items, v) }
func (s BadStack[T]) Len() int { return len(s.items) }

// Number 의 ~ 는 「기반 타입이 int 인 모든 타입」을 허용합니다.
// ~ 가 없으면 type ID int 같은 사용자 정의 타입이 거부됩니다.
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// 사용자 정의 타입 두 개. 둘 다 ~ 덕분에 Sum 에 넣을 수 있습니다.
type ID int
type Celsius float64

// Zero 는 인자가 없어서 T 를 추론할 수 없는 함수의 예입니다.
func Zero[T any]() T {
	var z T
	return z
}

// Map 은 인자로 T 를, 함수 리터럴의 반환 타입으로 U 를 추론합니다.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// DrainStack 은 스택을 모두 비우며 꺼낸 순서대로 돌려줍니다.
func DrainStack[T any](s *Stack[T]) []T {
	var out []T
	for {
		v, ok := s.Pop()
		if !ok {
			return out
		}
		out = append(out, v)
	}
}

// DrainQueue 는 큐를 모두 비우며 꺼낸 순서대로 돌려줍니다.
func DrainQueue[T any](q *Queue[T]) []T {
	var out []T
	for {
		v, ok := q.Dequeue()
		if !ok {
			return out
		}
		out = append(out, v)
	}
}

func demoStack() {
	s := NewStack[string]() // 타입 인자를 직접 적는다
	s.Push("a")
	s.Push("b")
	s.Push("c")
	fmt.Println("스택 LIFO 순서:", DrainStack(s))
}

func demoQueue() {
	q := &Queue[int]{}
	for i := 1; i <= 3; i++ {
		q.Enqueue(i * 10)
	}
	fmt.Println("큐 FIFO 순서:", DrainQueue(q))
}

func demoConstraint() {
	fmt.Println("Sum([]int):", Sum([]int{1, 2, 3}))
	ids := Sum([]ID{1, 2, 3})
	fmt.Printf("Sum([]ID): %v (타입 %T)\n", ids, ids)
	fmt.Println("Sum([]Celsius):", Sum([]Celsius{1.5, 2.5}))
}

func demoInference() {
	fmt.Printf("Zero[int]() = %v, Zero[string]() = %q\n", Zero[int](), Zero[string]())
	stars := Map([]int{1, 2, 3}, func(n int) string { return strings.Repeat("*", n) })
	fmt.Println("Map 결과(U 는 함수에서 추론):", stars)
}

func demoValueReceiverMistake() {
	var bad BadStack[int]
	bad.Push(1)
	bad.Push(2)
	fmt.Println("실수 버전 (값 리시버) Len:", bad.Len(), "← 2개를 넣었는데도 원본은 그대로")

	good := NewStack[int]()
	good.Push(1)
	good.Push(2)
	fmt.Println("고친 버전 (포인터 리시버) Len:", good.Len())

	// 0 을 넣은 스택과 빈 스택을 ok 로 구별하는 모습
	withZero := NewStack[int]()
	withZero.Push(0)
	v1, ok1 := withZero.Pop()
	v2, ok2 := withZero.Pop()
	fmt.Println("0 을 넣고 꺼냄:", v1, ok1, "/ 빈 스택에서 꺼냄:", v2, ok2)
}

func main() {
	demoStack()
	demoQueue()
	demoConstraint()
	demoInference()
	demoValueReceiverMistake()
}