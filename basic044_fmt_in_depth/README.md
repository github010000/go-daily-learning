# fmt 심화

## 한 줄 요약

`fmt` 는 "서식 문자열 + 인자" 로 출력하고 읽는 패키지인데, 서식이 틀려도 컴파일은 되고 런타임에 조용히 `%!d(string=hi)` 같은 문자열이 찍힐 뿐이라서 `go vet` 과 동사 규칙을 같이 알아야 안전합니다.

## 왜 필요한가

Python 의 f-string, JavaScript 의 템플릿 리터럴은 문자열 안에 표현식을 직접 넣습니다. Java 의 `String.format` 은 Go 와 가장 비슷하지만, 서식과 인자가 어긋나면 예외를 던집니다. Go 는 다릅니다. `Sprintf("%d", "hi")` 는 panic 도 컴파일 오류도 없이 오류 표시가 섞인 문자열을 돌려줍니다. 로그를 찍다가 프로그램이 죽는 것보다 낫다는 판단이지만, 대신 실수가 조용히 운영 로그에 섞여 들어갑니다. 그래서 Go 에서는 `go vet` 이 사실상 컴파일러의 일부처럼 쓰입니다.

또 하나 다른 점은 `Fprintf(w io.Writer, ...)` 입니다. 출력 대상이 터미널·파일·HTTP 응답·테스트용 버퍼 중 무엇이든 같은 함수가 `io.Writer` 인터페이스 하나로 처리합니다. 보고서를 만드는 함수가 `os.Stdout` 에 직접 쓰면 테스트하기 어렵지만, `io.Writer` 를 받게 하면 `strings.Builder` 로 결과를 잡아 검증할 수 있습니다. 이 자료의 `writeReport` 가 그 예입니다.

에러 쪽에서는 `Errorf` 의 `%w` 가 Go 만의 장치입니다. 다른 언어의 예외는 원인(cause) 체인이 언어에 내장되어 있지만, Go 의 에러는 평범한 값이라서 "감싸되 원인을 되찾을 수 있게" 하려면 `%w` 를 명시해야 합니다.

## 기본 사용

폭과 정밀도의 기본형은 `%[플래그][폭][.정밀도]동사` 입니다.

```go
package main

import "fmt"

func main() {
	fmt.Printf("[%-8s]\n", "apple")  // 왼쪽 정렬, 폭 8
	fmt.Printf("[%8.2f]\n", 3.14159) // 폭 8, 소수점 2자리
	fmt.Printf("[%08.3f]\n", 3.14159) // 0 으로 채움
	fmt.Printf("[%.3s]\n", "golang")  // 문자열은 정밀도가 "최대 글자 수"
	fmt.Printf("[%*d]\n", 5, 42)      // 폭을 인자로 받음
	fmt.Printf("%v | %+v | %#v\n", struct{ A int }{1}, struct{ A int }{1}, struct{ A int }{1})
}
```

`Sprintf` 는 문자열을 돌려주고, `Fprintf` 는 `io.Writer` 에 쓰고, `Printf` 는 `os.Stdout` 에 씁니다. 세 함수의 서식 규칙은 같습니다.

에러를 감쌀 때는 이렇게 합니다.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	err := fmt.Errorf("find %d: %w", 7, ErrNotFound)
	fmt.Println(err, errors.Is(err, ErrNotFound))
}
```

문자열에서 값을 읽는 `Sscan` 계열은 이렇게 씁니다. 개행을 공백으로 보느냐가 `Sscan` 과 `Sscanln` 의 차이입니다.

```go
package main

import "fmt"

func main() {
	var a, b int
	n, err := fmt.Sscan("1\n2", &a, &b)
	fmt.Println(a, b, n, err)
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없어야 정상입니다. 서식 문자열 안의 동사와 인자 개수·타입이 어긋나면 여기서 잡힙니다.
- `go run .`: "폭과 정밀도" 절에서 `|` 가 세로로 정렬되는지, "한글 패딩" 줄에서 영문과 한글의 칸이 어떻게 보이는지 확인하세요. 실수 버전의 `Is:` 값과 고친 버전의 `Is:` 값이 다르게 나옵니다.
- `go test -v ./...`: `TestFormatRow` 와 `TestParseStrict` 아래에 `t.Run` 으로 만든 하위 테스트가 줄지어 PASS 로 나오는지 보세요.

## 실전에서는 이렇게 쓴다

**1. `io.Writer` 를 받는 출력 함수.** CLI 도구는 `func run(w io.Writer, args []string) error` 처럼 출력 대상을 인자로 받고, `main` 에서만 `os.Stdout` 을 넘깁니다. 테스트에서는 `bytes.Buffer` 를 넘겨 출력 전체를 문자열로 비교합니다. 표준 라이브러리의 `text/tabwriter`, `flag` 의 사용법 출력도 같은 방식으로 `io.Writer` 에 `Fprintf` 합니다.

**2. 에러에 문맥을 붙이며 위로 올리기.** 서버 코드에서는 `return fmt.Errorf("load user %d: %w", id, err)` 가 거의 모든 계층에 나옵니다. 호출하는 쪽은 `errors.Is(err, sql.ErrNoRows)` 나 `errors.As` 로 원인을 되찾습니다. 문맥은 사람이 읽는 로그용, `%w` 는 코드가 분기하는 용도입니다.

**3. `String()` 메서드와 `%v`.** `fmt.Stringer` 를 구현하면 `%v` 와 `%s` 가 그 메서드를 부릅니다. `time.Duration` 이 `1.5s` 로 찍히는 것도 이 덕분입니다.

**4. 사용자 입력은 `bufio.Scanner` + `strconv`.** 실제 CLI 에서는 `fmt.Scan` 보다 `bufio.NewScanner(os.Stdin)` 으로 한 줄씩 읽고 `strconv.Atoi` 로 변환합니다. 에러 처리가 명확하기 때문입니다.

## 흔한 실수

### Println 의 첫 인수에 서식 동사를 넣는다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	fmt.Println("개수: %d", 5)
}
```

`go vet` 이 `fmt.Println call has possible Printf formatting directive %d` 라고 경고합니다. 실행하면 `개수: %d 5` 가 그대로 찍힙니다. `Println` 은 서식 문자열을 해석하지 않고 인자를 공백으로 이어 붙이기만 하기 때문입니다. Python 의 `print("개수: %d", 5)` 와 같은 착각입니다.

```go
package main

