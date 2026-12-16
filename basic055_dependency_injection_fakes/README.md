## 한 줄 요약

필요한 것을 함수 안에서 직접 만들지 말고 **생성자 인자로 받으세요.** 그리고 받는 타입은 "쓰는 쪽"에서 정의한 작은 interface 로 두면, 테스트에서 fake 를 끼울 수 있습니다. 프레임워크는 필요 없습니다.

## 왜 필요한가

서비스 코드는 DB, 메일 서버, 현재 시각, 외부 API 같은 바깥 세계에 기댑니다. 이것들을 함수 안에서 직접 만들면(`time.Now()`, `smtpMailer{}`) 테스트가 진짜 메일을 보내고, 시각 때문에 결과가 매번 달라지며, "메일 서버가 죽었을 때"처럼 재현하기 어려운 상황은 아예 시험할 수 없습니다. 의존성 주입(DI)은 이 문제를 "필요한 것을 밖에서 넘겨받는다"는 한 문장으로 풉니다.

Java 의 Spring 이나 Guice 는 어노테이션과 컨테이너가 객체 그래프를 만들어 줍니다. Python 은 `unittest.mock.patch` 로 import 된 이름을 런타임에 바꿔치기하고, JavaScript 는 jest 의 `jest.mock` 으로 모듈 자체를 갈아 끼웁니다. 편하지만 "누가 무엇을 쓰는가"가 코드에 드러나지 않습니다.

Go 는 다른 길을 택했습니다. 컨테이너도, 런타임 패치도 없습니다. 구조체 필드에 interface 를 두고 `NewXxx(...)` 생성자에서 받으면 끝입니다. 이것이 가능한 이유는 Go 의 interface 가 **암묵적으로 만족**되기 때문입니다. fake 가 `implements` 를 선언할 필요가 없고, 이미 존재하는 타입에도 나중에 만든 interface 를 붙일 수 있습니다. 그래서 interface 를 구현하는 쪽이 아니라 **사용하는 쪽**에서 정의하는 관용이 나옵니다. 참고 링크의 CodeReviewComments 도 "mocking 을 위해 구현하는 쪽 패키지에 interface 를 미리 정의하지 말라"고 권합니다.

조립은 `main` 한 곳(composition root)에서 손으로 합니다. 코드가 길어 보여도 의존 관계가 전부 눈에 보이고, IDE 의 "정의로 이동"이 그대로 동작합니다.

## 기본 사용

핵심은 세 가지입니다. (1) 필요한 동작만 담은 작은 interface, (2) 그것을 필드로 받는 생성자, (3) 테스트용 fake.

```go
type Notifier interface {
	Notify(msg string) error
}

type Greeter struct {
	n Notifier
}

func NewGreeter(n Notifier) *Greeter {
	return &Greeter{n: n}
}

func (g *Greeter) Hello(name string) error {
	return g.n.Notify("안녕하세요, " + name)
}

// 테스트용 fake: 호출 내용을 기록만 합니다.
type recordNotifier struct {
	got []string
}

func (r *recordNotifier) Notify(msg string) error {
	r.got = append(r.got, msg)
	return nil
}
```

테스트에서는 `r := &recordNotifier{}` 를 만들어 `NewGreeter(r)` 에 넘기고, `Hello` 를 부른 뒤 `r.got` 를 확인합니다. 운영 코드의 `main` 에서는 같은 `NewGreeter` 에 진짜 구현을 넘깁니다.

fake 에는 흔히 세 종류가 있습니다.

- **stub**: 정해진 값만 돌려줍니다(예: 고정 시계).
- **spy**: 호출을 기록해 두었다가 나중에 확인합니다(예: `spyMailer`).
- **fake**: 가볍게 진짜처럼 동작합니다(예: map 으로 만든 `memStore`).

main.go 는 이 셋을 모두 씁니다. 용어를 외울 필요는 없고, "테스트가 확인하려는 것이 무엇인가"에 맞춰 고르면 됩니다.

시각처럼 메서드가 하나뿐인 의존성은 함수 타입으로도 충분합니다.

```go
type nowFunc func() int64

type Token struct {
	issued int64
}

func NewToken(now nowFunc) Token {
	return Token{issued: now()}
}
```

