# 제네릭 함수 (Generics)

## 한 줄 요약

제네릭은 "타입만 다르고 로직은 같은 코드"를 한 번만 쓰게 해 주는 기능이고, 타입 파라미터에 붙이는 제약(constraint)이 그 타입으로 무엇을 할 수 있는지를 결정합니다.

## 왜 필요한가

Go 1.18 전에는 `[]int` 의 합과 `[]float64` 의 합을 구하려면 함수를 두 번 쓰거나, `interface{}` 로 받아 타입 단언을 하며 컴파일 시점 검사를 포기해야 했습니다. 이 불편은 슬라이스나 맵을 다루는 유틸리티(Map, Filter, 키 추출)에서 특히 컸습니다.

다른 언어는 방식이 다릅니다. Java 는 제네릭을 컴파일 후 지우는 방식(type erasure)이라 실행 중에는 타입 인자를 알 수 없습니다. Python 과 JavaScript 는 동적 타입이라 애초에 이런 문제가 드러나지 않지만, 대신 잘못된 타입이 실행 중에야 발견됩니다. Go 는 정적 타입을 유지하면서 컴파일러가 타입을 검사하게 했고, 구현 쪽에서는 타입 인자별로 코드를 완전히 복제하지 않고 일부를 공유하는 방식을 씁니다.

Go 가 특히 다르게 한 점은 두 가지입니다. 첫째, 제약을 인터페이스로 표현합니다. 새 문법 대신 기존 `interface` 에 타입 집합(`~int | ~float64`)을 쓸 수 있게 확장했습니다. 둘째, 제네릭을 의도적으로 작게 유지했습니다. 메서드에는 타입 파라미터를 붙일 수 없고, 연산자 오버로딩도 없습니다. Go 가 이미 인터페이스로 다형성을 해결해 왔기 때문에, 제네릭은 "인터페이스로 풀기 어려운 경우"에만 쓰라는 뜻입니다.

## 기본 사용

타입 파라미터는 함수 이름 뒤 대괄호에 씁니다. 호출할 때는 보통 타입 인자를 추론합니다.

```go
package main

import "fmt"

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

func main() {
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum[float64]([]float64{1.5, 2.5}))
}
```

`any` 는 "제약 없음"이라 값을 담고 넘기는 것만 가능합니다. `comparable` 은 `==` 와 `!=` 를 허용합니다. 크기 비교가 필요하면 표준 라이브러리의 `cmp.Ordered` 를 씁니다.

```go
package main

import (
	"cmp"
	"fmt"
)

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(Max(3, 7))
	fmt.Println(Max("apple", "pear"))
}
```

제네릭 타입은 메서드를 가질 수 있습니다. 이때 리시버에 `[T]` 를 다시 적습니다.

```go
package main

import "fmt"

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

func main() {
	var s Stack[int]
	s.Push(10)
	v, ok := s.Pop()
	fmt.Println(v, ok)
}
```

빈 스택에서 돌려줄 값은 `var zero T` 로 만듭니다. `nil` 이나 `0` 은 모든 T 에 맞지 않기 때문입니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 제네릭 코드도 타입 검사를 통과했다는 뜻입니다.
- `go run .`: "Celsius 합" 줄을 보세요. 사용자 정의 타입도 `Sum` 에 들어갑니다. 그리고 "실수 버전" 줄에 `comparing uncomparable type` 이 들어간 panic 메시지가 나오고, 바로 아래 "고친 버전" 줄은 `true` 인지 확인하세요.
- `go test -v ./...`: `TestSum`, `TestMax` 아래에 `t.Run` 으로 나뉜 하위 테스트가 줄줄이 PASS 로 찍히는지 보세요.

## 실전에서는 이렇게 쓴다

**1. 슬라이스와 맵 유틸리티.** 표준 라이브러리 `slices`, `maps` 패키지가 대표적입니다. `slices.Contains`, `slices.Sort`, `slices.IndexFunc` 는 모두 제네릭 함수입니다. 직접 Map/Filter 를 짜기 전에 표준에 이미 있는지 먼저 확인하세요.

**2. 타입 안전한 컨테이너.** 스택, 큐, 집합(`map[T]struct{}`), 캐시 같은 자료구조입니다. 예전에는 `interface{}` 에 담고 꺼낼 때 타입 단언을 했지만, `Stack[int]` 는 `string` 을 넣으려 하면 컴파일에서 막힙니다.

**3. 제약을 직접 정의해 쓰는 숫자 연산.** 통계, 측정값 코드에서 `~int | ~float64` 제약을 만들어 단위 타입(`type Celsius float64`)까지 받습니다.

**4. 인터페이스를 쓸 자리.** `sort.Interface`, `io.Reader`, `http.Handler` 처럼 "행동"으로 추상화하는 코드는 제네릭이 아니라 인터페이스입니다. 호출할 메서드가 정해져 있다면 인터페이스가 더 읽기 쉽습니다.

