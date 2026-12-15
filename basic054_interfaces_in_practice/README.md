# 인터페이스 실전 — 작게, 쓰는 쪽에서

## 한 줄 요약

인터페이스는 구현하는 쪽이 아니라 **쓰는 쪽 패키지**에서, 필요한 메서드만 담아 작게 정의하고, 함수는 인터페이스를 받되 생성자는 구체 타입(struct)을 돌려주세요.

## 왜 필요한가

Java 에서는 보통 `UserRepository` 인터페이스를 먼저 만들고, `UserRepositoryImpl` 이 `implements` 로 선언합니다. 인터페이스는 구현하는 쪽 가까이에 두고 메서드도 넉넉하게 넣는 것이 습관입니다. Python 은 duck typing 이라 인터페이스 없이도 되지만, 무엇을 넘겨야 하는지 코드만 봐서는 알기 어렵습니다. TypeScript 의 구조적 타이핑이 Go 와 가장 비슷합니다.

Go 의 인터페이스는 `implements` 선언이 없습니다. 메서드 집합이 맞으면 자동으로 만족합니다. 그래서 구현하는 쪽은 인터페이스의 존재를 몰라도 되고, **쓰는 쪽이 "나는 GetUser 하나만 있으면 돼"라고 자기 패키지에 선언**할 수 있습니다. 이 설계 덕분에 패키지끼리 의존이 줄고, 테스트용 가짜(fake)가 메서드 하나만 구현해도 됩니다. 반대로 만드는 쪽이 미리 큰 인터페이스를 만들어 두면, 쓰는 쪽은 쓰지도 않는 메서드까지 모두 짊어집니다. 공식 CodeReviewComments 도 "인터페이스는 쓰는 쪽 패키지에 두고, 구현하는 쪽은 구체 타입을 반환하라"고 권합니다.

## 기본 사용

핵심은 세 가지입니다.

1. 구체 타입을 먼저 쓴다.
2. 쓰는 함수가 필요한 메서드만 인터페이스로 선언한다.
3. 생성자는 `*Store` 같은 구체 타입을 반환한다.

```go
package main

import "fmt"

type Store struct{ users map[int]string }

func NewStore() *Store { return &Store{users: map[int]string{1: "하늘"}} }

func (s *Store) GetUser(id int) (string, bool) {
	n, ok := s.users[id]
	return n, ok
}

// 쓰는 쪽이 정의한 인터페이스: 메서드 하나
type UserGetter interface {
	GetUser(id int) (string, bool)
}

func Greet(g UserGetter, id int) string {
	n, ok := g.GetUser(id)
	if !ok {
		return "누구세요?"
	}
	return "안녕하세요, " + n + "님"
}

func main() {
	fmt.Println(Greet(NewStore(), 1))
}
```

표준 라이브러리가 이 방식의 모범입니다. `io.Reader` 는 메서드 하나(`Read`)이고, `fmt.Fprintf` 는 `os.File`, `bytes.Buffer`, `strings.Builder` 어느 것이든 받습니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다.
- `go run .`: 2번 절에서 BigRepo 와 UserGetter 의 메서드 수 차이를, 4번 절에서 `lookupBad(false) == nil` 이 어떻게 찍히는지 보세요. 기대와 다를 겁니다.
- `go test -v ./...`: `TestGreet` 아래 4개 하위 테스트(`t.Run`)가 모두 PASS 인지 확인하세요.

## 실전에서는 이렇게 쓴다

**1. 서버 핸들러의 의존성.** 핸들러가 DB 전체가 아니라 필요한 동작만 받습니다.

```go
package main

import "fmt"

type userFinder interface {
	Find(id int) (string, error)
}

type Handler struct{ users userFinder }

func (h Handler) Show(id int) string {
	n, err := h.users.Find(id)
	if err != nil {
		return "오류: " + err.Error()
	}
	return n
}

type stub struct{}

func (stub) Find(id int) (string, error) { return "테스트유저", nil }

func main() {
	fmt.Println(Handler{users: stub{}}.Show(1))
}
```

소문자 인터페이스 이름(`userFinder`)으로 패키지 안에서만 쓰는 경우가 많습니다. 테스트에서는 `stub` 하나로 충분합니다.

**2. 표준 라이브러리 조합.** `io.Reader`, `io.Writer`, `io.Closer` 를 필요한 만큼 합칩니다. 작은 인터페이스를 합쳐 큰 것을 만드는 방식이라 `io.ReadWriter`, `io.ReadCloser` 가 생깁니다. 반대로 큰 것을 쪼개기는 어렵습니다.

