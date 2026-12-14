# 함수형 옵션 패턴 (Functional Options)

## 한 줄 요약

생성자는 필수값만 인자로 받고, 나머지 설정은 `func(*T)` 타입의 옵션을 가변 인자로 받아서 기본값 위에 차례로 덮어씌우는 패턴입니다.

## 왜 필요한가

설정이 많은 객체를 만들 때 흔히 세 가지 길이 있습니다. 첫째는 인자를 줄줄이 늘어놓는 것(`NewServer(addr, 8080, 30*time.Second, 3, false)`)인데, 읽기 어렵고 인자를 하나 추가할 때마다 모든 호출 지점이 깨집니다. 둘째는 생성자를 여러 개 만드는 것인데, 조합이 늘면 감당이 안 됩니다. 셋째는 설정 구조체를 넘기는 것입니다. 이 방법은 괜찮지만 Go 에서는 약점이 하나 있습니다. 필드를 안 채운 것과 0 을 채운 것을 구분할 수 없다는 점입니다.

다른 언어에서는 이 문제를 언어 기능으로 풉니다. Python 은 키워드 인자와 기본값(`Server(addr, port=9090)`), JavaScript 는 옵션 객체와 구조 분해(`{ port = 8080 } = {}`), Java 는 Builder 패턴(`new Server.Builder(addr).port(9090).build()`)을 씁니다. Go 에는 키워드 인자도 기본 인자값도 오버로딩도 없습니다. Go 는 언어를 키우는 대신 함수가 일급 값이라는 기존 기능으로 문제를 풀었습니다. 옵션 하나가 곧 함수이고, 그 함수 안에서 값을 검증하고 필드를 바꿉니다.

이 방식의 장점은 호출부가 읽기 쉽다는 점, 옵션을 나중에 추가해도 기존 호출이 깨지지 않는다는 점(라이브러리의 하위 호환), 0 을 명시적으로 줄 수 있다는 점, 옵션마다 검증과 문서를 붙일 수 있다는 점입니다. 단점은 구조체보다 코드가 길고, 옵션 함수마다 클로저가 생긴다는 점, 그리고 설정값을 JSON 이나 YAML 에서 읽어 오는 경우에는 구조체가 훨씬 자연스럽다는 점입니다. 참고 글(Dave Cheney)은 이 패턴을 공개 API 를 친절하게 만드는 방법으로 소개합니다.

## 기본 사용

핵심은 세 부분입니다. 타입 하나, 옵션을 만드는 함수들, 옵션을 적용하는 생성자입니다.

```go
import "time"

type Client struct {
	timeout time.Duration
	retries int
}

type Opt func(*Client)

func WithTimeout(d time.Duration) Opt {
	return func(c *Client) { c.timeout = d }
}

func NewClient(opts ...Opt) *Client {
	c := &Client{timeout: 10 * time.Second, retries: 3} // 기본값 먼저
	for _, o := range opts {
		o(c) // 옵션이 덮어씀
	}
	return c
}
```

호출은 `NewClient(WithTimeout(time.Second))` 처럼 합니다. 옵션이 없으면 `NewClient()` 로 기본값 객체를 얻습니다. main.go 는 여기에 한 단계를 더해 옵션이 `error` 를 돌려주게 했습니다. 잘못된 포트를 넣으면 생성 시점에 `옵션 적용 실패: 잘못된 포트: 70000` 같은 메시지로 바로 알 수 있습니다.

필수값은 옵션이 아니라 일반 인자로 받으세요. 주소가 없는 서버는 의미가 없으므로 `NewServer(addr string, opts ...Option)` 처럼 둡니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 옵션 함수 시그니처나 포맷 문자열에 문제가 있으면 여기서 잡힙니다.
- `go run .`: 세 구역(기본 사용, 제로값 문제, 슬라이스 별칭)이 차례로 나옵니다. 「실수 버전」 줄의 retries 값과 「고친 버전」 줄의 값이 다른지, 태그 슬라이스가 바뀌었는지 안 바뀌었는지를 비교해 보세요.
- `go test -v ./...`: `TestNewServer` 아래에 `t.Run` 으로 나뉜 하위 테스트 이름이 보이고 모두 PASS 여야 합니다.

## 실전에서는 이렇게 쓴다

**1. gRPC 와 zap.** `grpc.NewServer(grpc.Creds(creds), grpc.MaxRecvMsgSize(n))`, `zap.New(core, zap.AddCaller())` 처럼 유명 라이브러리가 이 패턴을 씁니다. 라이브러리는 버전이 올라가며 옵션이 계속 늘어나는데, 옵션 방식이면 기존 사용자의 코드가 깨지지 않습니다.

**2. 테스트용 기본 옵션 덮어쓰기.** 애플리케이션에서 공통 옵션 묶음을 슬라이스로 만들어 두고, 테스트에서 뒤에 옵션을 덧붙여 덮어씁니다.

