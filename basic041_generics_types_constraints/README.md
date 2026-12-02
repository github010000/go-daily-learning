# 제네릭 타입과 제약

## 한 줄 요약

`Stack[T any]` 처럼 타입을 매개변수로 받는 구조체를 만들고, `~int` 같은 제약으로 쓸 수 있는 타입의 범위를 정하되, 추론이 안 되는 곳에서는 `Zero[int]()` 처럼 타입을 직접 적어 준다.

## 왜 필요한가

Go 1.18 이전에는 int 스택과 string 스택을 따로 만들거나, `[]interface{}` 에 담고 꺼낼 때마다 타입 단언을 해야 했습니다. 전자는 복붙이 늘고, 후자는 컴파일러가 잘못된 타입을 못 잡아 주고 실행 중 panic 이 납니다. 제네릭은 이 둘 사이의 길입니다. 코드는 한 벌만 쓰고, 타입 검사는 컴파일 시점에 그대로 받습니다.

Java 의 제네릭은 타입 소거 방식이고 `<T extends Number>` 처럼 상속 계층으로 제약을 표현합니다. Python 과 JavaScript 는 애초에 동적 타입이라 "스택에 아무거나 넣는" 코드가 그냥 돌아갑니다. 대신 잘못된 값이 들어가도 꺼내서 쓰는 시점에야 알게 됩니다. Go 는 상속이 없으므로 제약을 **인터페이스로 표현하되, 메서드 집합뿐 아니라 타입 집합(`int | float64`)까지 적을 수 있게** 확장했습니다. 그래서 `+` 나 `<` 같은 연산자를 쓰는 함수도 제네릭으로 쓸 수 있습니다.

또 하나 다른 점은 Go 가 제네릭을 의도적으로 작게 넣었다는 것입니다. 메서드에 별도 타입 매개변수를 붙일 수 없고, 연산자 오버로딩도 없습니다. Go 팀은 제네릭을 "컨테이너와 슬라이스·맵 도우미 함수" 같은 곳에 쓰라고 권합니다. 인터페이스로 충분한 곳에까지 쓰라는 뜻이 아닙니다.

## 기본 사용

제네릭 구조체는 이름 뒤에 타입 매개변수를 적고, 메서드는 리시버에 `[T]` 를 다시 적습니다.

```go
type Box[T any] struct {
	val T
}

func (b *Box[T]) Set(v T) { b.val = v }
func (b *Box[T]) Get() T  { return b.val }
```

`~` 근사 제약은 「기반 타입이 같은 모든 타입」을 뜻합니다.

```go
type Num interface {
	~int | ~float64
}

type Score int // 기반 타입이 int

func Total[T Num](xs []T) T {
	var t T
	for _, x := range xs {
		t += x
	}
	return t
}

func useTotal() int {
	return int(Total([]Score{10, 20})) // Score 도 통과
}
```

타입 추론은 **함수 인자**에서 일어납니다. `Total([]Score{...})` 는 인자에서 T 가 Score 로 정해집니다. 인자에 T 가 안 나오면 추론할 단서가 없으므로 직접 적습니다.

```go
func MakeZero[T any]() T {
	var z T
	return z
}

func useMakeZero() int {
	return MakeZero[int]() // 대괄호로 명시
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무것도 출력되지 않으면 정상입니다. 제네릭 코드도 컴파일되고 검사를 통과한다는 뜻입니다.
- `go run .`: 「Sum([]ID)」 줄에서 타입이 `main.ID` 로 찍히는지 보세요. 반환 타입이 int 로 바뀌지 않고 사용자 정의 타입이 유지됩니다. 마지막 구역에서 「실수 버전」의 Len 이 2개를 넣었는데도 0 으로 나오는 것도 확인하세요.
- `go test -v ./...`: `TestSum` 아래에 `t.Run` 하위 테스트가 줄줄이 PASS 로 나옵니다.

## 실전에서는 이렇게 쓴다

**1. 표준 라이브러리의 `slices`, `maps`, `cmp`.** Go 1.21 부터 `slices.Sort`, `slices.Contains`, `maps.Keys`, `cmp.Ordered` 가 들어왔습니다. `cmp.Ordered` 는 `~int | ~string | ~float64 ...` 형태로 정의된 제약이고, 이 자료의 `Number` 와 똑같은 발상입니다. 직접 정렬 함수를 짤 일이 크게 줄었습니다.

**2. 컨테이너 타입.** `sync/atomic` 의 `atomic.Pointer[T]`, `sync.Map` 의 제네릭 대체 라이브러리, 캐시나 LRU 구현이 `Cache[K comparable, V any]` 꼴을 씁니다. 키는 맵 키로 쓰려면 `comparable` 이어야 하므로 이 제약이 거의 항상 등장합니다.

**3. 결과 변환 도우미.** 서버 코드에서 `Map(users, func(u User) string { return u.Name })` 처럼 슬라이스를 변환하는 함수를 프로젝트마다 하나씩 둡니다. 이때 U 는 함수 리터럴에서 추론됩니다. main.go 의 `Map` 이 그 예입니다.

## 흔한 실수

### 1. 값 리시버로 Push 를 만든다

```go
// 틀린 코드
type BadList[T any] struct{ items []T }

