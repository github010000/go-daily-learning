# 주제 49: HTTP 서버 (net/http, Go 1.22 라우팅, httptest)

## 한 줄 요약

`http.ServeMux` 에 `"GET /items/{id}"` 같은 패턴으로 핸들러를 등록하고, `httptest.NewRecorder` 로 포트를 열지 않고도 핸들러를 직접 불러 테스트한다.

## 왜 필요한가

웹 서버가 하는 일은 결국 "요청의 메서드와 경로를 보고 알맞은 함수를 부르는 것"입니다. Python 은 Flask 의 `@app.get("/items/<id>")`, JavaScript 는 Express 의 `app.get("/items/:id", ...)`, Java 는 Spring 의 `@GetMapping("/items/{id}")` 처럼 대개 프레임워크가 이 라우팅을 맡습니다. 경로 변수와 메서드 구분이 기본 기능이기 때문입니다.

Go 는 오랫동안 표준 라이브러리의 `ServeMux` 가 경로 접두사만 비교했습니다. 메서드 구분과 경로 변수가 없어서 gorilla/mux, chi 같은 외부 라우터를 쓰는 일이 많았습니다. Go 1.22 부터 `ServeMux` 가 메서드와 `{id}` 와일드카드를 직접 이해합니다. 외부 의존성 없이 작은 API 서버를 만들 수 있게 된 것입니다. 정규식 라우팅이나 미들웨어 체인 같은 기능은 일부러 넣지 않았습니다. 표준 라이브러리는 작고 예측 가능하게 두고, 필요하면 `http.Handler` 인터페이스 위에 얹게 한 설계입니다.

또 하나의 차이는 테스트입니다. Go 의 `http.Handler` 는 `ServeHTTP(w, r)` 메서드 하나짜리 인터페이스이고, 요청과 응답은 평범한 구조체입니다. 그래서 서버를 띄우지 않고 `httptest.NewRequest` 로 요청을 만들어 `mux.ServeHTTP(rec, req)` 를 부르면 끝입니다. 포트 충돌도, 네트워크 지연도 없어 빠르고 결정적인 테스트가 됩니다. 이 자료의 코드는 실제 포트를 한 번도 열지 않습니다.

## 기본 사용

핸들러는 `func(w http.ResponseWriter, r *http.Request)` 모양입니다. 패턴은 `"메서드 경로"` 형식이고, 경로 변수는 `r.PathValue("이름")` 으로 읽습니다.

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "안녕, %s\n", r.PathValue("name"))
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/hello/go", nil))
	fmt.Print(rec.Code, " ", rec.Body.String())
}
```

알아야 할 규칙은 다섯 가지입니다.

- `GET` 패턴은 `HEAD` 도 받습니다. 다른 메서드가 오면 `ServeMux` 가 알아서 405 와 `Allow` 헤더로 응답합니다.
- 더 구체적인 패턴이 이깁니다. `GET /items/latest` 와 `GET /items/{id}` 를 함께 등록해도 `/items/latest` 는 앞의 것으로 갑니다.
- 끝에 `{$}` 를 붙이면 정확히 그 경로만 맞습니다. 예: `"GET /{$}"` 는 루트만 받습니다.
- `{path...}` 는 나머지 경로 전체를 받습니다.
- 응답은 헤더 설정, `WriteHeader`, 본문 쓰기 순서로 합니다. `Write` 를 먼저 부르면 상태 코드는 자동으로 200 이 됩니다.

테스트는 이렇게 씁니다. 파일 이름은 `main_test.go` 입니다.

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHello(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/ping", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "pong" {
		t.Fatalf("code=%d body=%q", rec.Code, rec.Body.String())
	}
}

func main() {}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무것도 출력되지 않으면 정상입니다. 경고가 나오면 먼저 읽으세요.
- `go run .`: 「실수 1」의 실수 버전 본문에 오류 문구와 `id=0 처리 계속` 이 함께 찍히는지 보세요. 「실수 2」에서는 실수 버전이 POST 를 받아 버리고, 고친 버전은 405 와 `Allow` 헤더를 돌려줍니다. 「실수 3」에서는 실수 버전의 상태 코드가 404 가 아닌 것을 확인하세요.
- `go test -v ./...`: `TestGetItem` 아래에 `t.Run` 의 하위 테스트 이름이 줄줄이 나오고 모두 `PASS` 여야 합니다.

이 코드는 Go 1.22 이상이 필요합니다. `go.mod` 의 `go` 줄이 1.22 이상인지 확인하세요 (「주의할 점」 참고).

## 실전에서는 이렇게 쓴다

**1. 서버 구조체에 핸들러를 메서드로 달고 라우팅은 한 함수에 모은다.** main.go 의 `NewMux(store)` 가 그 모양입니다. 실제 서비스에서는 `main` 에서 `http.ListenAndServe(":8080", NewMux(store))` 를 부르고, 테스트에서는 같은 `NewMux` 에 `ServeHTTP` 로 요청을 넣습니다. 의존성(DB 등)은 구조체 필드로 주입합니다.

**2. 미들웨어는 `http.Handler` 를 감싸는 함수로 만든다.**

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("요청:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "pong")
	})
	h := logging(mux)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/ping", nil))
}
```

