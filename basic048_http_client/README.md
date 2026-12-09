# 주제 48: HTTP 클라이언트

## 한 줄 요약

`http.Get` 은 타임아웃이 없고, 404 나 500 도 에러로 알려 주지 않으며, `resp.Body` 는 직접 닫아야 한다. 이 세 가지를 모르면 서버가 어느 날 조용히 멈춘다.

## 왜 필요한가

외부 API 호출은 거의 모든 서비스 코드에 들어간다. Python 의 `requests.get(url)` 은 기본적으로 타임아웃이 없지만 `timeout=` 인자를 쓰라고 문서에서 강하게 권한다. JavaScript 의 `fetch` 도 응답이 404 여도 promise 가 reject 되지 않아서 `resp.ok` 를 확인해야 한다. Java 의 `HttpClient` 는 빌더에서 `connectTimeout` 을 지정하게 한다. 즉 "느린 서버, 실패 응답, 자원 정리"는 어느 언어에서나 같은 문제다.

Go 는 이것을 눈에 보이게 만든 쪽에 가깝다. `http.Get` 은 `http.DefaultClient` 를 쓰는데 이 클라이언트의 `Timeout` 은 0, 즉 무제한이다. 편의 함수가 안전한 기본값을 숨겨 주지 않는다. 상태 코드도 마찬가지다. 서버가 응답을 보내왔다면 전송은 성공한 것이므로 `err` 는 nil 이다. 4xx, 5xx 를 에러로 볼지는 호출하는 쪽이 정하라는 설계다. 그리고 `resp.Body` 는 `io.ReadCloser` 다. 가비지 컬렉터가 닫아 주지 않고, 닫지 않으면 연결이 풀로 돌아가지 못한다.

또 하나, `http.Client` 는 실제 전송을 `http.RoundTripper` 인터페이스에 맡긴다. 이 자료의 main.go 와 테스트는 그 점을 이용한다. 가짜 RoundTripper 를 끼운 Client 로 포트도 네트워크도 쓰지 않고 실제 Client 의 타임아웃과 상태 코드 처리를 시험한다.

## 기본 사용

가장 작은 올바른 형태는 이렇다. 가짜 RoundTripper 가 들어 있어서 그대로 실행된다.

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type fake struct{}

func (fake) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("hi")),
		Request:    r,
	}, nil
}

