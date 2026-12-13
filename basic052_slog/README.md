## 한 줄 요약

`log/slog` 는 로그 한 건을 "문장"이 아니라 "메시지 + 키-값 쌍"으로 남기고, 출력 모양(Text·JSON)과 레벨 필터는 핸들러가 정하게 하는 Go 1.21 이후의 표준 로깅 패키지입니다.

## 왜 필요한가

옛 `log` 패키지는 문자열 한 줄을 찍을 뿐입니다. `log.Printf("login user=%s age=%d", ...)` 처럼 쓰면 사람 눈에는 읽히지만, 로그 수집기(Loki, Elasticsearch, Cloud Logging 등)는 이 줄을 정규식으로 쪼개야 합니다. 레벨도 없어서 `[DEBUG]` 같은 접두어를 직접 붙이고 직접 걸러야 했습니다. 그래서 오랫동안 zap, zerolog, logrus 같은 외부 라이브러리가 사실상 표준이었습니다.

다른 언어는 이미 이 문제를 각자 풀었습니다. Python 의 `logging` 은 레벨·핸들러·포매터가 분리되어 있고, Java 는 SLF4J + Logback, JavaScript 는 pino·winston 을 씁니다. 구조화 로그가 필요하면 Python 은 `extra=` 나 `structlog`, Java 는 MDC 나 Logstash 인코더를 얹습니다. 모두 "외부 도구를 고르는 일"에서 시작합니다.

Go 의 선택은 두 가지입니다. 첫째, 표준 라이브러리에 구조화 로깅을 넣었습니다(공식 블로그 글 참고). 둘째, 로거(`slog.Logger`)와 백엔드(`slog.Handler` 인터페이스)를 분리했습니다. 코드는 `logger.Info("login", "user", "kim")` 만 쓰고, 개발 중에는 Text, 운영에서는 JSON, 테스트에서는 버퍼로 보내는 일은 핸들러만 바꿔서 합니다. 기존 zap 같은 라이브러리도 `slog.Handler` 를 구현해 끼울 수 있어서, 라이브러리끼리 로거 타입이 달라 못 섞이던 문제가 줄어듭니다.

## 기본 사용

가장 작은 형태입니다. 메시지는 고정 문자열로 두고, 바뀌는 값은 키-값 쌍으로 뒤에 붙입니다.

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("login", "user", "kim", "age", 30)
}
```

핸들러를 바꾸면 같은 호출이 다른 모양으로 나옵니다. `NewTextHandler` 는 `key=value`, `NewJSONHandler` 는 한 줄에 JSON 객체 하나를 씁니다. 시각은 `time` 키, 레벨은 `level`, 메시지는 `msg` 로 자동 추가됩니다.

레벨은 Debug(-4), Info(0), Warn(4), Error(8) 네 개입니다. 핸들러 옵션의 `Level` 보다 낮은 로그는 버려집니다. 기본값은 Info 라서 Debug 는 안 보입니다. 실행 중에 바꾸고 싶으면 `slog.LevelVar` 를 씁니다.

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	var lv slog.LevelVar
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: &lv}))
	logger.Debug("안 보임")
	lv.Set(slog.LevelDebug)
	logger.Debug("이제 보임", "k", 1)
}
```

공통 속성은 `With`, 묶음은 `WithGroup` 으로 만듭니다. 둘 다 **새 로거를 반환**합니다. Text 에서는 `req.method=GET`, JSON 에서는 `"req":{"method":"GET"}` 로 나옵니다. 기존 `log` 를 쓰는 코드에는 `slog.NewLogLogger` 로 `*log.Logger` 를 만들어 연결하고, 프로그램 전체 기본 로거는 `slog.SetDefault` 로 바꿉니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없어야 합니다. vet 에는 slog 전용 검사가 있어서, `logger.Info("x", "user")` 처럼 짝이 안 맞는 호출을 리터럴로 쓰면 여기서 경고합니다. main.go 는 일부러 슬라이스로 넘겨 이 검사를 피했습니다.
- `go run .`: 「실수 버전: Sprintf 로 메시지에 값 섞기」에서는 `msg` 안에 `user=kim age=30` 이 통째로 들어 있고, 「고친 버전」에서는 `user=kim`, `age=30` 이 `msg` 밖에 따로 있는지 비교해 보세요. 「인자 개수가 홀수」 출력에서 `!BADKEY` 를 찾아 보세요. 「레벨 Info」와 「레벨 Debug」의 줄 수 차이, 마지막 `LevelVar` 줄의 `0 / 1` 도 확인하세요.
- `go test -v ./...`: `TestStructuredFixed`, `TestLevels`, `TestDynamicLevel`, `TestJSONHandler` 와 하위 테스트가 모두 PASS 여야 합니다.

## 실전에서는 이렇게 쓴다

**1. 서비스 시작 시 환경에 따라 핸들러를 고르고 기본 로거로 등록**