func (l BadList[T]) Add(v T) {
	l.items = append(l.items, v)
}
```

컴파일도 되고 vet 도 조용합니다. 하지만 `l.Add(1)` 을 해도 `len(l.items)` 는 그대로 0 입니다. 값 리시버는 구조체를 **복사해서** 받으므로 복사본의 슬라이스만 바뀌고 버려지기 때문입니다. main.go 의 「실수 버전」 줄이 바로 이 현상입니다. 상태를 바꾸는 메서드는 포인터 리시버로 씁니다.

```go
type GoodList[T any] struct{ items []T }

func (l *GoodList[T]) Add(v T) {
	l.items = append(l.items, v)
}
```

### 2. 인자 없는 제네릭 함수를 그냥 부른다

```go
// 틀린 코드
func NewThing[T any]() *T { return new(T) }

func main() {
	p := NewThing()
	_ = p
}
```

컴파일러는 대략 `in call to NewThing, cannot infer T` 라는 오류를 냅니다. 추론은 인자의 타입에서 출발하는데 인자가 없으니 단서가 없습니다. 반환 타입을 받는 변수 쪽으로는 추론하지 않습니다. 고치려면 타입을 직접 적습니다.

```go
func NewItem[T any]() *T { return new(T) }

func useNewItem() *int {
	return NewItem[int]()
}
```

### 3. 제네릭 함수를 인스턴스화 없이 변수에 담는다

```go
// 틀린 코드
func Id[T any](v T) T { return v }

func main() {
	f := Id
	_ = f
}
```

`cannot use generic function Id without instantiation` 오류가 납니다. 변수에는 구체적인 타입의 함수만 담을 수 있습니다. 고친 코드는 다음과 같습니다.

```go
func Ident[T any](v T) T { return v }

func useIdent() int {
	f := Ident[int]
	return f(3)
}
```

### 4. ~ 를 빼먹어서 사용자 정의 타입이 거부된다

```go
// 틀린 코드
type Strict interface{ int | float64 }

type UserID int

func Add[T Strict](a, b T) T { return a + b }

func main() {
	_ = Add(UserID(1), UserID(2))
}
```

`UserID does not satisfy Strict (possibly missing ~ for int in Strict)` 라는 취지의 오류가 납니다. `int` 는 정확히 int 만 뜻하고, `type UserID int` 는 별개의 타입이기 때문입니다. `~int` 로 고칩니다.

```go
type Loose interface{ ~int | ~float64 }

type MemberID int

func AddLoose[T Loose](a, b T) T { return a + b }

func useAddLoose() MemberID {
	return AddLoose(MemberID(1), MemberID(2))
}
```

### 5. any 제약에서 == 를 쓴다

```go
// 틀린 코드
func Index[T any](xs []T, target T) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}
```

`invalid operation: x == target (incomparable types in type set)` 오류가 납니다. any 에는 슬라이스나 맵처럼 `==` 가 안 되는 타입도 포함되기 때문입니다. `comparable` 로 제약을 좁힙니다.

```go
func IndexOf[T comparable](xs []T, target T) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}
```

### 6. 메서드에 별도 타입 매개변수를 붙인다

```go
// 틀린 코드
type Holder[T any] struct{ v T }

