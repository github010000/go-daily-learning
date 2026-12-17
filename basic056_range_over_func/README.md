# 주제 56: range over func — 이터레이터

## 한 줄 요약

Go 1.23 부터 `for range` 에 함수를 넣을 수 있습니다. `iter.Seq[V]` 는 "값을 하나씩 yield 에 넘겨 주는 함수"이고, 그 함수가 **yield 의 반환값(false)을 지키지 않으면** 런타임이 panic 을 일으킵니다.

## 왜 필요한가

컬렉션을 순회하는 문제는 어느 언어에나 있습니다. Python 은 `__iter__` 와 `yield` 제너레이터, JavaScript 는 `Symbol.iterator` 와 `function*`, Java 는 `Iterator` 와 `Iterable` 로 풉니다. 공통점은 순회하는 쪽(for 문)과 순회당하는 쪽(자료구조)을 분리해 준다는 것입니다. Go 1.22 까지는 이 역할을 할 표준이 없어서, 슬라이스를 통째로 만들어 반환하거나, 채널과 고루틴으로 흉내 내거나, `Next()` 메서드를 가진 타입을 각자 만들었습니다. 채널 방식은 고루틴이 새고 느렸습니다.

Go 의 답은 독특합니다. 새 타입이나 새 키워드 없이 **그냥 함수**를 쓰게 했습니다. `func(yield func(V) bool)` 모양의 함수를 `for range` 에 넣으면, 컴파일러가 for 문의 본문을 yield 함수로 바꿔서 이터레이터에 넘겨 줍니다. 즉 이터레이터가 순회를 "밀어 주는(push)" 방식이라 제너레이터처럼 별도 스택이나 고루틴이 필요 없습니다. 대신 대가가 있습니다. 본문에서 `break`, `return`, `panic` 이 일어나면 그 사실이 **yield 가 false 를 반환하는 것**으로 전달되는데, 이터레이터 작성자가 이를 확인하고 멈춰야 합니다. Python 의 제너레이터는 `break` 하면 알아서 멈추지만, Go 의 이터레이터는 작성자가 직접 협조해야 합니다. 이 계약을 어기면 조용히 잘못 도는 대신 런타임이 panic 으로 알려 줍니다.

## 기본 사용

타입은 `iter` 패키지에 두 개 있습니다. `iter.Seq[V]` 는 `func(yield func(V) bool)`, `iter.Seq2[K, V]` 는 `func(yield func(K, V) bool)` 입니다.

```go
package main

import (
	"fmt"
	"iter"
)

func Up(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) { // false 면 호출자가 break 한 것
				return
			}
		}
	}
}

func main() {
	for v := range Up(10) {
		if v == 3 {
			break
		}
		fmt.Println(v)
	}
}
```

표준 라이브러리가 이미 많이 제공합니다.

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	xs := []string{"a", "b"}
	for i, v := range slices.All(xs) { // (인덱스, 값)
		fmt.Println(i, v)
	}
	vals := slices.Collect(slices.Values(xs)) // 값만, 다시 슬라이스로
	keys := slices.Sorted(maps.Keys(map[string]int{"b": 1, "a": 2}))
	fmt.Println(vals, keys)
}
```

- `slices.All`, `slices.Values`, `slices.Backward`: 슬라이스를 이터레이터로
- `slices.Collect`, `slices.Sorted`: 이터레이터를 슬라이스로
- `maps.Keys`, `maps.Values`, `maps.All`: 맵을 이터레이터로 (순서는 무작위)
- `iter.Pull`: push 형을 `next()`/`stop()` 형으로 변환

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. go.mod 의 go 버전이 1.23 미만이면 여기서 range over func 오류가 납니다.
- `go run .`: 마지막 두 줄을 비교하세요. 실수 버전은 panic 메시지가 찍히고, 고친 버전은 값 `[0 1]` 과 yield 호출 횟수가 찍힙니다. 프로그램은 종료 코드 0 으로 끝납니다.
- `go test -v ./...`: `TestPipelines` 의 하위 테스트들과 나머지 두 테스트가 PASS 로 나오면 됩니다.

## 실전에서는 이렇게 쓴다

**1. 자료구조가 순회 방법을 내놓는 메서드.** 트리, 연결 리스트, 캐시 같은 타입이 `func (t *Tree) All() iter.Seq[int]` 를 제공합니다. 호출하는 쪽은 `for v := range t.All()` 만 쓰면 되고 내부 구조는 숨겨집니다. 표준 라이브러리의 `slices`, `maps` 패키지가 정확히 이 관용구입니다. 예전에 `[]K` 를 만들어 반환하던 자리에 `iter.Seq[K]` 를 반환하는 식입니다.

**2. 지연 평가 파이프라인.** 이 예제의 `Filter`, `Map`, `Take` 처럼 이터레이터를 받아 이터레이터를 돌려주는 함수를 이어 붙입니다. 중간 슬라이스를 만들지 않고, 마지막에 `slices.Collect` 로 한 번만 모읍니다. 큰 파일을 줄 단위로 읽어 필터링하는 CLI 에서 특히 유용합니다. 무한 순서(피보나치 등)도 `Take` 로 안전하게 자를 수 있습니다.

**3. 정렬된 맵 순회.** `for k := range slices.Sorted(maps.Keys(m))` 는 Go 1.23 이후 맵을 결정적 순서로 출력할 때 가장 흔한 한 줄입니다. 테스트 출력이나 로그를 안정적으로 만들 때 씁니다.

## 흔한 실수

### 1. yield 의 반환값을 무시한다

```go
// 틀린 코드
func BadCount(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			yield(i) // 반환값을 버렸다
		}
	}
}
```

이 이터레이터를 `for v := range BadCount(5) { if v == 1 { break } }` 처럼 쓰면 `break` 이후에도 이터레이터가 yield 를 또 호출합니다. 런타임이 이를 감지해 panic 을 일으키는데, 메시지는 "range function continued iteration after function for loop body returned false" 와 같은 취지입니다(정확한 문구는 `go run .` 으로 확인하세요). 끝까지 도는 경우에는 아무 문제가 없어서, **break 하는 호출자가 나타나는 날에야** 터지는 것이 위험합니다. 이유는 for 본문이 yield 함수가 되고, 본문이 false 를 돌려준 뒤에는 다시 호출될 수 없기 때문입니다. 고치려면 항상 확인합니다.

```go
package main