```go
package main

import (
	"log/slog"
	"os"
)

func setupLogger(production bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var h slog.Handler
	if production {
		h = slog.NewJSONHandler(os.Stdout, opts) // 수집기가 파싱
	} else {
		h = slog.NewTextHandler(os.Stderr, opts) // 사람이 읽음
	}
	return slog.New(h)
}

func main() {
	slog.SetDefault(setupLogger(false))
	slog.Info("서버 시작", "addr", ":8080")
}
```

`SetDefault` 를 해 두면 `slog.Info(...)` 같은 패키지 함수와 기존 `log.Print` 가 모두 이 핸들러로 나갑니다.

**2. 요청마다 `With` 로 요청 ID 를 붙인 로거 만들기**

```go
package main

import (
	"log/slog"
	"net/http"
)

func handle(base *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := base.With("method", r.Method, "path", r.URL.Path)
		l.Info("요청 수신")
		w.WriteHeader(http.StatusOK)
		l.Info("응답 완료", "status", http.StatusOK)
	}
}

func main() {
	_ = handle(slog.Default())
}
```

한 요청에서 나온 모든 로그에 같은 필드가 붙어, 수집기에서 `path` 로 한 번에 모아 볼 수 있습니다.

**3. 에러는 `"err", err` 로 남기기.** 관용적으로 키는 `err` 또는 `error` 를 쓰고, 메시지에는 무엇을 하다 실패했는지만 적습니다. 예: `slog.Error("파일 열기 실패", "path", p, "err", err)`.

**4. 테스트에서는 `bytes.Buffer` 로 보내 검증하기.** 이 자료의 main_test.go 가 그렇게 합니다.

## 흔한 실수

### 1. 값을 메시지 문자열에 Sprintf 로 섞기

```go
// 틀린 코드
package main

import (
	"fmt"
	"log/slog"
)

func main() {
	slog.Info(fmt.Sprintf("login user=%s age=%d", "kim", 30))
}
```

컴파일도 되고 로그도 찍히지만, 값이 전부 `msg` 한 덩어리 안에 들어갑니다. 수집기에서 `user=kim` 으로 검색·집계하려면 다시 문자열을 파싱해야 하고, 메시지가 매번 달라져서 "같은 종류의 로그" 로 묶기도 어렵습니다. 옛 `log` 습관 그대로 쓴 결과입니다. 메시지는 고정하고 값은 쌍으로 넘기세요.

```go
package main

import "log/slog"

func main() {
	slog.Info("login", "user", "kim", "age", 30)
}
```

### 2. 키-값 인자 개수가 홀수

```go
// 틀린 코드
package main

import "log/slog"

func main() {
	slog.Info("login", "user", "kim", "age")
}
```

panic 은 나지 않습니다. 마지막 `"age"` 는 짝이 없어서 `!BADKEY=age` 라는 이상한 필드가 되고, 값 30 은 어디에도 없습니다(main.go 의 「실수 버전: 인자 개수가 홀수」로 확인). 로깅은 장애 때 보는 것이라, 조용히 틀리는 게 가장 나쁩니다. `go vet` 이 리터럴 호출은 잡아 주니 CI 에 넣어 두세요. 더 안전하게 하려면 `slog.String`, `slog.Int` 같은 타입 있는 Attr 와 `LogAttrs` 를 씁니다.

```go
package main

import (
	"context"
	"log/slog"
)

func main() {
	slog.LogAttrs(context.Background(), slog.LevelInfo, "login",
		slog.String("user", "kim"), slog.Int("age", 30))
}
```

### 3. Debug 로그가 안 나온다고 당황하기

```go
// 틀린 코드
package main

import (
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	logger.Debug("여기까지 왔다", "step", 1) // 아무것도 안 찍힘
}
```

에러도 경고도 없이 출력이 비어 있습니다. 옵션이 `nil` 이면 최소 레벨이 Info 라서 Debug 가 버려지기 때문입니다. 핸들러 옵션에 `Level` 을 주세요. 운영 중에 켜고 끄고 싶다면 `LevelVar` 를 씁니다.

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))
	logger.Debug("여기까지 왔다", "step", 1)
}
```

### 4. With 의 반환값을 버리기

```go
// 틀린 코드
package main

import "log/slog"

func main() {
	l := slog.Default()
	l.With("request_id", "abc-1") // 결과를 버림
	l.Info("start")               // request_id 없음
}
```

함수 호출은 반환값을 버려도 컴파일됩니다. 그래서 오류도 없이 `request_id` 만 빠집니다. `With` 는 원본을 고치지 않고 새 로거를 돌려줍니다. 받아서 쓰세요.

```go
package main

import "log/slog"

func main() {
	l := slog.Default().With("request_id", "abc-1")
	l.Info("start")
}
```

### 5. 쓰지 않는 변수나 import 남기기

`slog` 를 시험하다 로거를 만들어 놓고 안 쓰면 Go 에서는 경고가 아니라 컴파일 오류입니다.

```go
// 틀린 코드
package main