## 흔한 실수

### 1. 제약에서 `~` 를 빼먹는다

```go
// 틀린 코드
package main

type Strict interface {
	int | float64
}

type Celsius float64

func Sum[T Strict](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	_ = Sum([]Celsius{1.5})
}
```

컴파일 오류가 납니다. 메시지는 `Celsius does not satisfy Strict (possibly missing ~ for float64 in Strict)` 와 같은 형태입니다. `float64` 는 정확히 그 타입만 뜻하고, `type Celsius float64` 는 다른 타입이기 때문입니다. `~float64` 는 "밑바탕 타입(underlying type)이 float64 인 모든 타입"입니다.

```go
package main

import "fmt"

type Loose interface {
	~int | ~float64
}

type Celsius float64

func Sum[T Loose](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sum([]Celsius{1.5, 2.5}))
}
```

### 2. comparable 이면 안전하다고 믿는다

`any` 같은 인터페이스 타입도 Go 1.20 부터 `comparable` 을 만족합니다. 그래서 컴파일은 되지만, 안에 들어 있는 동적 값이 슬라이스·맵·함수라면 실행 중에 panic 이 납니다.

```go
// 틀린 코드
package main

import "fmt"

func Contains[T comparable](xs []T, target T) bool {
	for _, x := range xs {
		if x == target {
			return true
		}
	}
	return false
}

func main() {
	xs := []any{[]int{1}}
	fmt.Println(Contains(xs, any([]int{1})))
}
```

실행하면 `panic: runtime error: comparing uncomparable type []int` 이 나옵니다. 컴파일러는 `T = any` 가 `comparable` 을 만족한다고만 확인하고, 실제 값은 실행 중에야 비교되기 때문입니다. 비교 방법을 호출자에게 맡기면 해결됩니다.

```go
package main

import (
	"fmt"
	"slices"
)

func IndexFunc[T any](xs []T, match func(T) bool) int {
	for i, x := range xs {
		if match(x) {
			return i
		}
	}
	return -1
}

func main() {
	xs := []any{[]int{1}, 2}
	idx := IndexFunc(xs, func(v any) bool {
		s, ok := v.([]int)
		return ok && slices.Equal(s, []int{1})
	})
	fmt.Println(idx)
}
```

### 3. `any` 제약인데 연산자를 쓴다

```go
// 틀린 코드
package main

func Add[T any](a, b T) T {
	return a + b
}

func main() {
	_ = Add(1, 2)
}
```

컴파일 오류: `invalid operation: operator + not defined on a (variable of type T constrained by any)`. `any` 는 모든 타입을 허용하므로, 그 모든 타입에 `+` 가 있다고 보장할 수 없습니다. 제약을 좁혀야 합니다.

```go
package main

import "fmt"

type Addable interface {
	~int | ~int64 | ~float64 | ~string
}

func Add[T Addable](a, b T) T {
	return a + b
}

func main() {
	fmt.Println(Add(1, 2))
	fmt.Println(Add("go", "lang"))
}
```

### 4. 메서드에 타입 파라미터를 붙이려 한다

Java 나 C# 에서 하던 `func (b Box[T]) Convert[U any](...)` 는 Go 에서 안 됩니다.

```go
// 틀린 코드
package main

type Box[T any] struct{ v T }

func (b Box[T]) Convert[U any](f func(T) U) U {
	return f(b.v)
}

func main() {}
```

`syntax error: method must have no type parameters` 처럼 문법 오류가 납니다. 메서드는 타입의 일부이고, 타입 인자마다 메서드 집합이 달라지면 인터페이스 만족 여부를 정하기 어려워지기 때문입니다. 일반 함수로 빼면 됩니다.

```go
package main

import "fmt"

type Box[T any] struct{ v T }

func Convert[T, U any](b Box[T], f func(T) U) U {
	return f(b.v)
}

func main() {
	b := Box[int]{v: 21}
	fmt.Println(Convert(b, func(n int) string { return fmt.Sprint(n * 2) }))
}
```

### 5. 인터페이스로 충분한데 제네릭을 쓴다

```go
// 틀린 코드
package main

import "fmt"

type Named interface{ Name() string }

func PrintName[T Named](x T) {
	fmt.Println(x.Name())
}

func main() {}
```

이 코드는 컴파일됩니다. 하지만 `T` 가 하는 일이 없습니다. `func PrintName(x Named)` 와 동작이 같고, 읽는 사람만 더 힘듭니다. 판단 기준은 이렇습니다. 값에 메서드만 호출하면 인터페이스, 입력 타입과 출력 타입이 연결되어야 하면(`[]T` 를 받아 `[]T` 나 `T` 를 돌려주는 경우) 제네릭입니다.

