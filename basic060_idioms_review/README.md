# 주제 60: Go 관용구 정리

## 한 줄 요약

Go 코드 리뷰에서 초심자가 가장 자주 받는 지적 10가지(에러 처리, early return, 이름, 제로값, nil map, defer 위치, append 공유, receiver, 인터페이스, 고루틴 수명)를 앞선 주제와 엮어 한 번에 복습한다.

## 왜 필요한가

Python 은 PEP 8 과 "한 가지 방법만 있어야 한다"는 문화로, Java 는 거대한 스타일 가이드와 IDE 로, JavaScript 는 ESLint 설정 취향으로 코드 스타일을 맞춥니다. 이 언어들은 대개 "동작은 하는데 보기 불편한 코드"와 "틀린 코드"가 분리되어 있습니다. 예외를 try/catch 로 잡든 말든 언어가 강제하지 않습니다.

Go 는 이 경계를 더 안쪽으로 끌어당겼습니다. `gofmt` 가 모양을 하나로 고정하고, 쓰지 않는 변수와 import 를 컴파일 오류로 막고, 에러를 예외가 아닌 값으로 돌려줍니다. 그래서 Go 의 "관용구"는 취향이 아니라 **언어 설계가 기대하는 사용법**에 가깝습니다. 에러를 `_` 로 버리면 컴파일은 되지만 설계 의도를 어긴 것이고, 리뷰어는 그 지점을 정확히 짚습니다.

Effective Go 와 Code Review Comments 는 이 기대를 글로 옮긴 문서입니다. 문서를 통째로 외우기보다, 이 디렉토리의 코드로 "지적받는 코드가 실제로 어떻게 틀리는지"를 눈으로 보는 편이 오래 갑니다. 아래 10가지 중 1~8번은 `main.go` 에서 실행해 볼 수 있고, 9~10번은 앞선 주제(고루틴·context)와 연결해 설명합니다.

## 기본 사용

초심자가 자주 받는 리뷰 지적 10가지입니다.

1. **에러를 버리지 말고 감싸라.** `n, _ := strconv.Atoi(s)` 대신 `if err != nil` 로 처리하고, 위로 올릴 때는 `fmt.Errorf("...: %w", err)` 를 씁니다.
2. **정상 흐름은 왼쪽에.** 예외 상황을 먼저 `return` 하고, `else` 는 가급적 쓰지 않습니다.
3. **이름.** 패키지 이름과 겹치는 반복(`user.UserService`)을 피하고, 약어는 `ID`, `URL`, `HTTP` 처럼 대문자로 씁니다. receiver 이름은 `c`, `s` 같은 짧은 한두 글자이며 `this`, `self` 는 쓰지 않습니다.
4. **제로값을 쓸모 있게.** `var buf bytes.Buffer`, `var mu sync.Mutex` 는 생성자 없이 바로 씁니다.
5. **map 은 `make` 로.** nil map 은 읽기는 되지만 쓰면 panic 입니다.
6. **defer 는 함수 단위.** 루프 안의 `defer` 는 바퀴마다가 아니라 함수가 끝날 때 실행됩니다.
7. **append 결과를 믿지 마라.** 용량이 남은 슬라이스에 append 하면 같은 배열을 공유할 수 있습니다.
8. **receiver 종류를 섞지 마라.** 값을 바꾸는 메서드는 포인터 receiver 여야 하고, 한 타입 안에서 섞지 않습니다.
9. **인터페이스는 받고 구체 타입은 돌려준다.** `io.Reader` 를 받는 함수는 파일, 문자열, HTTP 본문에 모두 쓸 수 있고 테스트도 쉽습니다. 인터페이스는 사용하는 쪽에서 작게 정의합니다.
10. **고루틴은 끝나는 방법을 알고 시작하라.** `context.Context` 는 함수의 첫 인자로 받고 구조체에 저장하지 않습니다.

핵심 패턴 하나만 코드로 보겠습니다. 에러를 감싸고, 호출자가 원인을 판별합니다.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	return n, nil
}

