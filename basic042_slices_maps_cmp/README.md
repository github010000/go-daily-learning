## 한 줄 요약

슬라이스와 맵을 다루는 일상 작업(정렬, 검색, 키 모으기, 비교)은 이제 `slices`, `maps`, `cmp` 패키지가 제네릭으로 해 주므로, 예전의 `sort.Ints`·`sort.Slice` 와 직접 짠 반복문을 대부분 대체할 수 있다. 이 자료는 Go 1.23 이상을 기준으로 한다.

## 왜 필요한가

Python 에는 `sorted(xs)`, `x in xs`, `xs.index(x)` 가 있고, JavaScript 에는 `includes`, `indexOf`, `sort` 가 있으며, Java 에는 `Collections.sort`, `List.contains` 가 있다. Go 는 오랫동안 이런 것이 없었다. 제네릭이 없던 시절에는 요소 타입마다 함수를 따로 만들어야 했기 때문이다. 그래서 `sort.Ints`, `sort.Strings`, `sort.Float64s` 가 따로 있었고, 그 밖의 타입은 `sort.Slice(xs, func(i, j int) bool)` 에 인덱스 기반 비교 함수를 넘겼다. 특정 값이 들어 있는지 확인하는 `contains` 는 프로젝트마다 직접 작성했다.

Go 1.18 에서 제네릭이 들어오고, 1.21 에서 `slices`, `maps`, `cmp` 가 표준 라이브러리에 추가되었다. 1.23 에서는 이터레이터가 들어와 `maps.Keys` 가 슬라이스가 아니라 이터레이터를 돌려주게 되었다. Go 의 설계 방향이 눈에 띄는데, 이 함수들은 메서드가 아니라 일반 함수다. `xs.Sort()` 라고 쓰지 않고 `slices.Sort(xs)` 라고 쓴다. 슬라이스는 내장 타입이라 메서드를 붙일 수 없고, 언어에 마법을 더하기보다 라이브러리로 해결한다는 Go 의 선택이다.

또 하나 다른 점은 비교 함수의 모양이다. `sort.Slice` 의 `less(i, j int) bool` 은 인덱스를 받아서 슬라이스를 클로저로 잡아야 했고, 실수하기 쉬웠다. `slices.SortFunc` 의 `cmp(a, b T) int` 는 값을 직접 받고, 음수·0·양수로 순서를 말한다. C 의 `strcmp`, Java 의 `Comparator`, Python 의 `cmp_to_key` 와 같은 계열이다. `cmp.Compare` 가 이 규칙을 따르는 기본 비교를 제공한다.

## 기본 사용

정렬과 검색은 이렇게 쓴다.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	xs := []int{42, 7, 19, 3}
	slices.Sort(xs)                          // 제자리 정렬. 원본이 바뀐다
	fmt.Println(xs)
	fmt.Println(slices.Contains(xs, 19))     // true
	fmt.Println(slices.Index(xs, 100))       // 없으면 -1
	pos, found := slices.BinarySearch(xs, 19) // 정렬된 슬라이스에서만 의미가 있다
	fmt.Println(pos, found)
}
```

맵의 키를 정렬된 순서로 순회하는 관용구는 한 줄이다.

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Println(k, m[k])
	}
}
```

`maps.Keys` 는 슬라이스가 아니라 이터레이터(`iter.Seq`)를 돌려준다. 슬라이스가 필요하면 `slices.Collect`, 모으면서 정렬까지 하려면 `slices.Sorted` 를 쓴다.

구조체는 `slices.SortFunc` 와 `cmp.Compare` 를 조합하고, 기준이 여러 개면 `cmp.Or` 로 잇는다.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type P struct {
	Name string
	Age  int
}