**3. 옵션이 아니라 함수 타입.** 메서드 하나짜리 인터페이스는 `http.Handler` 와 `http.HandlerFunc` 처럼 함수 타입으로도 감쌀 수 있습니다.

## 흔한 실수

### 1. 만드는 쪽에서 큰 인터페이스를 미리 정의

```go
// 틀린 코드
type UserRepository interface {
	Put(id int, name string)
	GetUser(id int) (string, bool)
	Delete(id int)
	List() []string
	Len() int
}

func Greet(r UserRepository, id int) string { /* GetUser 만 씀 */ return "" }
```

컴파일은 됩니다. 문제는 테스트입니다. 가짜를 만들려면 쓰지도 않는 `Put`, `Delete`, `List`, `Len` 까지 구현해야 하고, 메서드를 하나 추가할 때마다 모든 가짜가 깨집니다. main.go 는 `reflect` 로 두 인터페이스의 메서드 수를 찍어 이 차이를 보여 줍니다. 쓰는 쪽에서 필요한 것만 선언하세요.

```go
package main

type UserGetter interface {
	GetUser(id int) (string, bool)
}

func Greet(g UserGetter, id int) string {
	n, ok := g.GetUser(id)
	if !ok {
		return "누구세요?"
	}
	return n
}

func main() {}
```

임시방편으로 인터페이스를 임베딩한 struct 로 필요한 메서드만 덮어쓰는 방법도 있지만, 호출되지 않은 메서드를 실수로 부르면 nil 포인터 panic 이 납니다. 근본 해결은 인터페이스를 줄이는 것입니다.

### 2. 생성자가 인터페이스를 반환

```go
// 틀린 코드
type Repository interface {
	GetUser(id int) (string, bool)
}

type Store struct{ users map[int]string }

func (s *Store) GetUser(id int) (string, bool) { n, ok := s.users[id]; return n, ok }
func (s *Store) Len() int                      { return len(s.users) }

func NewStore() Repository { return &Store{users: map[int]string{}} }

func use() {
	r := NewStore()
	_ = r.Len()
}
```

컴파일 오류는 `r.Len undefined (type Repository has no field or method Len)` 와 같은 형태입니다. 구현에 있는 `Len` 이 인터페이스에 없어서 가려졌기 때문입니다. 타입 단언으로 우회할 수는 있지만 부자연스럽습니다(main.go 3번 절). 고친 코드는 `func NewStore() *Store` 입니다. 받는 쪽이 필요하면 그때 인터페이스를 씌웁니다.

### 3. 인터페이스 안의 nil 포인터

```go
// 틀린 코드
type UserGetter interface{ GetUser(id int) (string, bool) }
type Store struct{}

func (s *Store) GetUser(id int) (string, bool) { return "", false }

func lookup(ok bool) UserGetter {
	var s *Store
	if ok {
		s = &Store{}
	}
	return s
}

func check() bool { return lookup(false) == nil }
```

`check()` 는 `true` 가 아니라 `false` 를 돌려줍니다. 인터페이스 값은 (동적 타입, 동적 값) 쌍인데 여기서는 타입이 `*Store` 로 채워져 있어 nil 이 아닙니다. 호출자의 `if g != nil` 검사를 통과해 버리고, 메서드 안에서 필드를 읽다가 nil pointer dereference panic 이 납니다. 고친 코드는 없을 때 `return nil` 을 직접 쓰는 것입니다.

```go
package main

type UserGetter interface{ GetUser(id int) (string, bool) }
type Store struct{}

func (s *Store) GetUser(id int) (string, bool) { return "", false }

func lookup(ok bool) UserGetter {
	if !ok {
		return nil
	}
	return &Store{}
}

func main() { _ = lookup(false) }
```

### 4. 값 타입을 넘기는데 메서드는 포인터 리시버

```go
// 틀린 코드
package main

type UserGetter interface{ GetUser(id int) (string, bool) }
type Store struct{}

func (s *Store) GetUser(id int) (string, bool) { return "", false }

func main() {
	var g UserGetter = Store{}
	_ = g
}
```

`Store does not implement UserGetter (method GetUser has pointer receiver)` 비슷한 컴파일 오류가 납니다. 메서드 집합 규칙상 `Store` 값에는 포인터 리시버 메서드가 포함되지 않습니다. `&Store{}` 를 넘기세요. 값이 복사되어도 되는 작은 타입이 아니라면 보통 포인터가 맞습니다.

### 5. 구현이 하나뿐인데 인터페이스부터 만들기