import "fmt"

func main() {
	fmt.Printf("개수: %d\n", 5)
}
```

### 동사와 인자 타입이 맞지 않는다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	s := fmt.Sprintf("%d", "hi")
	fmt.Println(s)
}
```

컴파일은 되지만 `go vet` 이 잡습니다. vet 없이 돌리면 panic 이 아니라 `%!d(string=hi)` 라는 문자열이 나옵니다. 인자가 모자라면 `%!d(MISSING)`, 남으면 `%!(EXTRA ...)` 가 붙습니다. 이 문자열이 로그나 응답 본문에 조용히 들어가는 것이 위험합니다. 타입을 모르겠으면 `%v` 를 쓰고, 타입을 맞춘 뒤 `go vet` 을 CI 에 넣으세요.

```go
package main

import "fmt"

func main() {
	fmt.Println(fmt.Sprintf("%v", "hi"))
	fmt.Println(fmt.Sprintf("%s", "hi"))
}
```

### Errorf 에서 %v 로 에러를 감싼다

```go
// 틀린 코드
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	err := fmt.Errorf("find 7: %v", ErrNotFound)
	fmt.Println(errors.Is(err, ErrNotFound))
}
```

메시지는 `find 7: not found` 로 똑같이 보이지만 `errors.Is` 는 `false` 입니다. `%v` 는 에러를 문자열로 바꿔 넣을 뿐 원인 정보를 남기지 않기 때문입니다. 호출자는 문자열 비교 말고는 원인을 알 방법이 없게 됩니다. 원인을 노출하고 싶다면 `%w` 를 쓰세요. 일부러 원인을 숨기고 싶을 때(내부 구현 상세 노출 방지)만 `%v` 가 맞습니다.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	err := fmt.Errorf("find 7: %w", ErrNotFound)
	fmt.Println(errors.Is(err, ErrNotFound))
}
```

### Sscanf 가 성공했다고 입력 전체가 맞다고 믿는다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	var n int
	_, err := fmt.Sscanf("12abc", "%d", &n)
	fmt.Println(n, err == nil)
}
```

main.go 를 돌려 보면 `12abc` 에서 숫자 12 를 읽고 에러가 없다고 나옵니다. 서식을 다 채우면 뒤에 남은 글자는 확인하지 않기 때문입니다. 사용자 입력 검증이라면 치명적입니다. 전체가 정수여야 한다면 `strconv.Atoi` 를 쓰세요. 이쪽은 `abc` 가 섞이면 에러를 냅니다.

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	n, err := strconv.Atoi(strings.TrimSpace("12abc"))
	fmt.Println(n, err != nil)
}
```

### Scan 과 Scanln 의 개행 처리를 섞어 쓴다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	var a, b int
	n, err := fmt.Sscanln("1\n2", &a, &b)
	fmt.Println(n, err)
}
```

`Sscanln` 은 개행에서 멈추므로 `a` 만 채워지고 `unexpected newline` 에러가 납니다. 반대로 `Scan` 은 개행을 공백처럼 넘깁니다. 한 줄에 값 두 개를 받으려는 의도라면 `Scanln`, 줄바꿈과 무관하게 값 개수만 맞추려면 `Scan` 을 쓰되 어느 쪽이든 반환값 `n` 과 `err` 를 반드시 확인하세요. 에러를 무시하면 0 값이 그대로 쓰입니다.

### Printf 에서 줄바꿈을 잊는다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	fmt.Printf("첫째 줄")
	fmt.Printf("둘째 줄")
}
```

`첫째 줄둘째 줄` 이 한 줄로 붙어 나옵니다. `Println` 과 달리 `Printf` 는 `\n` 을 자동으로 붙이지 않습니다. 서식 끝에 `\n` 을 직접 넣으세요.

```go
package main