func main() {
	ps := []P{{"kim", 30}, {"lee", 25}, {"an", 30}}
	slices.SortFunc(ps, func(a, b P) int {
		return cmp.Or(cmp.Compare(a.Age, b.Age), cmp.Compare(a.Name, b.Name))
	})
	fmt.Println(ps)
}
```

`cmp.Or` 는 인자 중 처음으로 0 이 아닌 값을 돌려준다. 나이가 같아서 첫 비교가 0 이면 다음 비교로 넘어간다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상이다. 컴파일 오류가 있으면 여기서 먼저 드러난다. `go.mod` 의 go 버전이 1.23 이상인지 확인하자.
- `go run .`: 「실수 버전」 줄과 「고친 버전」 줄을 비교한다. 정렬 없는 키 순서 줄은 실행할 때마다 달라질 수 있다. 그리고 실수 버전 뒤의 "호출 뒤 원본" 이 바뀌어 있는지, `panic 발생:` 줄에 어떤 메시지가 찍히는지 본다.
- `go test -v ./...`: `TestSortedKeys` 등 각 테스트와 하위 테스트(`t.Run`)가 `PASS` 로 나오는지 본다. 순서가 무작위인 맵을 다루는데도 테스트가 항상 통과한다는 점이 요점이다.

## 실전에서는 이렇게 쓴다

**1. 결정적인 출력 만들기.** 설정, 메트릭, 로그를 맵에서 뽑아 출력할 때는 키를 정렬하고 순회한다. 출력이 실행마다 달라지면 테스트와 diff 가 모두 불안정해진다. `encoding/json` 이 맵을 직렬화할 때 키를 정렬하는 것도 같은 이유다. 직접 만든 출력에는 `slices.Sorted(maps.Keys(m))` 를 쓰자.

**2. 구조체 목록 정렬 후 이진 검색.** API 응답이나 DB 결과를 정렬할 때 `slices.SortFunc` 와 `cmp.Or` 를 쓴다. 기준이 늘어도 `cmp.Or` 인자만 추가하면 된다. 이진 검색은 `slices.BinarySearchFunc` 가 대응한다. 비교 기준을 정렬과 똑같이 맞추는 것이 전부다.

**3. 허용 목록 검사와 중복 제거.** `slices.Contains(allowedMethods, r.Method)` 는 HTTP 핸들러에서 흔한 한 줄이다. 중복 제거는 `slices.Sort(xs)` 뒤에 `xs = slices.Compact(xs)` 를 쓰는 관용구다. `Compact` 는 인접한 같은 값만 지우므로 정렬이 먼저다.

**4. 복사와 비교.** 슬라이스를 반환하기 전에 `slices.Clone` 으로 복사해 내부 상태가 새어 나가지 않게 하고, 테스트에서는 `slices.Equal` 이나 `maps.Equal` 로 비교한다. 이렇게 하면 `reflect.DeepEqual` 보다 의도가 분명하고 빠르다.

## 흔한 실수

### 1. 정렬이 원본을 바꾸는 줄 모른다

```go
// 틀린 코드
package main

import (
	"fmt"
	"slices"
)

func top(xs []int) []int {
	slices.Sort(xs)
	slices.Reverse(xs)
	return xs[:3]
}

func main() {
	data := []int{5, 1, 9, 3, 7}
	fmt.Println(top(data), data) // data 가 정렬된 채로 남는다
}
```

컴파일도 되고 에러도 없다. 하지만 호출한 쪽의 `data` 순서가 `[9 7 5 3 1]` 처럼 바뀌어 버린다. `slices.Sort`, `Reverse`, `SortFunc` 는 모두 제자리에서 동작하고 슬라이스는 같은 배열을 공유하기 때문이다. 입력으로 받은 슬라이스를 함수가 몰래 바꾸면 호출자의 다른 코드가 깨진다. 복사본을 정렬하자.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
)

func top(xs []int) []int {
	c := slices.Clone(xs)
	slices.SortFunc(c, func(a, b int) int { return cmp.Compare(b, a) })
	return c[:min(3, len(c))]
}

func main() {
	data := []int{5, 1, 9, 3, 7}
	fmt.Println(top(data), data)
}
```

### 2. slices.Index 의 -1 을 검사하지 않는다

```go
// 틀린 코드
package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"kim", "lee"}
	i := slices.Index(names, "choi")
	fmt.Println(names[i])
}
```