func main() {
	_, err := parse("abc")
	fmt.Println(errors.Is(err, strconv.ErrSyntax))
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 출력이 나오면 vet 이 의심스러운 코드를 찾은 것이니 메시지를 읽어 보세요.
- `go run .`: 「== 숫자. 제목 ==」 구분마다 「실수 버전」과 「고친 버전」 줄이 짝으로 나옵니다. 4번에서 동시에 열린 최대 개수가 두 버전에서 어떻게 다른지, 5번에서 `a[3]` 값이 두 버전에서 어떻게 다른지 보세요.
- `go test -v ./...`: `TestAgeChecked` 의 하위 테스트 세 개와 `TestFixedVersions` 의 하위 테스트 네 개가 각각 `PASS` 로 찍히는지 확인하세요.

## 실전에서는 이렇게 쓴다

**1. 표준 라이브러리의 에러 관용구.** `os.Open` 이 돌려주는 에러는 `errors.Is(err, fs.ErrNotExist)` 로 판별합니다. 문자열 비교(`strings.Contains(err.Error(), "no such file")`)는 지적 대상입니다. 이 패키지의 `ErrNotFound` 도 같은 구조입니다. 패키지 수준 sentinel 에러를 두고, 중간 계층은 `%w` 로 맥락만 덧붙입니다.

**2. io.Reader 를 받는 함수.** `json.NewDecoder(r io.Reader)`, `bufio.NewScanner(r)` 처럼 표준 라이브러리는 구체 타입이 아니라 작은 인터페이스를 받습니다. 이 디렉토리의 `countLines` 도 `strings.NewReader` 로 넣어 테스트합니다. 파일을 만들 필요가 없습니다.

**3. 테이블 주도 테스트.** 표준 라이브러리와 거의 모든 오픈소스가 `[]struct{name string; ...}` 에 `t.Run` 을 쓰는 형태로 테스트를 씁니다. `main_test.go` 의 `TestAgeChecked` 가 그 모양입니다. 케이스를 추가하는 비용이 한 줄이어서 리뷰어가 "엣지 케이스 하나 더"를 요청하기 쉽습니다.

**4. 제로값 활용.** `sync.WaitGroup`, `sync.Mutex`, `bytes.Buffer`, `strings.Builder` 는 모두 선언만 하면 바로 씁니다. 직접 타입을 만들 때도 "제로값이 유효하도록" 설계하면 `NewXxx` 생성자가 필요 없어집니다.

## 흔한 실수

### 1. 에러를 `_` 로 버린다

```go
// 틀린 코드
n, _ := strconv.Atoi("abc")
fmt.Println(n)
```

컴파일도 되고 실행도 됩니다. 결과는 `0` 이 조용히 출력됩니다. 입력이 잘못됐다는 사실이 사라져서, 몇 단계 뒤에 "나이가 0 인 사용자"라는 이상한 데이터로 나타납니다. `main.go` 의 `ageIgnored("abc")` 출력이 그 장면입니다. Go 는 에러를 예외처럼 위로 자동 전파하지 않으므로 받은 자리에서 처리하거나 올려야 합니다.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("abc")
	if err != nil {
		fmt.Println("해석 실패:", err)
		return
	}
	fmt.Println(n)
}
```

### 2. 쓰지 않는 변수와 import 를 남긴다

```go
// 틀린 코드
package main

import (
	"fmt"
	"os"
)

func main() {
	x := 10
	fmt.Println("hi")
}
```

컴파일 오류입니다. 메시지는 `declared and not used: x` 와 `"os" imported and not used` 형태입니다. Go 는 경고 단계가 없고, 디버깅하다 남긴 흔적이 코드베이스에 쌓이는 것을 언어 차원에서 막습니다. 값이 필요 없으면 `_` 로 받거나 아예 지우세요. 반복 번호가 필요 없는 루프는 `for range n` 입니다.

```go
package main

import "fmt"

func main() {
	for range 3 {
		fmt.Println("hi")
	}
}
```

### 3. nil map 에 쓴다

```go
// 틀린 코드
var counts map[string]int
counts["a"]++
```

실행하면 `panic: assignment to entry in nil map` 이 납니다. 선언만 한 map 의 제로값은 nil 이고, nil map 은 읽기(`counts["a"]` 는 0)는 되지만 쓰기는 안 됩니다. 슬라이스는 nil 이어도 `append` 가 되기 때문에 더 헷갈립니다. `main.go` 의 `countBad` 가 이 panic 을 잡아 메시지를 보여 줍니다.

```go
package main

