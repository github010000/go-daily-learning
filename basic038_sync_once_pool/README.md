## 한 줄 요약

`sync.Once` (와 `sync.OnceValue`) 는 "딱 한 번만 초기화"를 동시성 안전하게 해 주고, `sync.Pool` 은 "임시 객체를 재사용해 GC 부담을 줄이는" 도구이지 값을 보관해 주는 캐시가 아닙니다.

## 왜 필요한가

서버를 만들다 보면 설정 파일 읽기, 정규식 컴파일, DB 연결 준비처럼 "처음 필요할 때 한 번만" 하고 싶은 일이 생깁니다. 여러 요청이 동시에 오면 "아직 안 했나?" 확인과 "한다" 사이에 틈이 생겨 두 번 실행되거나, 절반만 초기화된 값을 다른 고루틴이 보게 됩니다. Java 는 double-checked locking 에 `volatile` 을 붙이거나 holder 클래스 관용구를 씁니다. Python 은 모듈 import 시점의 초기화에 기대거나 락을 직접 겁니다. JavaScript 는 싱글 스레드라 문제가 거의 없지만 비동기 초기화에서는 Promise 를 캐시하는 식으로 풉니다. Go 는 이것을 표준 라이브러리 타입 하나로 풉니다. `once.Do(f)` 는 몇 개의 고루틴이 동시에 불러도 f 를 한 번만 실행하고, 실행이 끝날 때까지 나머지는 기다리게 합니다. Go 1.21 부터는 값을 돌려주는 `sync.OnceValue` 와 `sync.OnceValues` 가 추가되어, 결과 변수와 플래그를 따로 두는 보일러플레이트가 사라졌습니다.

반면 `sync.Pool` 은 다른 언어의 객체 풀(Java 의 커넥션 풀 등)과 성격이 다릅니다. Go 의 Pool 은 GC 와 협력하도록 설계되어서, 쓰이지 않는 객체는 GC 때 사라질 수 있습니다. "넣은 것이 반드시 나온다"는 보장이 없습니다. 그래서 Pool 은 "이 객체가 없어도 프로그램이 정상이고, 있으면 할당이 줄어드는" 경우에만 맞습니다. 예를 들어 요청마다 만드는 `bytes.Buffer` 가 그렇습니다. 연결처럼 "만드는 비용이 크고 개수를 통제해야 하는" 자원은 Pool 이 아니라 채널이나 직접 만든 풀로 관리해야 합니다. Go 가 이렇게 한 이유는 단순합니다. 풀에 쌓인 객체가 메모리를 영원히 붙잡지 않게 하면서, 핫 패스에서 락 경합 없이 P(프로세서) 별로 빠르게 꺼내 쓰게 하려는 것입니다.

## 기본 사용

가장 간단한 형태는 `sync.OnceValue` 입니다. 처음 호출될 때 계산하고, 이후에는 같은 값을 돌려줍니다.

```go
package main

import (
	"fmt"
	"sync"
)

var config = sync.OnceValue(func() string {
	fmt.Println("로드 중...")
	return "설정값"
})

func main() {
	fmt.Println(config())
	fmt.Println(config()) // "로드 중..." 은 한 번만 찍힌다
}
```

에러도 함께 돌려주려면 `sync.OnceValues` 를 씁니다. 단, 에러까지 같이 기억된다는 점을 꼭 기억하세요(아래 흔한 실수 참고). 반환값이 없으면 `sync.OnceFunc` 또는 `var once sync.Once` + `once.Do(f)` 입니다.

Pool 의 기본 패턴은 "Get, Reset, 사용, 결과 복사, Put" 입니다.

```go
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func greet(name string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)
	buf.WriteString("hello, " + name)
	return buf.String() // 복사본이므로 Put 뒤에도 안전
}

func main() {
	fmt.Println(greet("gopher"))
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없어야 합니다. Once 나 Mutex 를 값으로 복사하면 여기서 `copylocks` 경고가 나옵니다.
- `go run .`: 첫 줄에서 고루틴 50개인데 초기화 실행이 1회인 것, 「실수 버전(Once)」은 3번 불렀는데 시도가 1회뿐이고 에러가 남아 있는 것, 「고친 버전」은 시도 2회 후 값이 나오는 것을 보세요. 마지막 두 줄(잔여 버퍼 길이, GC 전후 New 호출 횟수)은 실행할 때마다 달라질 수 있습니다.
- `go test -v ./...`: 모든 `t.Run` 하위 테스트가 PASS 여야 합니다.
- `go test -race ./...`: 동시성 주제이므로 race detector 로도 한 번 돌려 보세요. 경고 없이 PASS 여야 합니다.

```bash
go test -race ./...
```

## 실전에서는 이렇게 쓴다

**1. 지연 초기화되는 패키지 수준 값.** 표준 라이브러리 곳곳에서 쓰는 모양입니다. 비싼 준비 작업을 import 시점이 아니라 처음 쓰는 시점으로 미룹니다.

```go
package main