실행하면 `panic: runtime error: index out of range [-1]` 이 난다. `Index` 는 못 찾았을 때 error 가 아니라 `-1` 을 돌려주는데, Python 의 `list.index` 가 `ValueError` 를 내는 것과 다르다. 다른 언어에서 오면 예외로 알려 줄 거라 믿기 쉽다. 단순히 포함 여부만 알고 싶다면 `Contains` 를, 위치가 필요하면 `-1` 검사를 해야 한다.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"kim", "lee"}
	if i := slices.Index(names, "choi"); i >= 0 {
		fmt.Println(names[i])
	} else {
		fmt.Println("없음")
	}
}
```

### 3. maps.Keys 결과를 슬라이스로 착각한다

```go
// 틀린 코드
package main

import (
	"maps"
	"sort"
)

func main() {
	m := map[string]int{"b": 2, "a": 1}
	keys := maps.Keys(m)
	sort.Strings(keys)
}
```

Go 1.23 이상에서는 `keys` 가 `iter.Seq[string]` 타입이라 `sort.Strings` 에 넘길 수 없다는 컴파일 오류가 난다(`cannot use keys ... as []string value in argument to sort.Strings` 형태). 1.21 시절 예제 글을 보고 따라 하면 만나는 오류다. 당시 `maps` 는 `golang.org/x/exp/maps` 에 있었고 슬라이스를 돌려줬다. 지금은 이터레이터를 슬라이스로 바꾸는 `slices.Collect`, 또는 정렬까지 하는 `slices.Sorted` 를 쓴다.

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	m := map[string]int{"b": 2, "a": 1}
	keys := slices.Sorted(maps.Keys(m))
	fmt.Println(keys)
}
```

### 4. SortFunc 의 비교 함수가 bool 을 돌려준다

```go
// 틀린 코드
package main

import "slices"

func main() {
	xs := []int{3, 1, 2}
	slices.SortFunc(xs, func(a, b int) bool { return a < b })
}
```

`sort.Slice` 의 `less` 에 익숙하면 이렇게 쓴다. 컴파일 오류가 나며, 함수 타입이 `func(a, b int) int` 여야 한다는 내용이다. `SortFunc` 는 "작다" 가 아니라 음수·0·양수로 세 가지 결과를 돌려주는 함수를 요구한다. 가장 쉬운 해결은 `cmp.Compare` 다.

```go
package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	xs := []int{3, 1, 2}
	slices.SortFunc(xs, cmp.Compare[int])
	fmt.Println(xs)
}
```