import "fmt"

func main() {
	counts := make(map[string]int)
	counts["a"]++
	fmt.Println(counts)
}
```

### 4. 루프 안에서 defer 한다

```go
// 틀린 코드
for _, name := range names {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
}
```

에러도 panic 도 없습니다. 대신 `defer` 는 **함수가 끝날 때** 실행되므로 파일이 전부 열린 채로 쌓입니다. 파일 수가 많으면 어느 순간 `too many open files` 가 납니다. `main.go` 의 `useAllBad` 는 같은 구조를 `pool` 로 흉내 내어, 동시에 열린 최대 개수가 반복 횟수만큼 커지는 것을 보여 줍니다. 한 바퀴를 함수로 분리하면 바퀴마다 `Close` 됩니다.

```go
package main

import "fmt"

func process(name string) error {
	fmt.Println("처리:", name)
	defer fmt.Println("정리:", name)
	return nil
}

func main() {
	for _, name := range []string{"a", "b"} {
		if err := process(name); err != nil {
			fmt.Println(err)
			return
		}
	}
}
```

### 5. 값 receiver 로 상태를 바꾸려 한다

```go
// 틀린 코드
type Counter struct{ n int }

func (c Counter) Inc() { c.n++ }
```

컴파일은 됩니다. 하지만 `c.Inc()` 를 불러도 `c.n` 은 그대로입니다. 값 receiver 는 구조체의 **복사본**을 받기 때문입니다. Java 의 `this` 와 달리 Go 의 receiver 는 평범한 인자입니다. 값을 바꾸는 메서드는 `*Counter` 로 선언하세요. 같은 타입의 메서드 중 하나라도 포인터 receiver 이면 나머지도 포인터로 맞춥니다.

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	var c Counter
	c.Inc()
	fmt.Println(c.n)
}
```

### 6. 용량이 남은 슬라이스에 append 한 결과를 독립적이라 믿는다

```go
// 틀린 코드
base := make([]int, 3, 10)
a := append(base, 1)
b := append(base, 2)
fmt.Println(a[3], b[3])
```

`a` 와 `b` 는 같은 배열을 씁니다. 용량 10 에 길이 3 이므로 두 번째 `append` 가 첫 번째 결과를 덮어씁니다. 출력은 `main.go` 의 5번 구간에서 직접 확인하세요. `slices.Clip(base)` 로 용량을 길이에 맞추면 `append` 가 항상 새 배열에 복사합니다. 함수가 받은 슬라이스에 append 해서 돌려줄 때 특히 조심하세요.

```go
package main

import (
	"fmt"
	"slices"
)

func main() {
	base := make([]int, 3, 10)
	a := append(slices.Clip(base), 1)
	b := append(slices.Clip(base), 2)
	fmt.Println(a[3], b[3])
}
```

### 7. 에러 메시지를 대문자와 마침표로 쓰고, 문자열로 비교한다

```go
// 틀린 코드
err := fmt.Errorf("User not found.")
if strings.Contains(err.Error(), "not found") {
	// ...
}
```

에러 메시지는 보통 다른 메시지에 이어 붙여 출력됩니다(`open config: parse: user not found`). 대문자와 마침표가 있으면 중간에서 어색하게 끊깁니다. 문자열 비교는 문구가 바뀌는 순간 깨집니다. sentinel 에러와 `errors.Is` 를 쓰세요.

## 주의할 점