import (
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
}
```

`declared and not used: logger` 오류가 납니다. 변수를 쓰거나 지우세요.

## 주의할 점

- **기본 로거의 출력 모양은 옛 `log` 와 같습니다.** `slog.Info(...)` 를 `SetDefault` 없이 쓰면 `2026/12/14 10:00:00 INFO msg k=v` 같은 옛 스타일 줄이 나옵니다. JSON 이 나올 거라 기대하면 안 됩니다. 핸들러를 직접 만들어 `SetDefault` 해야 합니다.
- **인자 평가 비용은 레벨과 상관없이 듭니다.** `logger.Debug("dump", "data", expensive())` 에서 Debug 가 꺼져 있어도 `expensive()` 는 실행됩니다. 비싼 값은 `if logger.Enabled(ctx, slog.LevelDebug) { ... }` 로 감싸거나, `slog.LogValuer` 를 구현해 출력될 때만 계산하게 하세요.
- **`WithGroup` 은 그 뒤에 붙는 모든 속성에 영향을 줍니다.** 그룹을 연 로거로 `With` 한 속성도 그룹 안에 들어갑니다. 공통 속성은 그룹을 열기 전에 붙이세요.
- **ReplaceAttr 는 시연·민감 정보 가림용이지만 모든 속성마다 호출됩니다.** 무거운 일을 넣으면 로그 경로가 느려집니다. 이 자료는 `time` 을 지워 출력을 고정했는데, 운영에서는 지우면 안 됩니다.
- **Python·Java 습관 주의.** `logger.info("a %s", x)` 식 포맷 인자는 없습니다. `slog` 의 뒤 인자는 포맷 값이 아니라 키-값 쌍입니다. 또 레벨 이름도 `WARN`, `ERROR` 이고 `FATAL`·`CRITICAL` 은 없습니다. 종료는 `os.Exit(1)` 로 직접 합니다.
- **Go 버전.** `log/slog` 는 Go 1.21 에 들어왔습니다. 그 이전 버전에서는 `golang.org/x/exp/slog` 였습니다. go.mod 의 go 버전이 낮으면 import 가 안 됩니다.
- **동시 사용은 안전하지만 한 줄 단위로만 그렇습니다.** 내장 핸들러는 한 건의 출력이 섞이지 않게 잠그고 씁니다. 다만 여러 고루틴 로그의 줄 순서는 보장되지 않습니다.

## 코드로 확인하기

`go run .` 의 첫 구역은 옛 `log` 입니다. 값이 문장 안에 섞여 있습니다. 「실수 버전: Sprintf」는 `msg="login user=kim age=30"` 처럼 전체가 `msg` 로 들어간 것이고, 「고친 버전」은 `msg=login user=kim age=30` 으로 필드가 분리된 것입니다. 겉보기는 비슷해도 JSON 핸들러로 바꾸면 차이가 확연해집니다. 「JSON 핸들러」 구역의 `user`, `age` 가 독립 키인 것을 보세요.

「인자 개수가 홀수」는 마지막 인자가 `!BADKEY` 가 되어 값이 사라지는 것을 보여 줍니다. 「With 반환값 버림」 출력에는 `request_id` 가 없고, 바로 위 「With 로 공통 속성」에는 두 줄 모두 있습니다. 레벨 구역에서는 Info 가 3줄, Debug 가 4줄입니다. 마지막 `LevelVar` 줄은 변경 전 0줄, 변경 후 1줄이 나옵니다.

main_test.go 는 고친 버전과 기본 동작만 검증합니다. 테이블 주도 테스트로 필드가 `key=value` 로 분리되는지, 레벨별 줄 수가 맞는지, `LevelVar` 가 동적으로 반영되는지, JSON 출력이 실제로 파싱되고 그룹이 중첩 객체가 되는지 확인합니다.

## 연습 문제

1. `slog.NewTextHandler` 로 `os.Stdout` 에 `Warn` 레벨 로그를 찍되, 레벨이 Error 이상일 때만 보이도록 옵션을 바꿔 보세요. (힌트: `HandlerOptions.Level`)
2. 로그 속성 `password` 의 값을 `"***"` 로 바꿔 찍는 `ReplaceAttr` 를 작성해 보세요. (힌트: `a.Key` 를 비교하고 `slog.String` 으로 새 Attr 반환)
3. `type User struct{ ID int; Name string }` 에 `LogValue() slog.Value` 를 구현해 `slog.Info("x", "user", u)` 가 `user.id=1 user.name=kim` 처럼 나오게 해 보세요. (힌트: `slog.GroupValue` 와 `slog.Attr`)

## 더 읽기

- 공식 블로그: [Structured Logging with slog](https://go.dev/blog/slog)
- 패키지 문서: [pkg.go.dev/log/slog](https://pkg.go.dev/log/slog)
- 핸들러를 직접 작성하는 가이드: [Handler Writing Guide](https://github.com/golang/example/blob/master/slog-handler-guide/README.md)