import (
	"fmt"
	"regexp"
	"sync"
)

var emailRE = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)
})

func main() {
	fmt.Println(emailRE().MatchString("a@b.com"))
}
```

`init()` 에서 컴파일하면 이 기능을 안 쓰는 프로그램도 시작 때마다 비용을 냅니다. CLI 도구에서는 시작 속도에 바로 영향을 줍니다.

**2. 요청 단위 버퍼 재사용.** `fmt` 패키지는 내부적으로 출력 상태 객체를 Pool 로 재사용하고, `encoding/json` 도 인코더 상태를 Pool 로 돌려씁니다. 웹 서버의 JSON 응답, 로그 한 줄 만들기처럼 "짧게 쓰고 버리는 큰 버퍼"가 전형적인 대상입니다.

**3. 닫기를 한 번만 보장.** `Close()` 가 여러 곳에서 불릴 수 있을 때 `closeOnce sync.Once` 필드를 두고 `closeOnce.Do(func() { close(done) })` 로 감쌉니다. 닫힌 채널을 또 닫으면 panic 이 나므로 이 관용구가 아주 흔합니다.

## 흔한 실수

### Once 안에서 같은 Once 를 다시 부르기

```go
// 틀린 코드
package main

import "sync"

var once sync.Once

func setup() {
	once.Do(func() {
		setup() // 자기 자신을 다시 호출
	})
}

func main() { setup() }
```

실행하면 `fatal error: all goroutines are asleep - deadlock!` 이 나옵니다. `Do` 는 f 가 끝나기를 기다리는 락을 쥐고 있는데, f 안에서 다시 `Do` 를 부르면 자기 자신이 끝나기를 기다리게 됩니다. 이 데드락은 recover 로도 잡을 수 없습니다. 고치려면 초기화 함수가 같은 Once 를 거치는 경로를 부르지 않게 하고, 공통 로직은 Once 밖의 일반 함수로 빼세요.

```go
package main

import "sync"

var once sync.Once

func doSetup() { /* 실제 준비 작업 */ }

func setup() {
	once.Do(doSetup)
}

func main() { setup() }
```

### 실패하는 초기화를 Once 에 맡기기

```go
// 틀린 코드
package main

import (
	"errors"
	"fmt"
	"sync"
)

var (
	once sync.Once
	err  error
	n    int
)

func connect() error {
	once.Do(func() {
		n++
		if n == 1 {
			err = errors.New("일시적 네트워크 오류")
		}
	})
	return err
}

func main() {
	fmt.Println(connect(), connect()) // 둘 다 같은 에러
}
```

두 번째 호출에서도 첫 번째의 에러가 그대로 나옵니다. 원래 의도는 "처음 한 번 실패하면 다음에 재시도"였지만 Once 는 "성공했는지"가 아니라 "실행했는지"만 기억합니다. `sync.OnceValues` 도 마찬가지로 에러까지 영구히 기억합니다. 일시적 실패가 가능한 초기화(네트워크, 파일)라면 main.go 의 `Lazy` 처럼 Mutex 로 "성공했을 때만 완료 표시"를 하세요. 일시적 실패가 없는 초기화(정규식 컴파일 등)는 Once 가 맞습니다.

### Once 를 값으로 복사하기

```go
// 틀린 코드
package main

import "sync"

type Service struct {
	once sync.Once
}

func (s Service) Start() { // 값 리시버
	s.once.Do(func() {})
}

func main() { Service{}.Start() }
```

`go vet` 이 `Start passes lock by value: Service contains sync.Once contains sync.Mutex` 비슷한 경고를 냅니다. 값 리시버는 호출마다 구조체를 복사하므로 매번 새 Once 가 되어 "한 번만"이 깨집니다. Once, Mutex, WaitGroup 을 가진 구조체는 포인터 리시버를 쓰고, 생성 후 복사하지 마세요.

```go
package main