로깅, 인증, 복구(recover)가 모두 이 모양입니다. `*ServeMux` 도 `http.Handler` 이므로 겹겹이 감쌀 수 있습니다.

**3. 표 주도 테스트로 상태 코드를 훑는다.** 이 자료의 `TestGetItem` 처럼 경로와 기대 상태 코드를 표로 만들고 `t.Run` 으로 돌립니다. 표준 라이브러리의 `net/http` 자체 테스트도 같은 방식으로 `httptest.NewRecorder` 를 씁니다.

## 흔한 실수

### 1. http.Error 뒤에 return 을 빼먹는다

```go
// 틀린 코드
func handler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id 는 숫자여야 합니다", http.StatusBadRequest)
	}
	fmt.Fprintf(w, "id=%d 처리 계속\n", id)
}
```

컴파일도 되고 상태 코드도 400 으로 나갑니다. 그런데 본문에는 오류 문구 뒤에 `id=0 처리 계속` 이 이어서 붙습니다. 더 나쁜 경우에는 오류를 낸 뒤 DB 쓰기까지 실행해 버립니다. `http.Error` 는 응답을 쓸 뿐 함수를 끝내 주지 않기 때문입니다. 다른 언어의 `abort()`, `throw` 와 다릅니다. `Atoi` 실패 시 `id` 가 0 이 된다는 점도 함정을 키웁니다.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id 는 숫자여야 합니다", http.StatusBadRequest)
		return // 오류 응답을 썼으면 반드시 끝낸다
	}
	fmt.Fprintf(w, "id=%d\n", id)
}
```

### 2. 메서드 없는 패턴으로 등록한다

```go
// 틀린 코드
mux.HandleFunc("/items/", deleteHandler)
```

의도는 DELETE 전용이었는데, 메서드가 없는 패턴은 GET, POST 등 모든 메서드를 받습니다. 크롤러가 보낸 GET 하나로 삭제가 실행될 수 있습니다. 또 끝의 `/` 때문에 `/items/1/2/3` 같은 하위 경로도 전부 이 핸들러로 들어옵니다. 에러도 경고도 없어서 알아차리기 어렵습니다. 메서드와 경로 변수를 명시하세요.

```go
mux.HandleFunc("DELETE /items/{id}", deleteHandler)
```

고친 뒤에 `POST /items/1` 을 보내면 405 와 `Allow` 헤더를 돌려줍니다. 정확한 값은 `go run .` 출력에서 확인하세요.

### 3. 상태 코드를 본문을 쓴 다음에 정한다

```go
// 틀린 코드
func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "없는 항목입니다")
	w.WriteHeader(http.StatusNotFound)
}
```

`Write` 를 부르는 순간 헤더가 확정되어 상태 코드가 200 으로 나갑니다. 이후의 `WriteHeader` 는 무시됩니다. 실제 서버에서는 `superfluous response.WriteHeader call` 이라는 로그가 남습니다. 클라이언트는 404 를 받지 못해 오류인 줄 모릅니다. 순서는 항상 헤더, 상태 코드, 본문입니다.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, "없는 항목입니다")
}
```