### 5. 맵 순회 순서에 기댄다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	for k, v := range m {
		fmt.Println(k, v) // 실행마다 순서가 다르다
	}
}
```

Go 는 맵 순회 순서를 일부러 무작위로 만든다. 구현에 의존하는 코드를 막으려는 설계다. 한두 번 돌려 보니 순서가 같더라도 믿으면 안 된다. 테스트가 어쩌다 한 번씩 실패하는 원인이 된다. 순서가 중요하면 위의 `slices.Sorted(maps.Keys(m))` 로 키를 먼저 정렬한다.

### 6. 이진 검색 전에 정렬을 안 한다

`slices.BinarySearch` 에 정렬되지 않은 슬라이스를 넘겨도 컴파일과 실행 모두 문제없다. 하지만 결과가 틀릴 수 있고 에러도 나지 않는다. 입력이 정렬되어 있다는 약속은 호출자의 몫이다. 정렬 기준과 `BinarySearchFunc` 의 비교 기준은 똑같아야 한다.

## 주의할 점

- **Go 버전.** `slices`, `maps`, `cmp` 는 1.21 부터 있지만, `maps.Keys` 가 이터레이터를 돌려주고 `slices.Sorted`, `slices.Collect` 가 있는 것은 1.23 부터다. `go.mod` 의 `go` 줄이 낮으면 컴파일되지 않는다. 또 `cmp.Or` 는 1.22 에서 추가되었다.
- **sort 패키지가 사라진 것은 아니다.** 기존 코드는 계속 동작하고, `sort.Interface` 가 필요한 곳(`container/heap` 등)도 있다. 새 코드에서는 `slices` 쪽이 일반적으로 더 간단하고, 제네릭이라 비교 중 인터페이스 변환 비용이 적다. 다만 성능 수치는 직접 벤치마크로 확인하자.
- **안정 정렬이 아니다.** `slices.SortFunc` 는 같다고 판정된 요소들의 원래 순서를 보장하지 않는다. 순서를 유지해야 하면 `slices.SortStableFunc` 를 쓴다.
- **비교 함수에서 뺄셈을 쓰지 말 것.** `return a - b` 는 값이 매우 크거나 작으면 오버플로로 부호가 뒤집힌다. `cmp.Compare` 를 쓰자. 부동소수점의 NaN 도 `cmp.Compare` 는 일관된 순서(NaN 을 가장 작은 값으로 취급)로 다룬다.
- **슬라이스 공유.** `slices.Delete` 나 `Compact` 는 같은 배열 위에서 동작하며, 결과를 반드시 다시 받아야 한다(`xs = slices.Delete(xs, 1, 3)`). 반환값을 버리면 길이가 그대로인 채 내용만 바뀌어 보인다.
- **Python 습관.** `x in xs` 에 해당하는 문법은 없다. `slices.Contains` 는 모든 요소를 차례로 비교하므로 큰 목록에서 반복 호출하면 느리다. 자주 찾는다면 맵이나 집합(`map[T]struct{}`)으로 바꿀 것을 고려하자.

## 코드로 확인하기

`go run .` 의 「맵」 구역에서 「정렬 없는 키 순서」 줄은 실행할 때마다 달라질 수 있다. 반면 「정렬된 키」 줄은 항상 같다. 두 줄의 차이가 맵 순회의 무작위성을 보여 준다.

「실수: 원본이 바뀐다」 구역에서는 같은 입력 `[5 1 9 3 7]` 을 두 함수에 넘긴다. 실수 버전은 반환값은 맞지만 호출 뒤 원본이 정렬되고 뒤집힌 상태로 바뀌어 있다. 고친 버전은 원본이 처음 그대로다. 이 차이가 `slices.Clone` 한 줄에서 나온다.

「실수: Index 의 -1」 구역에서는 `lookupMistake` 가 `index out of range [-1]` 로 panic 하고, `recover` 가 잡아서 프로그램은 계속 실행되며 종료 코드는 0 이다. 고친 버전은 두 번째 반환값 `false` 로 없음을 알려 준다.

`main_test.go` 는 고친 버전과 기본 동작만 검증한다. `TestSortedKeys` 는 테이블 주도 방식으로 정렬된 키를, `TestRankByCount` 는 `cmp.Or` 로 이은 정렬 기준을, `TestSortPeople` 과 `TestTopThreeFixed` 는 결과가 맞는지와 원본이 보존되는지를, `TestLookupFixed` 는 없는 값에서 panic 이 나지 않는지를 확인한다.

## 연습 문제

1. 문자열 슬라이스에서 중복을 제거해 정렬된 슬라이스를 돌려주는 함수를 작성하라. (힌트: `slices.Sort` 와 `slices.Compact`, 원본은 `Clone` 으로 보호)
2. 단어 빈도 맵에서 상위 N 개 단어를 빈도 내림차순, 같으면 사전순으로 돌려주는 함수를 작성하라. (힌트: `rankByCount` 를 참고해 `cmp.Or` 로 기준 연결)
3. `[]Person` 이 이름순으로 정렬되어 있을 때 `slices.BinarySearchFunc` 로 이름을 찾는 함수를 작성하고, 정렬 기준과 비교 함수가 어긋나면 어떻게 되는지 실험하라. (힌트: `strings.Compare` 나 `cmp.Compare` 를 같은 기준으로 사용)

## 더 읽기

- https://pkg.go.dev/slices
- https://pkg.go.dev/maps
- https://pkg.go.dev/cmp
- https://go.dev/blog/go1.21 (표준 라이브러리에 slices, maps 가 들어온 배경)
- https://go.dev/blog/range-functions (이터레이터와 iter 패키지 소개)