테스트에서는 `NewToken(func() int64 { return 100 })` 처럼 넘기면 됩니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. fake 가 interface 를 만족하지 못하는 문제는 vet 이 아니라 컴파일 단계에서 걸립니다.
- `go run .`: 첫 두 줄(고친 버전)에서 진짜 발송 카운터가 0 인지 보세요. 그다음 「실수 버전」 줄에서는 같은 가입 한 번인데 카운터가 올라갑니다. 마지막 두 줄의 `false`/`true` 는 typed nil 함정입니다.
- `go test -v ./...`: `TestSignupTable/` 아래에 분기별 하위 테스트가 줄지어 PASS 로 나와야 합니다. 이름의 공백은 밑줄로 바뀌어 표시됩니다.

## 실전에서는 이렇게 쓴다

**1. HTTP 핸들러에 의존성 주입.** 핸들러를 만드는 함수가 의존성을 받아 `http.Handler` 를 돌려주는 형태는 서버 코드에서 아주 흔합니다. `net/http/httptest` 와 같이 쓰면 네트워크 없이 테스트됩니다.

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type nameFinder interface {
	Find(id string) (string, bool)
}

type stubFinder map[string]string

func (s stubFinder) Find(id string) (string, bool) {
	v, ok := s[id]
	return v, ok
}

func newHandler(f nameFinder) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := f.Find(r.URL.Query().Get("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "name=%s", name)
	})
}