### 4. 겹치는 패턴을 등록해서 시작 시 panic 이 난다

```go
// 틀린 코드
mux.HandleFunc("GET /items/{id}", a)
mux.HandleFunc("GET /items/{name}", b)
```

두 패턴은 어느 한쪽이 더 구체적이지 않고 같은 요청과 맞아 서로 충돌합니다. `HandleFunc` 가 등록 시점에 panic 을 일으키고, 메시지에 `conflicts with` 가 들어갑니다. 같은 패턴을 두 번 등록해도 마찬가지입니다. 서버가 뜨자마자 죽으니 발견은 쉽습니다. 와일드카드 이름은 하나로 통일하세요.

### 5. 와일드카드 이름을 틀리게 읽는다

```go
// 틀린 코드
mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, r.PathValue("ID"))
})
```

패턴에 없는 이름이나 대소문자가 다른 이름은 에러 없이 빈 문자열 `""` 을 돌려줍니다. 그 결과 `Atoi("")` 가 실패해 모든 요청이 400 이 되는 식의 어색한 증상이 나옵니다. 패턴의 `{id}` 와 `PathValue("id")` 를 정확히 맞추세요. 테스트로 정상 경로를 한 번 호출해 두면 바로 잡힙니다.

### 6. 테스트에서 서버를 띄우거나 Recorder 에 요청을 넣는다

```go
// 틀린 코드
rec := httptest.NewRecorder()
mux.ServeHTTP(httptest.NewRequest("GET", "/items/1", nil), rec)
```

인자 순서가 `(응답, 요청)` 인데 거꾸로 넣으면 컴파일 오류입니다. 메시지는 `cannot use ... as http.ResponseWriter value` 로 시작합니다. 외우기 어려우면 "쓰는 쪽(w) 이 먼저"라고 기억하세요. 핸들러만 시험하는 데에는 `httptest.NewServer` 도 필요 없습니다.

```go
rec := httptest.NewRecorder()
mux.ServeHTTP(rec, httptest.NewRequest("GET", "/items/1", nil))
```

## 주의할 점

- **go.mod 의 go 버전.** `go.mod` 의 `go` 줄이 1.22 미만이면 새 패턴 문법이 켜지지 않고 옛 동작으로 돌아갑니다. `GET /items/{id}` 를 그냥 글자 그대로의 경로로 해석해 모든 요청이 404 가 됩니다. 새 프로젝트는 `go mod init` 으로 만들면 현재 툴체인 버전이 들어가지만, 오래된 저장소를 가져올 때는 직접 확인하세요.
- **구체성 규칙은 순서가 아니라 범위로 정해진다.** 등록 순서를 바꿔도 결과는 같습니다. Express 처럼 먼저 등록한 것이 이긴다고 생각하면 안 됩니다. 어느 쪽도 더 구체적이지 않으면 충돌 panic 입니다.
- **`httptest.NewRecorder` 는 실제 서버와 완전히 같지 않다.** 실제 서버는 `Content-Type` 자동 감지, 청크 전송, HTTP/2 등을 처리합니다. Recorder 는 핸들러가 쓴 것만 기록합니다. 그래서 `Content-Type` 은 핸들러에서 명시하는 습관이 안전합니다.
- **핸들러는 동시에 호출된다.** 요청마다 고루틴이 도는 환경이므로 공유 map 은 뮤텍스가 필요합니다. 테스트가 순차 호출이어서 통과해도 실서버에서는 data race 가 날 수 있습니다. `go test -race` 를 습관으로 하세요.
- **요청 본문은 한 번만 읽힌다.** `r.Body` 는 스트림이라 두 번 `Decode` 하면 두 번째는 EOF 입니다. 또 실서비스에서는 `http.MaxBytesReader` 로 크기를 제한하세요.
- **기본 서버에는 타임아웃이 없다.** 실제 배포에서는 `http.ListenAndServe` 대신 `http.Server{ReadHeaderTimeout: ...}` 를 설정하는 편이 안전합니다. 이 자료는 포트를 열지 않으므로 코드에는 넣지 않았습니다.