import "sync"

type Service struct {
	once sync.Once
}

func (s *Service) Start() {
	s.once.Do(func() {})
}

func main() {
	s := &Service{}
	s.Start()
	s.Start()
}
```

### Pool 에서 꺼낸 객체를 Reset 하지 않기

```go
// 틀린 코드
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var pool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func handle(msg string) string {
	buf := pool.Get().(*bytes.Buffer)
	defer pool.Put(buf)
	buf.WriteString(msg) // Reset 을 안 했다
	return buf.String()
}

func main() { fmt.Println(handle("a"), handle("b")) }
```

두 번째 호출이 `ab` 처럼 이전 요청의 데이터가 섞인 결과를 낼 수 있습니다. 항상 그런 것이 아니라 Pool 이 같은 객체를 돌려줬을 때만 그렇기 때문에, 개발 중에는 멀쩡하다가 운영에서 터지는 아주 고약한 버그입니다. 다른 사용자의 데이터가 새어 나가는 보안 문제로도 이어집니다. main.go 의 `leftoverLen(false)` 출력이 이를 보여 줍니다. 해결은 Get 직후(또는 Put 직전)에 항상 `Reset()` 하는 것입니다.

### Put 한 객체를 계속 쓰기

```go
// 틀린 코드
package main

import (
	"bytes"
	"sync"
)

var pool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func encode(s string) []byte {
	buf := pool.Get().(*bytes.Buffer)
	defer pool.Put(buf)
	buf.WriteString(s)
	return buf.Bytes() // 내부 배열을 그대로 노출
}

func main() { _ = encode("x") }
```

`Bytes()` 는 버퍼 내부 배열을 가리키는 슬라이스를 돌려줍니다. 함수가 끝나면 buf 는 Pool 로 돌아가고 다른 고루틴이 같은 배열에 덮어씁니다. 호출한 쪽이 가진 데이터가 어느 순간 바뀝니다. `-race` 로 잡히기도 하지만 항상 그렇지는 않습니다. `buf.String()` 을 쓰거나, 바이트가 필요하면 `append([]byte(nil), buf.Bytes()...)` 로 복사해서 돌려주세요.

### New 없이 Get 하고 타입 단언하기

```go
// 틀린 코드
package main

import (
	"bytes"
	"sync"
)