func main() {
	h := newHandler(stubFinder{"1": "gopher"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/?id=1", nil))
	fmt.Println(rec.Code, rec.Body.String())
}
```

`map` 타입에 메서드를 붙여 stub 으로 쓰는 것도 Go 다운 방법입니다.

**2. 표준 라이브러리 interface 로 받기.** `io.Reader`, `io.Writer` 를 인자로 받는 함수(`json.NewDecoder(r)`, `fmt.Fprintf(w, ...)`)는 이미 DI 입니다. 테스트에서는 `strings.NewReader`, `bytes.Buffer` 가 fake 역할을 합니다. 직접 interface 를 만들기 전에 표준 것으로 충분한지 먼저 보세요.

**3. main 에서 조립.** 실제 서비스의 `main` 은 대개 설정을 읽고, DB 연결을 만들고, `NewXxx(db, mailer, clock)` 을 차례로 부른 뒤 서버를 시작합니다. 이 방식에서 `main` 만 구체 타입을 알고, 나머지 패키지는 interface 만 압니다. main.go 의 `buildApp()` 이 그 축소판입니다. 의존성이 수십 개로 늘어 손으로 조립하기 힘들 때 비로소 `google/wire` 같은 코드 생성 도구를 고려하면 됩니다.

**4. 시간 의존 코드.** 토큰 만료, 캐시 TTL 처럼 시각에 따라 결과가 달라지는 코드는 `Clock` 을 주입해 두면 "정확히 만료 1초 전"을 sleep 없이 시험할 수 있습니다.

## 흔한 실수

### 1. 함수 안에서 직접 만들어 버린다

```go
// 틀린 코드
func (b *BadSignupService) Signup(email string) error {
	m := smtpMailer{}                 // 안에서 직접 생성
	return m.Send(email, "환영합니다") // 테스트에서도 진짜 발송
}
```

컴파일도 되고 동작도 합니다. 문제는 테스트입니다. 가입 테스트를 돌릴 때마다 진짜 구현이 호출됩니다. main.go 출력의 「실수 버전: 진짜 발송 카운터」 줄이 그 증거입니다. 시각도 `time.Now()` 라서 "가입 시각이 정확히 이 값인가"를 단정할 수 없습니다.

원인은 서비스가 구체 타입을 스스로 고른다는 점입니다. 고치려면 필드로 받으세요.

```go
type Mailer interface {
	Send(to, subject string) error
}

type Service struct {
	mailer Mailer
}

func NewService(m Mailer) *Service {
	return &Service{mailer: m}
}

func (s *Service) Welcome(email string) error {
	return s.mailer.Send(email, "환영합니다")
}
```

### 2. 구현하는 쪽에 거대한 interface 를 미리 만든다

```go
// 틀린 코드
type UserRepository interface {
	Save(u User) error
	Exists(email string) bool
	FindByID(id int) (User, error)
	Delete(id int) error
	List(offset, limit int) ([]User, error)
	Count() (int, error)
}
```

Java 에서 "구현 클래스 + 인터페이스 한 쌍"을 습관처럼 만들던 방식입니다. 이러면 가입 서비스가 `Exists` 와 `Save` 만 쓰는데도 fake 가 메서드 여섯 개를 전부 구현해야 합니다. 메서드가 늘 때마다 모든 fake 가 컴파일 오류를 냅니다.

Go 에서는 쓰는 쪽이 자기에게 필요한 만큼만 정의합니다. main.go 의 `UserStore` 는 메서드 둘뿐입니다.

```go
type UserSaver interface {
	Save(email string) error
	Exists(email string) bool
}
```

구체 타입이 메서드를 여섯 개 가지고 있어도 이 interface 를 자동으로 만족합니다.

### 3. 포인터 리시버인데 값을 넘긴다

```go
// 틀린 코드
svc := NewSignupService(newMemStore(), spyMailer{}, fixedClock{t: fixedTime})
```

컴파일 오류가 납니다. 메시지는 대략 다음과 같습니다.

```
cannot use spyMailer{} (value of struct type spyMailer) as Mailer value in argument to NewSignupService: spyMailer does not implement Mailer (method Send has pointer receiver)
```

`Send` 는 `*spyMailer` 에 정의되어 있어 값 `spyMailer` 의 메서드 집합에는 없습니다. 값 리시버로 받으면 기록(`sent`)이 복사본에 쌓일 뿐 원본에는 남지 않으니, 상태를 기록하는 spy 는 어차피 포인터가 맞습니다. `&spyMailer{}` 로 넘기세요.

```go
svc := NewSignupService(newMemStore(), &spyMailer{}, fixedClock{t: fixedTime})
```

### 4. nil 포인터를 interface 에 담고 nil 검사를 믿는다

```go
// 틀린 코드
var p *spyMailer // nil
var m Mailer = p
if m == nil {
	// 여기로 들어오지 않습니다
}
```

`m == nil` 은 `false` 입니다. interface 값은 (타입, 값) 쌍이라, 타입 칸에 `*spyMailer` 가 들어 있으면 값이 nil 이어도 interface 자체는 nil 이 아닙니다. 생성자에서 `if mailer == nil` 로 방어해도 통과하고, 나중에 `Send` 안에서 `s.err` 를 읽는 순간 `panic: runtime error: invalid memory address or nil pointer dereference` 가 납니다. main.go 의 마지막에서 두 번째 출력 줄이 이 값을 보여 줍니다.

해결은 "없다"를 표현할 때 nil 포인터 변수를 interface 에 대입하지 않는 것입니다.

```go
func pick(useReal bool) Mailer {
	if !useReal {
		return nil // 구체 타입 변수를 거치지 않고 바로 nil
	}
	return &spyMailer{}
}
```

가장 확실한 방어는 생성자에서 nil 을 검사하기보다, 조립 지점에서 항상 유효한 구현을 넘기는 것입니다. 선택적 의존성이라면 아무것도 안 하는 구현(no-op)을 하나 만들어 두세요.

### 5. 테스트가 내부 호출 순서에 달라붙는다

```go
// 틀린 코드
// "Exists 가 먼저 호출되고, 그다음 Save, 그다음 Send" 를 호출 로그로 단정한다
if strings.Join(calls, ",") != "Exists,Save,Send" {
	t.Fatal("순서 불일치")
}
```

리팩터링으로 내부 순서를 바꾸면 동작은 같은데 테스트가 깨집니다. 외부에서 보이는 결과(반환 에러, 저장 여부, 보낸 메일 수)를 단정하세요. main_test.go 가 그렇게 합니다. 정말 순서가 요구사항일 때만 호출 순서를 확인하세요.

### 6. 모든 것을 interface 로 만든다

`strings.ToUpper` 나 순수 계산 함수까지 interface 로 감싸는 것은 과잉입니다. fake 가 필요한 곳은 **바깥 세계와의 경계**(I/O, 시간, 난수, 외부 서비스)입니다. 순수 함수는 그냥 직접 부르고 입력과 출력을 검증하면 됩니다.

## 주의할 점

- **fake 와 진짜의 괴리.** `memStore` 는 중복 키 제약, 트랜잭션, 동시성 같은 진짜 DB 의 성질을 흉내 내지 못합니다. fake 로 서비스 로직을 빠르게 검증하되, 저장소 구현 자체는 별도의 통합 테스트(임시 DB, `testcontainers` 등)로 확인하세요.
- **동시성.** main.go 의 `memStore` 와 `spyMailer` 는 map 과 slice 를 보호하지 않습니다. 서비스가 고루틴에서 부르는 구조라면 fake 에 `sync.Mutex` 를 넣고 `go test -race` 로 확인해야 합니다. 이 자료의 코드는 단일 고루틴이라 해당하지 않습니다.
- **interface 에서 반환하지 말기.** 생성자는 보통 구체 타입(`*SignupService`)을 돌려주고, interface 는 받는 쪽에서 정의합니다. 반환 타입을 interface 로 만들면 쓰는 쪽이 구체 타입의 다른 메서드에 접근하지 못하고, 구현이 하나뿐인 interface 만 늘어납니다.
- **전역 변수로 의존성 숨기기.** `var db *sql.DB` 같은 패키지 수준 변수는 편하지만 테스트끼리 상태가 섞이고 `t.Parallel()` 도 위험해집니다. main.go 의 `realSendCount` 가 바로 이 문제의 작은 예이며, 테스트마다 0 으로 초기화해야 했습니다.
- **다른 언어 습관.** Python 의 `patch` 나 JavaScript 의 모듈 mock 처럼 "나중에 이름을 바꿔치기"하는 방식은 Go 에서 기본적으로 통하지 않습니다. 바꿔 끼울 수 있게 처음부터 설계에 구멍(interface 나 함수 필드)을 내야 합니다. 대신 컴파일러가 그 설계를 검증해 줍니다.
- **mock 생성 도구.** `gomock`, `mockery` 같은 도구도 있지만, 메서드가 한두 개인 interface 는 손으로 만든 fake 가 더 읽기 쉽습니다. 메서드가 많아졌다면 먼저 interface 가 너무 큰 것은 아닌지 의심하세요.

## 코드로 확인하기

`go run .` 의 출력은 위에서부터 이렇게 읽습니다.

1. 「고친 버전: fake 가 받은 메일 수 = 1 / 진짜 발송 카운터 = 0」: 가입은 한 번 성공했고, 메일은 `spyMailer` 에만 기록되었습니다. 진짜 발송은 없었다는 뜻입니다.
2. 「고친 버전: 고정 시계로 기록된 가입 시각」: `fixedClock` 덕분에 실행할 때마다 같은 값이 찍힙니다. `time.Now()` 였다면 실행마다 달라졌을 것입니다.
3. 「실수 버전: 진짜 발송 카운터」: 똑같이 가입 한 번인데 서비스가 안에서 `smtpMailer` 를 만들었기 때문에 진짜 구현이 호출되었습니다. 가로챌 방법이 없습니다.
4. 「메일 장애 재현」: 메일 서버가 죽은 상황을 `spyMailer.err` 하나로 재현했고, 가입은 저장되었으며 에러는 `ErrMailFailed` 로 구분됩니다.
5. 「nil 포인터를 담은 인터페이스」 줄: 4번째 실수의 증거입니다. 첫 값이 `false` 입니다.
6. 마지막 줄: `buildApp()` 이 만든 진짜 구현 조합입니다.

main_test.go 는 테이블 주도 테스트로 다섯 가지 분기를 한 번에 시험합니다. 각 행이 `t.Run` 하위 테스트가 됩니다. 이어서 주입한 시계가 쓰이는지, 고친 버전이 진짜 발송을 건드리지 않는지, 메일 장애 때 가입이 유지되는지, typed nil 규칙을 확인합니다. 「실수 버전」의 결과는 단정하지 않습니다.

## 연습 문제

1. `Clock` 처럼 `IDGenerator` interface(`NewID() string`)를 만들어 `User` 에 ID 를 붙이고, 고정 ID 를 돌려주는 fake 로 테스트해 보세요. 힌트: 생성자 인자가 하나 늘어납니다. 호출하는 곳을 컴파일러가 전부 알려 줍니다.
2. `spyMailer` 가 "세 번째 호출부터 실패"하도록 바꾸고, 여러 명을 연속 가입시키는 `SignupMany` 를 만들어 부분 실패를 테스트하세요. 힌트: 호출 횟수를 세는 필드를 하나 두고, 에러는 `errors.Join` 으로 모을 수 있습니다.
3. 서비스 위에 재시도(retry) 래퍼를 `Mailer` 구현체로 만드세요(`retryMailer` 가 다른 `Mailer` 를 감쌉니다). 처음 두 번은 실패하고 세 번째에 성공하는 fake 로 재시도 횟수를 검증하세요. 힌트: 같은 interface 를 구현하면서 같은 interface 를 필드로 가지면 데코레이터가 됩니다. 대기 시간은 함수 필드로 주입하면 sleep 없이 테스트됩니다.

## 더 읽기

- Go Code Review Comments, Interfaces: https://go.dev/wiki/CodeReviewComments#interfaces
- Go FAQ, nil 에러가 nil 이 아닌 이유: https://go.dev/doc/faq#nil_error
- `net/http/httptest` 패키지 문서: https://pkg.go.dev/net/http/httptest
- Go 블로그, Table Driven Tests(Go wiki): https://go.dev/wiki/TableDrivenTests