import "iter"

func GoodCount(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for v := range GoodCount(5) {
		if v == 1 {
			break
		}
	}
}
```

### 2. Seq 에 변수를 두 개 쓴다

```go
// 틀린 코드
func main() {
	for i, v := range Countdown(3) { // Countdown 은 iter.Seq[int]
		_, _ = i, v
	}
}
```

컴파일 오류가 납니다. 메시지는 대략 "range over Countdown(3) ... permits only one iteration variable" 입니다. `iter.Seq` 는 값이 하나이고, 인덱스와 값 두 개가 필요하면 `iter.Seq2` 를 만들어야 합니다. 고치려면 `for v := range Countdown(3)` 로 쓰거나, 인덱스가 필요하면 `slices.All` 처럼 `Seq2` 를 쓰세요.

### 3. slices.All 과 slices.Values 를 헷갈린다

```go
// 틀린 코드
func main() {
	xs := []string{"x", "y"}
	for v := range slices.All(xs) {
		fmt.Println(v) // x 가 아니라 0, 1 이 찍힌다
	}
}
```

`slices.All` 은 `Seq2[int, E]` 이고, 변수를 하나만 받으면 **첫 번째 값(인덱스)** 을 받습니다. 컴파일은 되지만 인덱스가 출력됩니다. `for range` 가 슬라이스에서 하나만 받으면 인덱스를 주는 규칙과 같은 것입니다. 값만 원하면 `slices.Values(xs)` 를 쓰세요.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	xs := []string{"x", "y"}
	for v := range slices.Values(xs) {
		fmt.Println(v)
	}
}
```

### 4. go.mod 의 go 버전이 낮다

```go
// 틀린 코드 (go.mod 에 go 1.22 라고 적힌 경우)
func main() {
	for v := range Countdown(3) {
		_ = v
	}
}
```

"cannot range over Countdown(3) ... requires go1.23 or later" 계열의 오류가 납니다. 툴체인이 1.23 이상이어도 **go.mod 의 `go` 줄**이 기준입니다. `go 1.23` 이상으로 올리세요. 오래된 프로젝트에 새 문법을 쓸 때 가장 먼저 만나는 오류입니다.

### 5. maps.Keys 의 순서를 믿는다

```go
// 틀린 코드
func main() {
	m := map[string]int{"b": 1, "a": 2, "c": 3}
	fmt.Println(slices.Collect(maps.Keys(m))) // 실행할 때마다 순서가 다를 수 있다
}
```

`maps.Keys` 는 맵 순회 순서를 그대로 따르므로 무작위입니다. 테스트가 가끔 실패하는 원인이 됩니다. `slices.Sorted(maps.Keys(m))` 로 정렬하세요.

### 6. 이터레이터를 한 번만 쓸 수 있다고 착각하거나, 반대로 여러 번 쓸 수 있다고 착각한다