func main() {
	client := &http.Client{Transport: fake{}, Timeout: 5 * time.Second}
	resp, err := client.Get("http://example.invalid/")
	if err != nil {
		fmt.Println("전송 실패:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Println("상태 이상:", resp.Status)
		return
	}
	data, _ := io.ReadAll(resp.Body)
	fmt.Println(string(data))
}
```

순서가 중요하다. (1) 요청 (2) `err` 확인 (3) 곧바로 `defer resp.Body.Close()` (4) 상태 코드 확인 (5) 본문 읽기. `Client.Timeout` 은 연결, 리다이렉트, 본문 읽기까지 포함한 요청 전체 시간 상한이다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상이다.
- `go run .`: 네 구역이 차례로 나온다. 1번에서 `Timeout` 이 `0s` 인지, 2번에서 실수 버전이 404 인데 `err=<nil>` 인지, 3번에서 닫히지 않은 Body 수가 실수 버전과 고친 버전에서 어떻게 다른지, 4번에서 타임아웃 에러가 났고 2초를 기다리지 않았는지 보라.
- `go test -v ./...`: `TestFetchGoodStatus` 아래에 `t.Run` 하위 테스트 세 개가 PASS 로 나오는지 보라.

## 실전에서는 이렇게 쓴다

**1. 패키지 수준에서 공유하는 Client.** 서비스 코드는 `http.Get` 대신 타임아웃을 지정한 Client 를 한 번 만들어 재사용한다. Client 는 동시에 여러 고루틴에서 써도 안전하고, 내부 Transport 가 연결을 재사용하므로 요청마다 새로 만드는 것은 낭비다.

```go
package main

import (
	"fmt"
	"net/http"
	"time"
)

var apiClient = &http.Client{Timeout: 10 * time.Second}

func main() {
	fmt.Println(apiClient.Timeout)
}
```

**2. 요청별 컨텍스트로 취소.** 요청마다 마감이 다르면 `http.NewRequestWithContext` 와 `context.WithTimeout` 을 쓴다. 서버 핸들러 안에서 하위 API 를 부를 때는 들어온 요청의 `r.Context()` 를 넘겨서, 클라이언트가 떠나면 하위 호출도 함께 취소되게 하는 것이 표준 관용구다.

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func newReq(parent context.Context, u string) (*http.Request, context.CancelFunc, error) {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	return req, cancel, err
}

func main() {
	req, cancel, err := newReq(context.Background(), "http://example.invalid/")
	defer cancel()
	fmt.Println(req.Method, err)
}
```

**3. 테스트에서 RoundTripper 교체.** 표준 라이브러리의 `httptest` 로 서버를 띄우는 방법도 있지만, 포트를 열 수 없는 환경이나 속도가 중요한 단위 테스트에서는 이 자료처럼 `Transport` 만 바꾼다. 내 코드가 `*http.Client` 를 인자로 받게 만들어 두면 시험하기 쉽다.

## 흔한 실수

### 1. `http.Get` 을 그대로 쓰고 타임아웃을 두지 않음

```go
// 틀린 코드
package main

import (
	"fmt"
	"net/http"
)

func main() {
	resp, err := http.Get("http://example.invalid/slow")
	fmt.Println(resp, err)
}
```

상대 서버가 연결은 받아 주고 응답을 안 보내면 이 호출은 오래 돌아오지 않는다. 에러도 로그도 없이 고루틴 하나가 멈춰 있고, 요청이 쌓이면 서비스 전체가 느려진다. `http.DefaultClient.Timeout` 이 0 이기 때문이다. main.go 의 1번 출력에서 확인할 수 있다. 고치려면 Client 를 만든다.

```go
package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	fmt.Println(client.Timeout)
}
```

### 2. 상태 코드를 확인하지 않음

```go
// 틀린 코드
package main

import (
	"fmt"
	"io"
	"net/http"
)

func fetch(c *http.Client, u string) (string, error) {
	resp, err := c.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

func main() {
	fmt.Println(fetch(http.DefaultClient, "http://example.invalid/"))
}
```

서버가 404 나 500 을 줘도 `err` 는 nil 이다. 위 함수는 오류 페이지의 HTML 이나 에러 JSON 을 정상 데이터처럼 돌려준다. 그 뒤 JSON 파싱에서 엉뚱한 에러가 나서 원인을 찾기 어려워진다. main.go 2번 출력의 실수 버전 줄에서 404 인데 `err=<nil>` 인 것을 볼 수 있다. 고친 코드는 읽기 전에 검사한다.

```go
package main

import (
	"fmt"
	"io"
	"net/http"
)

func fetch(c *http.Client, u string) (string, error) {
	resp, err := c.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("예상치 못한 상태: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

func main() {
	fmt.Println(fetch(http.DefaultClient, "http://example.invalid/"))
}
```

### 3. `resp.Body` 를 닫지 않음

```go
// 틀린 코드
package main

import (
	"fmt"
	"io"
	"net/http"
)

func fetch(c *http.Client, u string) string {
	resp, err := c.Get(u)
	if err != nil {
		return ""
	}
	data, _ := io.ReadAll(resp.Body)
	return string(data)
}

func main() {
	fmt.Println(fetch(http.DefaultClient, "http://example.invalid/"))
}
```

컴파일도 되고 짧게 돌리면 잘 돌아간다. 하지만 Body 를 닫지 않으면 그 연결은 풀로 돌아가지 못한다. 반복하면 연결과 파일 디스크립터가 쌓이다가 어느 순간 `too many open files` 같은 에러나 응답 지연이 생긴다. main.go 3번의 실수 버전은 호출 횟수만큼 닫히지 않은 Body 가 남는다. 고친 코드는 `err` 확인 직후 `defer resp.Body.Close()` 를 둔다. 에러 상태 코드로 반환하는 경로에서도 Body 는 닫혀야 하므로, 상태 검사보다 앞에 두는 것이 중요하다.

### 4. `err` 를 확인하기 전에 `defer resp.Body.Close()` 를 검

```go
// 틀린 코드
package main

import "net/http"

func fetch(u string) {
	resp, err := http.Get(u)
	defer resp.Body.Close()
	if err != nil {
		return
	}
}

func main() {
	fetch("http://example.invalid/")
}
```

요청이 실패하면 `resp` 는 nil 이다. 함수가 끝날 때 nil 의 `Body` 를 읽으려다가 `panic: runtime error: invalid memory address or nil pointer dereference` 가 난다. 에러가 났을 때 닫을 Body 는 없다. 반드시 `if err != nil { return }` 를 먼저 쓰고 그 아래에 defer 를 둔다.

### 5. 루프 안에서 `defer` 로 Body 를 닫음

```go
// 틀린 코드
package main

import "net/http"

func fetchAll(c *http.Client, urls []string) {
	for _, u := range urls {
		resp, err := c.Get(u)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
	}
}

func main() {
	fetchAll(http.DefaultClient, nil)
}
```

`defer` 는 루프 한 바퀴가 아니라 함수가 끝날 때 실행된다. URL 이 많으면 전부 읽을 때까지 Body 가 열려 있다. 요청 하나를 처리하는 함수를 따로 만들고 그 안에서 defer 하라. main.go 의 `fetchGood` 이 그 모양이다.

## 주의할 점

- **리다이렉트.** Client 는 기본으로 최대 10번까지 리다이렉트를 따라간다. 따라간 뒤의 최종 응답이 돌아오므로, 인증 헤더가 있는 요청이라면 의도하지 않은 곳으로 가는지 확인해야 한다. 막으려면 `CheckRedirect` 를 설정한다.
- **`Client.Timeout` 과 본문 읽기.** `Timeout` 에는 본문을 다 읽는 시간도 포함된다. 큰 파일을 내려받는 요청에 짧은 `Timeout` 을 주면 읽는 도중 끊긴다. 그런 경우에는 컨텍스트나 Transport 의 세부 타임아웃을 나누어 설정한다.
- **무제한 `io.ReadAll`.** 상대 서버가 거대한 본문을 보내면 메모리를 그대로 먹는다. `io.LimitReader` 나 `http.MaxBytesReader` 로 상한을 두는 습관을 들여라. main.go 의 `fetchGood` 이 그렇게 한다.
- **연결 재사용을 위한 본문 비우기.** 본문을 끝까지 읽지 않고 닫으면 그 연결은 재사용되지 못하고 버려질 수 있다. 에러 응답처럼 읽을 필요가 없는 본문도 조금 비워 주는 편이 유리하다. 단, 상한은 둔다.
- **Client 를 요청마다 새로 만들기.** 요청마다 새 Transport 를 만들면 연결 재사용이 안 된다. Client 와 Transport 는 만들어서 공유하라.
- **다른 언어 습관.** Python `requests` 의 `raise_for_status()` 같은 편의 함수가 표준 라이브러리에는 없다. 상태 검사 함수는 직접 작은 헬퍼로 만들어 쓰는 것이 일반적이다.

## 코드로 확인하기

`go run .` 의 출력은 네 구역이다.

1. **기본 타임아웃.** `http.DefaultClient.Timeout` 이 `0s` 로 찍힌다. 이것이 "제한 없음"이다.
2. **상태 코드.** 실수 버전은 존재하지 않는 경로에서 `err=<nil>` 과 오류 본문을 돌려준다. 고친 버전은 같은 요청에서 상태를 담은 에러를 돌려주고, 정상 경로에서는 본문을 돌려준다.
3. **Body 닫기.** 가짜 Transport 가 만든 Body 를 모두 기록해 두었다가 닫히지 않은 수를 센다. 실수 버전은 호출 횟수만큼 남고, 고친 버전은 성공 경로와 에러 경로 모두에서 0 이다. 정확한 수는 직접 실행해서 확인하라.
4. **타임아웃.** 응답이 없는 가짜 서버에 짧은 `Timeout` 을 주면 에러가 나고 `isTimeout` 이 true 가 된다. 2초 안전장치까지 기다리지 않고 끊겼는지도 출력된다.

main_test.go 는 고친 버전만 검증한다. `TestFetchGoodStatus` 는 200, 500, 404 를 테이블로 돌려 결과와 Body 닫힘을 확인하고, `TestFetchGoodTimeout` 은 타임아웃 에러로 분류되는지, `TestDefaultClientHasNoTimeout` 은 기본 Client 의 `Timeout` 이 0 인지 확인한다. 시간을 재서 단정하지 않는다.

## 연습 문제

1. (쉬움) `fetchGood` 의 상태 검사를 `resp.StatusCode != http.StatusOK` 로 바꾸면 어떤 상태 코드가 달라지는가? 테이블에 201 을 추가해 보라. 힌트: 가짜 routes 맵에 항목을 하나 더 넣으면 된다.
2. (보통) 요청 헤더 `Authorization` 이 실제로 전달되는지 가짜 RoundTripper 안에서 확인하는 테스트를 작성하라. 힌트: `req.Header.Get` 으로 읽고, 없으면 401 응답을 돌려주게 하라.
3. (어려움) 5xx 응답이면 최대 3번까지 재시도하는 `fetchWithRetry` 를 만들어라. 재시도 때마다 이전 Body 가 닫히는지 `unclosed()` 로 검증하라. 힌트: 재시도 한 번을 별도 함수로 빼면 defer 가 시도마다 실행된다.

## 더 읽기

- https://pkg.go.dev/net/http (`Client`, `RoundTripper`, `Response` 항목)
- https://pkg.go.dev/net/http/httptest (로컬 서버를 쓸 수 있는 환경에서의 대안)
- https://go.dev/blog/context (컨텍스트로 취소와 마감을 전달하는 방법)