func (h Holder[T]) Convert[U any](f func(T) U) U {
	return f(h.v)
}
```

`syntax error: method must have no type parameters` 오류가 납니다. Go 는 메서드에 타입 매개변수를 허용하지 않습니다. 일반 함수로 빼서 `func Convert[T, U any](h Holder[T], f func(T) U) U` 처럼 씁니다.

### 7. 빈 스택의 Pop 이 zero value 만 돌려준다

Pop 이 `T` 하나만 돌려주면 0 을 넣은 스택과 빈 스택을 구별할 수 없습니다. `(T, bool)` 을 돌려주는 이 자료의 설계를 따르세요.

## 주의할 점

- **제네릭은 인터페이스를 대체하지 않습니다.** 메서드만 호출하면 되는 곳은 `io.Reader` 같은 인터페이스가 더 단순합니다. 「타입이 달라도 같은 알고리즘」일 때, 특히 연산자나 컨테이너가 얽힐 때 제네릭을 고려하세요.
- **zero value 의 의미가 타입마다 다릅니다.** `var zero T` 는 int 에선 0, 포인터에선 nil, string 에선 빈 문자열입니다. T 가 포인터일 때 Pop 후 원소를 zero 로 덮는 이유는 GC 가 참조를 놓게 하려는 것입니다.
- **타입 추론은 인자에서만 시작합니다.** 반환값을 받는 변수 타입으로 거슬러 추론하지 않습니다. 인자가 아예 없는 팩토리 함수는 항상 `[타입]` 을 적어야 합니다.
- **Go 버전에 따라 추론이 좋아졌습니다.** 1.21 이후에는 여러 타입의 함수 값 인자나 상수 혼합에서 추론이 더 똑똑해졌습니다. 오래된 버전에서 되던 것, 안 되던 것이 다를 수 있으니 `go.mod` 의 `go` 줄을 확인하세요.
- **성능이 반드시 빨라지지는 않습니다.** Go 는 타입마다 코드를 전부 복제하지 않고 GC shape 단위로 공유하는 방식을 씁니다. 따라서 포인터 타입이 많은 경우 간접 호출이 낄 수 있습니다. 성능이 중요하면 벤치마크로 확인하세요.
- **다른 언어 습관.** Java 처럼 `Stack<int>` 라고 쓰지 않고 `Stack[int]` 를 씁니다. 꺾쇠가 아니라 대괄호입니다.

## 코드로 확인하기

`go run .` 의 첫 두 줄은 스택이 마지막에 넣은 것부터, 큐가 먼저 넣은 것부터 나오는 순서를 보여 줍니다. `Sum([]ID)` 줄은 `%T` 로 `main.ID` 가 찍혀서, `~int` 덕분에 사용자 정의 타입이 통과하고 반환 타입도 유지된다는 것을 보여 줍니다.

「실수 버전」 줄은 값 리시버 때문에 2개를 넣었는데 Len 이 0 으로 나오고, 「고친 버전」 줄은 포인터 리시버라서 2가 나옵니다. 값 리시버가 복사본만 고친다는 것을 출력으로 확인하는 부분입니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestSum` 은 테이블 주도 방식으로 int, ID, Celsius 합계를 확인하고, `TestStackQueueOrder` 는 LIFO·FIFO 순서와 빈 컨테이너의 ok 값을 확인합니다. `TestPopZeroValueAndLen` 은 0 을 넣은 경우를 구별하는지, `TestZeroAndMap` 은 명시적 인스턴스화와 Map 추론을 확인합니다.

## 연습 문제

1. `Stack[T]` 에 `Peek() (T, bool)` 을 추가해 보세요. (힌트: Pop 과 같되 슬라이스를 줄이지 않습니다.)
2. `Max[T cmp.Ordered](a, b T) T` 를 만들고 `Max(1, 2.5)` 와 `Max("a", "b")` 가 되는지 직접 돌려 보세요. (힌트: `cmp` 패키지를 import 하세요. 안 되는 조합이 있다면 오류 메시지를 읽어 보세요.)
3. `Set[T comparable]` 을 `map[T]struct{}` 로 만들고, `Union` 을 메서드가 아닌 일반 함수로 구현해 보세요. (힌트: 메서드에는 새 타입 매개변수를 못 붙이지만 같은 T 만 쓰면 메서드도 가능합니다. 왜 함수가 더 자연스러운지 생각해 보세요.)

## 더 읽기

- An Introduction To Generics: https://go.dev/blog/intro-generics
- When To Use Generics: https://go.dev/blog/when-generics
- Go 언어 명세의 Type parameter declarations: https://go.dev/ref/spec#Type_parameter_declarations