`iter.Seq` 는 그냥 함수이므로 보통은 **호출할 때마다 처음부터** 다시 돕니다. 하지만 내부에서 파일이나 네트워크 스트림을 읽는 이터레이터는 두 번째 순회에서 비어 있을 수 있습니다. 문서 주석에 "한 번만 순회 가능" 여부를 적어 두세요.

## 주의할 점

- **중단은 호출자가 아니라 작성자의 책임입니다.** 중첩 이터레이터(`Filter` 안에서 `range seq`)에서는 안쪽 yield 가 false 를 주면 바깥도 return 해야 합니다. 이 예제의 `Filter` 가 `pred(v) && !yield(v)` 로 그것을 처리합니다.
- **정리 코드는 defer 로.** 이터레이터 안에서 파일을 열었다면 `defer f.Close()` 를 쓰세요. 호출자가 break 해도 이터레이터 함수는 정상 return 하므로 defer 가 실행됩니다. 단, yield 를 부르다 for 본문에서 panic 이 나도 defer 는 돕니다.
- **iter.Pull 은 반드시 stop 을 부릅니다.** `next, stop := iter.Pull(seq)` 뒤에 `defer stop()` 을 습관으로 넣으세요. 안 부르면 내부 자원이 정리되지 않습니다. 또 Pull 은 push 방식보다 비쌉니다. 한 번에 한 쌍씩 맞춰 읽어야 할 때(두 시퀀스 병합 등)만 쓰세요.
- **Go 1.22 의 루프 변수 규칙과 함께 생각하세요.** 1.22 부터 for 의 변수는 반복마다 새로 만들어지므로, 본문에서 클로저로 캡처해도 이전처럼 값이 겹치지 않습니다. range over func 도 같은 규칙입니다.
- **성능.** 이터레이터는 클로저 호출이므로 단순 슬라이스 순회보다 보통 약간 느립니다. 컴파일러가 인라인하면 차이가 줄지만 보장은 아닙니다. 핫 루프라면 벤치마크로 확인하세요.
- **goto, defer 등 제어 흐름은 본문에서도 정상 동작합니다.** `return`, `break label`, `continue` 가 모두 호출자 기준으로 동작하도록 컴파일러가 바꿔 줍니다. 그래서 "본문이 함수로 바뀐다"는 사실을 평소에는 의식하지 않아도 됩니다.

## 코드로 확인하기

`go run .` 의 출력은 위에서부터 읽습니다. 앞쪽은 `Countdown`, `Filter`, `Map`, `Take`, `slices.All`, `SortedPairs`, `iter.Pull` 의 정상 동작입니다. 핵심은 마지막 두 줄입니다.

- **실수 버전**: `BadCount` 는 yield 의 false 를 무시합니다. 호출자가 값 1 에서 `break` 하자마자 이터레이터가 yield 를 한 번 더 부르고, 런타임 panic 이 나서 `recover` 가 메시지를 잡아 출력합니다. 그래서 "받은 값" 은 break 전까지의 것만 보입니다.
- **고친 버전**: `GoodCount` 는 false 를 받으면 return 합니다. 받은 값은 `[0 1]` 이고 yield 호출 횟수는 2 입니다. 즉 break 뒤에는 더 만들지 않습니다.

`main_test.go` 는 실수 버전을 단정하지 않고, 고친 버전과 기본 동작만 검증합니다.

- `TestPipelines`: 테이블 주도 + `t.Run` 으로 Countdown, Filter, Take 의 결과 확인
- `TestGoodCountStopsEarly`: break 후 yield 호출이 2 번에서 멈추는지 확인
- `TestSortedPairsMapAndPull`: 맵 키 정렬, 타입 변환, `iter.Pull` 확인

## 연습 문제

1. `Skip[T any](seq iter.Seq[T], n int) iter.Seq[T]` 를 만들어 앞의 n 개를 건너뛰세요. 힌트: 카운터를 두고 `range seq` 안에서 건너뛰되, yield 의 false 는 꼭 전파합니다.
2. 이진 트리 타입에 중위 순회 `func (t *Tree) All() iter.Seq[int]` 를 구현하세요. 힌트: 재귀 헬퍼가 `bool` 을 반환하게 해서 false 가 위로 전파되게 합니다.
3. 두 `iter.Seq[int]` 를 짝지어 `iter.Seq2[int, int]` 로 만드는 `Zip` 을 `iter.Pull` 로 구현하세요. 힌트: 각각 `Pull` 로 만들고 `defer stop()` 을 둘 다 넣고, 어느 쪽이든 `ok` 가 false 면 종료합니다.

## 더 읽기

- Range Over Function Types (공식 블로그): https://go.dev/blog/range-functions
- iter 패키지 문서: https://pkg.go.dev/iter
- slices 패키지 문서: https://pkg.go.dev/slices
- maps 패키지 문서: https://pkg.go.dev/maps