func main() {
	var p sync.Pool // New 가 없다
	_ = p.Get().(*bytes.Buffer)
}
```

`panic: interface conversion: interface {} is nil, not *bytes.Buffer` 가 납니다. New 가 없으면 Pool 이 비었을 때 Get 은 nil 을 돌려주기 때문입니다. 대부분의 경우 New 를 설정하면 해결됩니다.

### Pool 을 캐시나 연결 풀로 쓰기

"DB 연결을 Pool 에 넣어 두고 재사용하자"는 생각입니다. GC 가 돌면 Pool 안의 객체가 사라질 수 있고, 닫히지 않은 연결이 그대로 버려져 누수가 됩니다. 또 최대 개수를 제한할 수도 없습니다. 연결은 `database/sql` 의 내장 풀을 쓰거나, 버퍼가 있는 채널(`chan *Conn`)로 개수를 통제하세요. main.go 의 `poolAfterGC` 출력에서 GC 후 New 가 다시 불리는지 직접 보세요.

## 주의할 점

- **Pool 은 "지금 할당이 병목인지" 측정한 뒤에 쓰세요.** 작은 객체나 드물게 만들어지는 객체는 Pool 을 거치는 비용이 더 클 수 있습니다. `go test -bench . -benchmem` 으로 `allocs/op` 를 먼저 확인하세요.
- **크기가 들쭉날쭉한 버퍼를 Pool 에 넣으면 메모리가 부풀 수 있습니다.** 한 번 매우 큰 버퍼가 만들어져 반환되면 계속 그 크기로 돌아다닙니다. 표준 라이브러리도 너무 큰 버퍼는 Put 하지 않고 버립니다.
- **슬라이스 같은 값 타입을 Put 하면 인터페이스로 감싸며 할당이 생깁니다.** `[]byte` 대신 `*[]byte` 나 `*bytes.Buffer` 처럼 포인터를 넣으세요. 정적 분석 도구가 이 패턴을 경고하기도 합니다.
- **race detector 로 돌리면 Pool 은 일부러 Put 한 객체를 무작위로 버립니다.** 일반 실행과 `-race` 실행에서 재사용 여부가 다르게 보일 수 있습니다. "재사용될 것"에 의존한 테스트는 쓰지 마세요.
- **OnceValue 의 초기화 함수가 panic 하면 이후 호출에서도 같은 panic 이 다시 발생합니다.** `sync.Once` 는 panic 도 "실행됨"으로 치기 때문에 다음 호출은 조용히 지나갑니다(`oncePanicDemo` 의 출력). 둘의 차이를 알고 있어야 합니다.
- **Once 는 초기화 "순서"까지 해결해 주지 않습니다.** A 의 초기화가 B 를 필요로 하면 서로 Once 로 얽혀 데드락이 생길 수 있습니다. 의존 관계가 복잡해지면 `main` 에서 명시적으로 순서대로 만드세요.
- **전역 변수에 Once 를 남발하면 테스트가 어려워집니다.** 테스트 사이에 초기화 상태가 남기 때문입니다. 가능하면 구조체 필드로 두고 인스턴스마다 새로 만드세요.

## 코드로 확인하기

`go run .` 의 첫 줄은 고루틴 50개가 동시에 `get()` 을 불렀는데도 초기화 함수가 1번만 실행됐음을 보여 줍니다. 모든 호출자가 같은 값을 받습니다. 다음 줄은 panic 이 나도 Once 가 완료로 처리해 f 가 1번만 실행됐음을 보여 줍니다.

「실수 버전(Once)」과 「고친 버전(Mutex)」은 같은 상황(첫 시도 실패)에서 갈립니다. Once 쪽은 3번 불러도 시도 1회에 에러가 그대로입니다. Lazy 쪽은 두 번째에 성공하고 세 번째 호출은 기억한 값을 쓰므로 시도 2회에 에러가 없습니다.

Pool 부분에서 「실수 버전」의 버퍼 길이는 3 이거나 0 일 수 있습니다. Pool 이 방금 넣은 객체를 돌려주면 이전 내용이 남아 있고, 버렸다면 새 버퍼라 비어 있습니다. 이 불확실성 자체가 핵심입니다. 「고친 버전」은 Reset 덕분에 항상 0 입니다. 마지막 줄은 GC 이후 New 가 다시 불릴 수 있다는 것(캐시가 아님)을 보여 줍니다.

`main_test.go` 는 다음을 검증합니다. 고루틴 수를 바꿔도 초기화는 정확히 1번이다(테이블 주도). panic 도 완료로 기록된다. Lazy 는 실패 후 재시도하고 성공 후엔 기억한다. 여러 고루틴이 Pool 을 써도 결과가 섞이지 않는다. Reset 하면 버퍼가 항상 비어 있다. 실수 버전의 불확실한 값은 일부러 단정하지 않았습니다.

## 연습 문제

1. (쉬움) `sync.OnceValue` 로 `time.Now()` 를 감싼 `startTime()` 함수를 만들고, 몇 번 불러도 같은 시각이 나오는지 확인하세요. 힌트: 반환 타입이 `func() time.Time` 입니다.
2. (보통) `sync.OnceValues` 로 파일을 읽는 함수를 만들어 존재하지 않는 경로를 두 번 불러 보세요. 힌트: 에러도 캐시되어 두 번째 호출에서 같은 에러가 납니다. 이 동작이 괜찮은 경우와 아닌 경우를 생각해 보세요.
3. (어려움) `strings.Builder` 를 담는 Pool 로 `Join(parts []string) string` 을 만들고, 벤치마크로 Pool 을 쓴 버전과 안 쓴 버전의 `allocs/op` 를 비교해 보세요. 힌트: `go test -bench . -benchmem`, 그리고 Get 한 뒤 Reset 을 잊지 마세요.

## 더 읽기

- [sync 패키지 문서](https://pkg.go.dev/sync) — Once, OnceFunc, OnceValue, OnceValues, Pool 의 정확한 계약
- [Go 1.21 릴리스 노트](https://go.dev/doc/go1.21) — sync.OnceFunc, OnceValue, OnceValues 가 추가된 버전
- [Go 메모리 모델](https://go.dev/ref/mem) — Once 가 "초기화 완료 happens-before Do 의 반환"을 보장하는 방식
- [Go 블로그: Go Concurrency Patterns](https://go.dev/blog/pipelines) — 채널로 자원을 관리하는 방법(Pool 이 아닌 대안)