```go
import "time"

type Worker struct{ poll time.Duration }

type WorkerOpt func(*Worker)

func WithPoll(d time.Duration) WorkerOpt {
	return func(w *Worker) { w.poll = d }
}

func NewWorker(opts ...WorkerOpt) *Worker {
	w := &Worker{poll: time.Second}
	for _, o := range opts {
		o(w)
	}
	return w
}

func prodWorker() *Worker {
	base := []WorkerOpt{WithPoll(5 * time.Second)}
	return NewWorker(base...)
}

func testWorker() *Worker {
	base := []WorkerOpt{WithPoll(5 * time.Second)}
	return NewWorker(append(base, WithPoll(time.Millisecond))...) // 나중 것이 이김
}
```

**3. 구조체 방식이 더 나은 경우.** 표준 라이브러리의 `http.Server` 는 구조체를 직접 채웁니다. `&http.Server{Addr: ":8080", ReadTimeout: 5 * time.Second}` 처럼요. 필드가 대부분 제로값이 유효하고, 설정을 파일에서 읽어 오는 경우라면 구조체가 단순하고 충분합니다. `log/slog` 도 `slog.HandlerOptions` 구조체를 씁니다. 패턴은 만능이 아니라 선택지입니다.

## 흔한 실수

### 옵션을 호출하지 않고 함수 자체를 넘김

```go
// 틀린 코드
s, err := NewServer("localhost", WithTLS)
```

컴파일 오류가 납니다. 메시지는 대략 `cannot use WithTLS (value of type func() Option) as Option value in argument to NewServer` 입니다. `WithTLS` 는 옵션이 아니라 「옵션을 만드는 함수」이기 때문입니다. 괄호를 붙여 호출해야 Option 이 나옵니다.

```go
s, err := NewServer("localhost", WithTLS())
```

인자 없는 옵션도 `WithTLS()` 처럼 일관되게 호출 형태로 만들어 두는 것이 이 패턴의 약속입니다.

### 구조체 설정에서 「제로값이면 기본값」으로 처리

```go
// 틀린 코드
if cfg.Retries == 0 {
	s.retries = 3
}
```

사용자가 `Config{Retries: 0}` 으로 재시도를 끄고 싶어도 코드는 「안 채웠다」고 판단해서 3 을 넣습니다. 컴파일 오류도 panic 도 없이 조용히 틀리는 것이 가장 위험합니다. main.go 의 「실수 버전(구조체)」 줄이 이것을 보여 줍니다. 옵션 방식에서는 `WithRetries(0)` 이 「0 을 명시했다」는 사실이 함수 호출로 남기 때문에 구분됩니다. 구조체로 풀려면 `*int` 포인터 필드를 쓰는 방법이 있지만 호출부가 지저분해집니다.

```go
func WithRetries(n int) Option {
	return func(s *Server) error {
		if n < 0 {
			return fmt.Errorf("재시도 횟수는 0 이상이어야 합니다: %d", n)
		}
		s.retries = n
		return nil
	}
}
```

### 슬라이스나 맵을 복사하지 않고 저장

```go
// 틀린 코드
func WithTags(tags ...string) Option {
	return func(s *Server) error {
		s.tags = tags // 호출자의 슬라이스와 같은 배열을 공유
		return nil
	}
}
```

`WithTags(list...)` 로 부르면 `tags` 는 `list` 와 같은 배열을 가리킵니다. 호출자가 이후에 `list[0] = "바뀜"` 을 하면 서버의 설정도 같이 바뀝니다. 에러도 없고, 나중에 엉뚱한 곳에서 이상한 값으로 발견됩니다. main.go 의 「실수 버전」 출력에서 확인할 수 있습니다. 고치려면 복사해서 저장합니다.

```go
func cloneTags(tags []string) []string {
	return append([]string(nil), tags...)
}
```

### nil 옵션을 그대로 호출

```go
// 틀린 코드
for _, opt := range opts {
	if err := opt(s); err != nil { // opt 가 nil 이면 panic
		return nil, err
	}
}
```

조건부로 옵션을 만들다가 `var o Option` 을 그대로 넘기면 `panic: runtime error: invalid memory address or nil pointer dereference` 가 납니다. 라이브러리 생성자라면 `if opt == nil { continue }` 로 방어하는 편이 친절합니다. 테스트 `nil 옵션 무시` 케이스가 이 동작을 고정합니다.

### 필수값까지 옵션으로 만듦

```go
// 틀린 코드
srv, err := NewServer(WithAddr("localhost")) // addr 를 빼먹어도 컴파일은 됨
```

옵션은 모두 「생략 가능」이어야 합니다. 필수값을 옵션으로 만들면 빼먹어도 컴파일러가 알려 주지 않고 런타임에야 오류가 납니다. 필수값은 일반 인자로 받아서 컴파일러가 강제하게 하세요.