- **Go 1.22 루프 변수.** Go 1.22 부터 `for i := ...` 와 `for _, v := range` 의 변수는 반복마다 새로 만들어집니다. 그래서 고루틴이나 클로저에서 `v` 를 잡아도 예전 같은 "전부 마지막 값" 문제가 사라졌습니다. 다만 `go.mod` 의 `go` 지시어가 1.22 미만이면 옛 동작이 그대로이니, 오래된 프로젝트를 읽을 때 확인하세요. 이 디렉토리의 `for range n` 도 1.22 이상이 필요합니다.
- **nil 인터페이스 함정.** 함수가 `*MyErr` 타입의 nil 포인터를 `error` 로 돌려주면, 인터페이스 값은 nil 이 아니어서 `err != nil` 이 참입니다. 에러를 돌려줄 때는 구체 타입 변수를 거치지 말고 `return nil` 을 직접 쓰세요.
- **문자열 `+=` 반복.** 문자열은 불변이라 루프에서 `s += x` 를 하면 매번 새로 복사합니다. 많이 이어 붙일 때는 `strings.Builder` 를 쓰세요. 작은 코드에서는 차이가 안 보여서 리뷰에서야 지적받습니다.
- **구조체를 range 로 돌 때의 복사.** `for _, item := range items` 의 `item` 은 복사본입니다. `item.count++` 는 원본을 바꾸지 않습니다. 인덱스로 `items[i].count++` 하세요.
- **고루틴 누수.** 끝나는 조건이 없는 고루틴은 프로그램이 끝날 때까지 남습니다. `context` 취소나 채널 닫기 같은 종료 경로를 시작할 때 같이 설계하세요. `-race` 와 `go vet` 만으로는 이 문제가 드러나지 않습니다.
- **패키지 이름 반복.** `http.HTTPServer` 처럼 패키지 이름이 타입 이름에 되풀이되면 호출부가 `http.HTTPServer` 로 읽혀 어색합니다. `http.Server` 가 관용입니다.

## 코드로 확인하기

`go run .` 의 출력은 번호별로 읽습니다.

- **1번**: 실수 버전은 `abc` 를 넣어도 에러 없이 숫자만 나옵니다. 고친 버전은 에러 문장이 나오고, `errors.Is` 두 줄이 모두 `true` 로 찍힙니다. `%w` 로 감쌌기 때문에 원인을 되짚을 수 있다는 뜻입니다.
- **2번**: 중첩 버전과 early return 버전의 결과가 같습니다. 달라지는 것은 동작이 아니라 읽는 비용입니다.
- **3번**: 실수 버전은 panic 메시지를 잡아서 보여 주고, 고친 버전은 단어 개수가 정상 집계됩니다.
- **4번**: `defer` 가 루프에서 쌓이면 최대 동시 개수가 반복 횟수만큼 커지고, 함수로 분리하면 1 에 머뭅니다.
- **5번**: 실수 버전에서는 두 결과가 같은 배열을 공유해 첫 번째 값이 두 번째 호출에 덮어쓰입니다. 고친 버전은 각자 값을 유지합니다.
- **6번**: `IncBad` 뒤에는 값이 그대로이고, `Inc` 뒤에는 증가합니다.

`main_test.go` 는 「고친 버전」과 기본 동작만 검증합니다. `TestAgeChecked` 는 테이블 주도 테스트로 정상, 문자, 음수 입력을 확인합니다. `TestErrorWrapping` 은 `errors.Is` 로 원인을 찾는지, `TestGradeEquivalent` 는 두 구현이 같은 결과를 내는지 봅니다. `TestFixedVersions` 는 `make` 로 만든 map, 분리한 defer, Clip 한 append, 포인터 receiver 를 하위 테스트로 확인하고, `TestReaderAndZeroValue` 는 `io.Reader` 와 제로값 Buffer 를 확인합니다. 실수 버전의 결과는 테스트로 단정하지 않았습니다.

## 연습 문제

1. `ageChecked` 에 상한(예: 150 초과면 에러)을 추가하고, 새 에러를 sentinel 로 만들어 `errors.Is` 로 판별해 보세요. 힌트: `errors.New` 로 변수를 하나 만들고 `%w` 로 감쌉니다.
2. `countLines` 를 확장해서 빈 줄은 세지 않게 하고, 테이블 주도 테스트에 케이스를 세 개 이상 추가하세요. 힌트: `strings.TrimSpace` 와 `strings.NewReader`.
3. 직접 만든 `Stack` 타입에서 제로값이 그대로 유효하도록 `Push`, `Pop` 을 설계하고, 값 receiver 와 포인터 receiver 중 무엇이 맞는지 이유를 적어 보세요. 힌트: 내부 슬라이스가 nil 이어도 `append` 는 동작합니다. `Pop` 은 빈 스택에서 `(값, bool)` 을 돌려주게 해 보세요.

## 더 읽기

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Go Blog: Go Slices: usage and internals](https://go.dev/blog/slices-intro)