import "fmt"

func main() {
	fmt.Printf("첫째 줄\n")
	fmt.Printf("둘째 줄\n")
}
```

## 주의할 점

- **폭은 바이트가 아니라 rune 개수 기준입니다.** `%-6s` 에 `"한글"` 을 넣으면 글자 수 기준으로 빈칸이 채워집니다. 그런데 터미널에서 한글은 영문 두 칸 너비로 그려지는 경우가 많아서 표가 어긋나 보일 수 있습니다. 이 문제는 `fmt` 가 해결해 주지 않으므로, 한글이 섞인 표는 별도 라이브러리나 직접 계산이 필요합니다.
- **`%v` 와 `String()` 의 재귀.** 타입의 `String()` 메서드 안에서 자기 자신을 `%v` 나 `%s` 로 찍으면 `String()` 이 다시 불려 무한 재귀로 스택이 터집니다. 필요하면 `type plain T` 같은 별칭 타입으로 변환한 뒤 찍으세요.
- **`%w` 는 `Errorf` 에서만 의미가 있습니다.** `Sprintf` 에 쓰면 오류 표시가 문자열에 섞입니다. 또 Go 1.20 부터는 `Errorf` 에 `%w` 를 여러 번 쓸 수 있고, 그 경우 에러가 여러 개를 감싸는 형태가 됩니다. 이전 버전 습관으로 "하나만 가능" 이라고 외우면 안 됩니다.
- **`fmt.Scan` 은 느립니다.** 큰 입력(알고리즘 문제 등)에서 `fmt.Scan` 을 반복 호출하면 `bufio.Reader` 와 `Fscan` 조합보다 눈에 띄게 느릴 수 있습니다. 어느 정도인지는 직접 측정해 보세요.
- **`%v` 는 포인터를 주소로 찍는다고 단정하지 마세요.** 구조체 포인터는 `&{...}` 형태로 필드가 찍히지만 중첩된 포인터 필드는 주소로 나옵니다. 로그에 쓰기 전에 실제 출력을 확인하세요.
- **`Print` 계열의 공백 규칙이 다릅니다.** `Println` 은 항상 인자 사이에 공백을 넣지만, `Print` 는 둘 다 문자열이 아닐 때만 공백을 넣습니다. 같은 인자도 결과가 달라질 수 있습니다.

## 코드로 확인하기

`go run .` 의 출력은 네 구역입니다.

1. **폭과 정밀도**: `apple` 과 `melon` 행의 `|` 위치가 같다면 `%-8s`, `%8.2f`, `%4d` 가 의도대로 동작한 것입니다. 이어서 `flagsDemo` 의 결과가 대괄호 안에 찍혀서 공백과 0 채움을 눈으로 볼 수 있습니다. 구조체는 `%v`, `%+v`, `%#v` 순서로 정보가 늘어납니다.
2. **동사와 타입 불일치**: 실수 버전은 `%!d(string=hi)` 형태의 오류 표시가 문자열로 돌아오고, 고친 버전은 `hi` 가 나옵니다. 설명 문자열을 `Println` 의 첫 인수에서 분리한 것도 vet 을 통과시키는 방법입니다.
3. **Errorf**: 두 메시지는 같아 보이지만 `Is:` 값이 다릅니다. 눈에 같아 보여도 원인 체인은 다르다는 것이 핵심입니다.
4. **Scan 계열**: `Sscanf` 는 `12abc` 에서 12 를 읽고 에러가 없고, `Atoi` 는 에러를 냅니다. `Sscan` 은 `1\n2` 에서 두 개를 읽고, `Sscanln` 은 하나만 읽고 에러 메시지를 돌려줍니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestFormatRow` 는 열 정렬 문자열을 테이블로, `TestFlagsDemo` 는 각 서식의 결과를, `TestWriteReport` 는 `strings.Builder` 로 `Fprintf` 출력을, `TestFindWrapped` 는 `errors.Is` 를, `TestParseStrict` 는 `Atoi` 기반 엄격한 파싱을, `TestScanNewline` 은 `Sscan` 과 `Sscanln` 의 개행 차이를 확인합니다.

## 연습 문제

1. `%5d`, `%-5d`, `%05d` 로 같은 숫자 42 를 찍고 차이를 설명해 보세요. (힌트: 폭 5, 플래그만 바뀝니다.)
2. 이름과 가격 목록을 받아 가장 긴 이름의 길이에 맞춰 열 너비를 정하는 함수를 만드세요. (힌트: `%-*s` 에 폭을 인자로 넘깁니다.)
3. `String()` 메서드를 가진 타입을 만들고 그 안에서 `%v` 로 자기 자신을 찍어 스택 오버플로를 일으킨 뒤, 별칭 타입으로 고쳐 보세요. (힌트: `type plain T` 로 변환한 값을 `Sprintf` 에 넘기되, panic 은 `recover` 로 감싸서 확인하세요.)

## 더 읽기

- [fmt 패키지 문서](https://pkg.go.dev/fmt)
- [errors 패키지 문서](https://pkg.go.dev/errors)
- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)