### 옵션 안에서 검증하지 않고 방치

음수 타임아웃이나 범위 밖 포트를 그냥 대입하면, 서버가 시작된 한참 뒤에야 이상한 동작으로 나타납니다. 옵션이 `error` 를 돌려주게 하고 생성자에서 `%w` 로 감싸 올리면 호출한 줄에서 바로 원인이 보입니다.

## 주의할 점

- **옵션 순서가 의미를 가집니다.** 같은 옵션을 두 번 주면 나중 것이 이깁니다. 옵션끼리 서로 의존하면(예: 한 옵션이 다른 옵션이 설정한 값을 읽음) 순서에 따라 결과가 달라집니다. 가능하면 옵션은 서로 독립적으로 만들고, 상호 검증이 필요하면 모든 옵션을 적용한 뒤 생성자 끝에서 한 번 하세요.
- **외부 패키지에서 새 옵션을 만들 수 있는지는 설계 선택입니다.** `type Option func(*Server)` 의 인자가 소문자 필드를 가진 구조체이면, 다른 패키지는 필드를 직접 못 건드리므로 옵션을 새로 정의할 수 없습니다. 이것을 의도적으로 막을 수도, 인터페이스 방식으로 열 수도 있습니다.
- **godoc 에서의 발견성.** 옵션이 `WithXxx` 함수로 흩어져 있어 구조체처럼 필드 목록 하나로 볼 수 없습니다. 이름 규칙(`With` 접두사)을 지키고 각 함수에 문서 주석을 꼭 달아야 사용자가 찾을 수 있습니다.
- **성능.** 옵션마다 클로저가 만들어져 힙 할당이 생길 수 있습니다. 서버 시작 시 한 번 만드는 객체에는 무시해도 되지만, 요청마다 수만 번 만드는 작은 객체에는 구조체가 더 낫습니다. 감으로 판단하지 말고 벤치마크로 확인하세요.
- **다른 언어 습관.** Java 의 Builder 는 `build()` 를 부르기 전까지 객체가 미완성이지만, Go 의 옵션 패턴은 생성자 호출 한 번으로 완성된 객체가 나옵니다. 불변에 가깝게 쓰기 좋지만, 생성 후 설정 변경이 필요하면 별도 메서드를 제공해야 합니다.
- **포인터 옵션을 재사용할 때.** 옵션 슬라이스를 여러 곳에서 재사용하는 것은 안전하지만, 옵션 내부 클로저가 가변 상태(슬라이스, 맵)를 캡처하고 있으면 여러 객체가 그것을 공유합니다. 복사 규칙을 지키세요.

## 코드로 확인하기

`go run .` 은 세 구역을 출력합니다.

1. **기본 사용**: 옵션을 준 서버, 옵션이 없는 기본값 서버, 잘못된 포트를 준 오류가 차례로 나옵니다. 오류 메시지가 `옵션 적용 실패:` 로 시작해 원인까지 이어지는 것을 보세요.
2. **제로값 문제**: 「실수 버전(구조체)」 줄은 재시도 0 을 원했는데 기본값 쪽 숫자가 나오고, 「고친 버전(옵션)」 줄은 0 이 나옵니다. 같은 의도인데 결과가 다른 이유는 구조체에서는 「안 채움」과 「0」이 같은 값이기 때문입니다.
3. **슬라이스 별칭**: 「실수 버전」 줄은 호출자가 고친 값이 서버 태그에 나타나고, 「고친 버전」 줄은 처음 값 그대로입니다. 복사했는지 여부가 차이입니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestNewServer` 는 테이블과 `t.Run` 으로 기본값, 정상 옵션, 검증 실패, nil 옵션 무시를 확인하고, `TestOptionOrder` 는 나중 옵션이 이기는 규칙을, `TestWithTagsCopies` 는 복사를, `TestExplicitZeroRetries` 는 0 을 명시할 수 있음을 확인합니다.

## 연습 문제

1. `WithName(name string)` 옵션을 `Server` 에 추가하고, 빈 문자열이면 오류를 돌려주게 해 보세요. (힌트: `WithPort` 와 같은 모양으로 `error` 를 반환합니다.)
2. 옵션 묶음을 하나로 합치는 `Chain(opts ...Option) Option` 을 만들어 보세요. (힌트: 내부에서 순서대로 호출하다가 첫 오류에서 멈춥니다.)
3. 구조체 `Config` 로도 받고 옵션으로도 받는 `WithConfig(cfg Config) Option` 을 설계해 보세요. 제로값 문제를 어떻게 피할지가 핵심입니다. (힌트: 포인터 필드를 쓰거나, 설정 파일 필드에 `Set` 여부를 따로 둬 보세요.)

## 더 읽기

- Dave Cheney, Functional options for friendly APIs: https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis
- Rob Pike, Self-referential functions and the design of options: https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html
- Go 공식 블로그, Effective Go: https://go.dev/doc/effective_go