"나중에 바꿀지도 모르니까"로 모든 struct 에 인터페이스를 짝지어 두면, 읽는 사람은 정의 위치를 두 번 따라가야 합니다. 실제로 둘째 구현이나 테스트용 가짜가 필요해진 순간, 쓰는 쪽에서 선언해도 늦지 않습니다. Go 는 기존 타입을 고치지 않고도 인터페이스를 나중에 씌울 수 있기 때문입니다.

## 주의할 점

- **받는 쪽도 지나치게 쪼개지 말 것.** 메서드 하나짜리가 항상 정답은 아닙니다. 함께 쓰이는 두세 개는 한 인터페이스로 묶는 것이 읽기 쉽습니다. 기준은 "이 함수가 실제로 호출하는 것".
- **"반환은 구조체" 는 규칙이 아니라 기본값.** `error` 는 인터페이스를 반환하는 대표 예이고, 여러 구현을 번갈아 돌려주는 팩토리(`io.Reader` 를 열어 주는 함수 등)는 인터페이스 반환이 자연스럽습니다. 구현이 하나뿐일 때 구체 타입을 쓰라는 뜻입니다.
- **인터페이스 값 비교와 map 키.** 안에 담긴 동적 타입이 비교 불가능한 타입(슬라이스, map 등)이면 `==` 비교나 map 키로 쓸 때 런타임 panic 이 날 수 있습니다.
- **메서드 호출 비용.** 인터페이스를 통한 호출은 동적 디스패치라 인라이닝이 어려울 수 있습니다. 대부분의 코드에서는 무시할 수준이지만, 아주 뜨거운 반복문 안에서는 벤치마크로 확인하세요.
- **Python/Java 습관.** 패키지 하나에 `interfaces.go` 를 모아 두는 구조는 Go 에서는 거꾸로입니다. 의존이 쓰는 쪽에서 구현하는 쪽으로 향하게 두지 말고, 구현 패키지는 인터페이스를 import 하지 않아도 됩니다.

## 코드로 확인하기

`go run .` 의 네 구간을 이렇게 읽으세요.

1. **기본**: 진짜 `Store` 와 `fakeGetter` 가 둘 다 `Greet` 에 들어갑니다. 구현에 `implements` 선언이 없다는 것을 확인하세요.
2. **큰 인터페이스**: 「실수 버전」은 구현해야 할 메서드 수가 큰 값으로, 「고친 버전」은 1 로 찍힙니다. 결과 문장은 같지만, 가짜를 만드는 비용이 다릅니다. 코드에서 `fakeBig` 의 빈 메서드들을 보세요.
3. **반환 타입**: 인터페이스로 받으면 타입 단언을 거쳐야 `Len` 에 닿고, 구체 타입이면 `s.Len()` 한 줄입니다.
4. **nil 함정**: `lookupBad(false) == nil` 은 기대와 달리 false 로 찍히고, `lookupGood(false) == nil` 은 true 로 찍힙니다.

`main_test.go` 는 `TestGreet` 로 가짜와 진짜 구현이 같은 규칙으로 동작하는지(테이블 주도, `t.Run`), `TestStoreBasics` 로 `List` 정렬과 `Delete` 를, `TestLookupGood` 으로 nil 반환을, `TestGreetBigSameResult` 로 큰 인터페이스용 가짜도 같은 결과임을 검증합니다. 실수 버전의 잘못된 결과는 테스트하지 않습니다.

## 연습 문제

1. `Store` 에 `Count() int` 를 쓰는 함수 `Summary(c Counter) string` 을 만들고, 쓰는 쪽에서 `Counter` 인터페이스를 선언해 보세요. (힌트: 메서드 하나, 가짜는 struct 한 개.)
2. `io.Writer` 를 받는 `Report(w io.Writer, s *Store)` 를 만들고, 테스트에서는 `bytes.Buffer` 로 출력을 검증해 보세요. (힌트: `fmt.Fprintf(w, ...)` 와 `buf.String()`.)
3. 인터페이스 두 개(`UserGetter`, `UserPutter`)를 합친 인터페이스를 임베딩으로 만들고, 어떤 함수에는 합친 것을, 어떤 함수에는 하나만 받게 해서 어느 쪽이 테스트하기 쉬운지 비교해 보세요. (힌트: `type RW interface { UserGetter; UserPutter }`.)

## 더 읽기

- Go Code Review Comments, Interfaces: https://go.dev/wiki/CodeReviewComments#interfaces
- Effective Go, Interfaces and other types: https://go.dev/doc/effective_go#interfaces_and_types
- Go Proverbs ("The bigger the interface, the weaker the abstraction"): https://go-proverbs.github.io/