```go
package main

import "fmt"

type Named interface{ Name() string }

type User struct{ name string }

func (u User) Name() string { return u.name }

func PrintName(x Named) {
	fmt.Println(x.Name())
}

func main() {
	PrintName(User{name: "kim"})
}
```

### 6. 타입 추론이 안 되는 호출

반환 타입에만 T 가 나오면 추론이 불가능합니다.

```go
// 틀린 코드
package main

func Zero[T any]() T {
	var z T
	return z
}

func main() {
	v := Zero()
	_ = v
}
```

컴파일 오류: `in call to Zero, cannot infer T`. 이럴 때는 `Zero[int]()` 처럼 타입 인자를 직접 적습니다.

## 주의할 점

- **제네릭이 항상 빠른 것은 아닙니다.** 컴파일러는 모양이 같은 타입들(예: 모든 포인터)의 코드를 공유합니다. 그래서 인터페이스 호출보다 느리거나 빠를 수 있고, 일반론은 없습니다. 병목이라고 생각되면 `go test -bench` 로 직접 재 보세요.
- **zero value 처리.** 타입 파라미터의 zero value 는 `var zero T` 로만 얻습니다. `return nil` 은 T 가 포인터일 때만 맞고, 일반적으로 컴파일 오류가 납니다.
- **제약을 너무 일찍 고정하지 마세요.** `Number` 같은 제약을 직접 만들었다가 `uint8` 이나 `float32` 가 필요해지면 계속 고쳐야 합니다. 표준 `cmp.Ordered` 로 충분한지 먼저 보세요.
- **다른 언어의 습관.** Java 처럼 `List<? extends Number>` 같은 와일드카드는 없고, `T` 에 대한 공변·반변도 없습니다. `[]int` 를 `[]any` 로 넘기는 일도 여전히 안 됩니다.
- **오류 메시지가 길어질 수 있습니다.** 제약을 만족하지 못할 때 메시지가 타입 집합 전체를 나열하기도 합니다. 처음엔 `possibly missing ~` 같은 힌트만 먼저 찾으세요.
- **Go 버전.** 제네릭은 1.18 이상에서만 컴파일되고, `cmp` 패키지와 `slices` 는 1.21 이상, `comparable` 이 인터페이스 타입을 허용하는 것은 1.20 이상입니다. `go.mod` 의 go 버전을 확인하세요.

## 코드로 확인하기

`go run .` 의 출력에서 먼저 "정수 합"과 "Celsius 합"을 봅니다. 같은 `Sum` 이 `int` 와 사용자 정의 타입 `Celsius` 모두에서 작동합니다. `~float64` 덕분입니다.

"실수 버전:" 줄은 `Contains[any]` 가 `[]int` 두 개를 `==` 로 비교하다 panic 이 난 것을 `recover` 로 잡아 출력한 것입니다. 코드는 컴파일이 되었지만 실행 중에 터진다는 점이 핵심입니다. "고친 버전:" 줄은 `ContainsFunc` 와 `slices.Equal` 로 직접 비교해 `true` 를 돌려줍니다.

마지막 "인터페이스로 충분" 줄은 제네릭 없이도 서로 다른 타입(`User`, `Team`)을 한 슬라이스로 다룬다는 점을 보여 줍니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestSum` 은 `int` 와 `Celsius` 를, `TestMax` 는 테이블 주도 방식으로 빈 슬라이스의 `ok=false` 를, `TestStack` 은 LIFO 순서와 빈 스택의 zero value 를 확인합니다. 실수 버전의 panic 은 테스트로 단정하지 않았습니다.

## 연습 문제

1. `Reverse[T any](xs []T) []T` 를 작성해 원본을 바꾸지 않고 뒤집으세요. (힌트: 새 슬라이스를 `make` 로 만드세요.)
2. `Keys[K comparable, V any](m map[K]V) []K` 와 `Values` 를 작성하고, 순서가 매번 달라지는 것을 확인한 뒤 `cmp.Ordered` 로 정렬 버전을 만드세요. (힌트: `slices.Sort` 를 쓰세요.)
3. `Reduce[T, A any](xs []T, init A, f func(A, T) A) A` 를 만들고, 이것으로 `Sum` 과 `Map` 을 다시 구현해 보세요. 그다음 `Reduce` 가 정말 제네릭이어야 하는지, 아니면 구체 함수가 더 나은지 판단해 보세요. (힌트: 입력 타입과 결과 타입이 서로 다른 경우가 있는지 보세요.)

## 더 읽기

- [Go 공식 튜토리얼: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [An Introduction To Generics (Go 블로그)](https://go.dev/blog/intro-generics)
- [When To Use Generics (Go 블로그)](https://go.dev/blog/when-generics)
- [표준 라이브러리 slices 패키지](https://pkg.go.dev/slices)