## 코드로 확인하기

`go run .` 은 네 부분으로 나뉘어 출력됩니다.

- **기본 사용**: 같은 `mux` 에 요청 여섯 개를 넣고 `상태코드 "본문"` 을 찍습니다. 정상은 200, 없는 id 는 404, 숫자가 아닌 id 는 400, POST 는 201 입니다. `/items/latest` 가 `{id}` 에 잡히지 않고 방금 만든 항목을 돌려주는 것에서 구체적인 패턴이 이기는 규칙을 볼 수 있습니다.
- **실수 1**: 두 버전 모두 상태는 400 이지만, 실수 버전은 본문에 쓸데없는 문장이 더 붙습니다. 상태 코드만 보는 테스트는 이 버그를 놓칩니다. 그래서 본문까지 확인해야 합니다.
- **실수 2**: 메서드 없는 옛 패턴은 POST 를 200 으로 받지만, 고친 버전은 405 와 `Allow` 헤더를 돌려줍니다.
- **실수 3**: `Write` 가 먼저면 상태 코드가 200 으로 굳고, `WriteHeader` 가 먼저면 404 가 유지됩니다.

`main_test.go` 는 「고친 버전」만 검증합니다. `TestGetItem` 은 표 주도로 네 가지 상태 코드를, `TestGetItemBody` 는 JSON 본문과 `PathValue` 를, `TestCreateAndLatest` 는 POST 후 `/items/latest` 조회를, `TestBadRequestAndMethod` 는 400 과 405 를 확인합니다. 모두 포트를 열지 않고 `ServeHTTP` 로 요청을 직접 넣습니다.

## 연습 문제

1. `DELETE /items/{id}` 핸들러를 추가하고, 성공하면 204, 없으면 404 를 돌려주게 하세요. (힌트: 204 응답은 본문 없이 `w.WriteHeader(http.StatusNoContent)` 만 부릅니다. Store 에 `delete` 메서드가 필요합니다.)
2. 요청 한 건마다 `메서드 경로 상태코드` 를 출력하는 로깅 미들웨어를 만들어 `NewMux` 를 감싸세요. (힌트: `http.ResponseWriter` 를 감싸는 구조체를 만들어 `WriteHeader` 를 가로채 상태 코드를 기록합니다.)
3. `GET /items` 가 전체 목록을 id 순서대로 JSON 배열로 돌려주게 하고, `?name=사` 쿼리로 이름이 포함된 것만 거르게 하세요. 테스트에서 순서도 검증하세요. (힌트: map 순회 순서는 무작위이므로 `slices.SortFunc` 나 `sort.Slice` 가 필요하고, 쿼리는 `r.URL.Query().Get("name")` 으로 읽습니다.)

## 더 읽기

- Go 블로그, 라우팅 개선: https://go.dev/blog/routing-enhancements
- `net/http` ServeMux 패턴 문법: https://pkg.go.dev/net/http#ServeMux
- `net/http/httptest` 패키지: https://pkg.go.dev/net/http/httptest
- Go 1.22 릴리스 노트: https://go.dev/doc/go1.22