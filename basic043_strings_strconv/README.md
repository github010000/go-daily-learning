## 한 줄 요약

문자열을 반복해서 이어 붙일 때는 `strings.Builder` 를, 쪼갤 때는 입력 모양에 맞는 `Split` 또는 `Fields` 를 쓰고, `strconv.Atoi` 가 돌려주는 `error` 는 절대 버리지 않는다.

## 왜 필요한가

Python 에서는 `"".join(parts)`, JavaScript 에서는 `parts.join("")` 이나 배열에 모아 두었다가 합치는 방식, Java 에서는 `StringBuilder` 를 씁니다. 모두 같은 문제를 푸는 방법입니다. 문자열이 불변(immutable)이라면 `s += x` 는 매번 새 문자열을 만들고 앞부분을 통째로 복사합니다. 1000번 이어 붙이면 복사량이 1000번에 걸쳐 계속 커집니다. Go 의 문자열도 불변이라 똑같은 함정이 있고, 해법이 `strings.Builder` 입니다. Java 와 다른 점은 Go 컴파일러가 `+=` 를 알아서 `Builder` 로 바꿔 주지 않는다는 것입니다. 작은 코드에서는 `+` 가 읽기 좋아 괜찮지만, 반복문 안에서는 직접 골라야 합니다.

숫자 변환에서 Go 는 다른 언어와 철학이 갈립니다. Python 의 `int("abc")` 는 `ValueError` 를 던지고, JavaScript 의 `parseInt("abc")` 는 `NaN` 을, Java 의 `Integer.parseInt` 는 `NumberFormatException` 을 던집니다. Go 의 `strconv.Atoi` 는 `(int, error)` 두 값을 돌려줍니다. 예외가 없으니 "처리를 깜빡해도 위로 전파되는" 안전망이 없고, 대신 에러를 값으로 다루게 해서 어디서 실패할 수 있는지가 코드에 그대로 보입니다. 에러를 `_` 로 버리면 그 안전도 같이 버리는 셈이라, 초심자는 이 지점에서 가장 많이 넘어집니다.

## 기본 사용

`strings.Builder` 는 선언만 하면 쓸 수 있는 zero value 가 유용한 타입입니다. 크기를 알면 `Grow` 로 미리 잡아 둡니다.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	var sb strings.Builder
	sb.Grow(16)
	for i := range 3 {
		fmt.Fprintf(&sb, "[%d]", i)
	}
	sb.WriteString("끝")
	fmt.Println(sb.String(), sb.Len())
}
```

쪼개기는 입력의 성격으로 고릅니다. 쉼표처럼 **의미 있는 구분자**는 `Split`, 사람이 친 **공백 정렬 텍스트**는 `Fields` 입니다.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.Split("a,b,,c", ","))
	fmt.Printf("%q\n", strings.Fields("  a   b\tc\n"))
	fmt.Printf("%q\n", strings.TrimSpace("  hi\n"))
}
```

`Atoi` 는 항상 에러를 확인합니다. 에러 값은 `*strconv.NumError` 이고, `errors.Is` 로 `strconv.ErrSyntax`(모양이 틀림), `strconv.ErrRange`(범위를 넘음)를 구분할 수 있습니다.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("12a")
	if err != nil {
		fmt.Println(err, errors.Is(err, strconv.ErrSyntax))
		return
	}
	fmt.Println(n)
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 에러를 버리거나 포맷 문자열이 틀리면 여기서 힌트를 받을 수 있습니다.
- `go run .`: 「이어 붙이기」 절에서 `+=` 쪽 할당 횟수가 더 많다는 `true` 가 나오는지, 「Split / Fields」 절에서 조각 개수가 서로 다른지, 「Atoi」 절에서 `abc` 가 실수 버전에서는 0 이 되고 고친 버전에서는 에러 메시지로 나오는지 보세요.
- `go test -v ./...`: `TestParseCSV` 아래 하위 테스트 이름(`정상`, `문자 섞임`, `범위 초과` 등)이 모두 `PASS` 인지 확인하세요.

## 실전에서는 이렇게 쓴다

**1. 설정·명령줄 값을 읽는 CLI.** 환경 변수나 플래그 값은 문자열로 들어옵니다. 숫자로 바꿀 때 실패하면 사용자에게 어느 입력이 틀렸는지 말해 주는 것이 전형적인 모양입니다.

```go
package main

import (
	"fmt"
	"strconv"
)

func portFrom(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("PORT 값이 숫자가 아닙니다: %w", err)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("PORT 범위 밖: %d", p)
	}
	return p, nil
}

func main() {
	fmt.Println(portFrom("8080"))
	fmt.Println(portFrom("http"))
}
```

**2. 줄 단위 텍스트 파서.** 로그나 `bufio.Scanner` 로 읽은 줄을 `strings.Fields` 로 나눈 뒤 각 칸을 변환합니다. `Fields` 는 연속 공백에 강해서 정렬된 출력 형식(`ps`, `df` 같은 도구)을 읽기에 알맞습니다.

**3. 응답 문자열 만들기.** `strings.Builder` 는 `io.Writer` 를 구현합니다. 그래서 `fmt.Fprintf(&sb, ...)` 처럼 쓰고, 표준 라이브러리 안에서도 문자열을 조립하는 곳에 같은 방식이 흔합니다. 템플릿 출력 함수에 `&sb` 를 넘겨 문자열로 받는 것도 같은 관용구입니다.

## 흔한 실수

### 실수 1. 반복문에서 `+=` 로 이어 붙이기

```go
// 틀린 코드
func join(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p
	}
	return s
}
```

컴파일도 되고 결과도 맞습니다. 문제는 데이터가 커질 때입니다. 반복할 때마다 새 문자열이 할당되고 지금까지 쌓인 내용이 복사됩니다. 전체 비용이 반복 횟수의 제곱에 가깝게 늘어나서, 작은 테스트에서는 멀쩡하다가 운영 데이터에서 느려집니다. `go run .` 에서 할당 횟수를 비교해 보세요. 고친 코드는 다음과 같습니다.

```go
package main

import (
	"fmt"
	"strings"
)

func join(parts []string) string {
	var sb strings.Builder
	for _, p := range parts {
		sb.WriteString(p)
	}
	return sb.String()
}

func main() {
	fmt.Println(join([]string{"a", "b", "c"}))
}
```

조각이 이미 `[]string` 이고 구분자만 필요하다면 `strings.Join(parts, sep)` 이 더 짧습니다.

### 실수 2. `Atoi` 의 에러를 `_` 로 버리기

```go
// 틀린 코드
n, _ := strconv.Atoi("abc")
fmt.Println(n)
```

컴파일은 되고 `0` 이 출력됩니다. 잘못된 입력이 "값이 0" 이라는 정상적인 데이터와 구별되지 않게 되어, 합계가 틀려도 아무도 모릅니다. `Atoi` 는 실패하면 숫자 자리에 0 을 돌려주기 때문입니다. 고친 코드는 다음과 같습니다.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("abc")
	if err != nil {
		fmt.Println("변환 실패:", err)
		return
	}
	fmt.Println(n)
}
```

실패 메시지는 `strconv.Atoi: parsing "abc": invalid syntax` 모양입니다.

### 실수 3. 반환값 두 개를 하나로 받기

```go
// 틀린 코드
n := strconv.Atoi("1")
```

컴파일 오류가 납니다. 메시지는 `assignment mismatch: 1 variable but strconv.Atoi returns 2 values` 입니다. Go 함수는 다중 반환이 가능하고, 받는 쪽도 개수를 맞춰야 합니다. 에러를 확인하지 않으려는 의도라도 `_` 를 써서 명시해야 하므로 눈에 띕니다. 고친 코드는 `n, err := strconv.Atoi("1")` 입니다.

### 실수 4. 에러만 받고 `err` 나 `n` 을 쓰지 않기

```go
// 틀린 코드
func f() {
	n, err := strconv.Atoi("1")
	fmt.Println(n)
}
```

`declared and not used: err` 컴파일 오류가 납니다. Go 는 쓰지 않는 지역 변수를 경고가 아니라 오류로 취급합니다. 에러를 받았으면 반드시 `if err != nil` 로 확인하세요. 값을 쓰지 않을 때만 `_` 로 받습니다.

### 실수 5. 공백이 붙은 문자열을 그대로 `Atoi` 에 넣기

```go
// 틀린 코드
n, err := strconv.Atoi(" 42")
```

`err` 가 `nil` 이 아니고 `n` 은 `0` 입니다. `Atoi` 는 앞뒤 공백, 줄바꿈, `3.14` 같은 소수, `1_000` 같은 밑줄을 받아 주지 않습니다. 파일에서 읽은 줄 끝의 `\n` 때문에 실패하는 경우가 아주 흔합니다. 고친 코드는 다음과 같습니다.

```go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	n, err := strconv.Atoi(strings.TrimSpace(" 42\n"))
	fmt.Println(n, err)
}
```

### 실수 6. `TrimLeft` 를 접두사 제거로 착각하기

```go
// 틀린 코드
s := strings.TrimLeft("gogopher", "go") // 접두사 "go" 하나를 지울 생각
```

결과는 `"gopher"` 가 아니라 `"pher"` 입니다. 두 번째 인자는 문자열이 아니라 **문자 집합**이라서 `g` 와 `o` 에 해당하는 문자를 왼쪽에서 계속 지웁니다. 접두사를 한 번만 지우려면 `strings.TrimPrefix` 를 씁니다. `TrimRight`·`TrimSuffix` 도 같은 관계입니다.

### 실수 7. `Split` 으로 공백 구분 텍스트를 쪼개기

```go
// 틀린 코드
words := strings.Split("a  b", " ") // 공백이 두 개
```

가운데에 빈 문자열이 낀 조각이 나옵니다. `Split` 은 구분자를 글자 그대로 자르기 때문입니다. 이 조각을 그대로 `Atoi` 에 넣으면 `invalid syntax` 가 납니다. 공백 정렬 텍스트는 `strings.Fields` 로 쪼개세요.

### 실수 8. 복사한 `Builder` 를 쓰기

```go
// 틀린 코드
var a strings.Builder
a.WriteString("x")
b := a
b.WriteString("y")
```

`Builder` 는 자기 자신의 주소를 기억해 두었다가 복사를 감지합니다. 값을 복사한 뒤 쓰면 `strings: illegal use of non-zero Builder copied by value` 라는 panic 이 납니다. 함수에 넘길 때는 `*strings.Builder` 로 넘기세요.

## 주의할 점

- **`Atoi` 는 `int` 크기에 묶입니다.** `int` 는 플랫폼에 따라 32비트일 수도, 64비트일 수도 있습니다. 크기를 못 박고 싶으면 `strconv.ParseInt(s, 10, 64)` 를 쓰세요. 범위를 넘으면 `ErrRange` 가 납니다.
- **`len(s)` 는 글자 수가 아니라 바이트 수입니다.** 한글은 한 글자가 여러 바이트를 차지합니다. `Builder` 의 `Len()` 도 바이트 수입니다. 글자 수가 필요하면 `utf8.RuneCountInString` 이나 `[]rune` 변환을 쓰세요.
- **작은 반복에서는 `+` 도 괜찮습니다.** 두세 개를 한 줄에서 잇는 `a + "-" + b` 는 컴파일러가 한 번에 처리합니다. 반복문 안에서 누적할 때만 `Builder` 로 바꾸면 됩니다.
- **`Builder.String()` 은 복사하지 않습니다.** 내부 버퍼를 그대로 문자열로 내줍니다. 그래서 한 번 호출한 뒤에도 계속 `Write` 를 할 수는 있지만, 보통은 다 쓴 뒤 한 번만 호출하는 패턴이 안전합니다.
- **Go 1.22 이후 `for range n` 이 됩니다.** 이 예제의 `for range n` 은 정수 range 문법이라 Go 1.22 이상이 필요합니다. 더 낮은 버전에서는 `for i := 0; i < n; i++` 로 바꿔야 합니다.
- **`Fields` 의 공백 기준은 유니코드 공백입니다.** 스페이스·탭·개행뿐 아니라 다른 공백 문자도 구분자로 봅니다. 쉼표로 나뉜 CSV 에는 맞지 않습니다. 따옴표가 있는 진짜 CSV 는 `encoding/csv` 를 쓰세요.

## 코드로 확인하기

`go run .` 의 첫 구역에서는 두 방식의 결과 문자열이 같다(`true`)는 점과, `+=` 쪽 할당 횟수가 더 많다는 점을 보여 줍니다. 실제 할당 횟수는 환경마다 달라질 수 있어서 숫자 대신 비교 결과만 찍습니다. 반복 횟수를 `n` 에서 늘려 보면 차이가 더 벌어지는지 직접 확인할 수 있습니다.

두 번째 구역에서는 같은 입력 `"  go   is\tfun  "` 을 `Split` 과 `Fields` 에 넣어 `%q` 로 찍습니다. `%q` 는 따옴표를 붙여 주므로 빈 문자열 조각이 눈에 보입니다. 세 번째 구역은 `TrimLeft` 와 `TrimPrefix` 의 차이입니다.

마지막 구역에서는 `"10, 20, abc, 40"` 을 실수 버전이 어떻게 삼키는지 보여 줍니다. 고친 버전은 `3번째 값 " abc"` 처럼 위치를 포함한 에러를 돌려주고, `%w` 로 감쌌기 때문에 `errors.Is` 가 `true` 를 냅니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestConcatSame` 은 두 방식의 결과 동일성, `TestFieldsWords` 는 연속 공백 처리, `TestParseCSV` 는 정상·공백·부호·빈 입력과 `ErrSyntax`·`ErrRange` 분기를 테이블로 확인합니다. `TestTrimLeftVsPrefix` 는 두 함수의 차이를 고정합니다.

## 연습 문제

1. `"3 5 7"` 같은 문자열을 받아 합을 돌려주는 `sum(line string) (int, error)` 를 `Fields` 와 `Atoi` 로 만드세요. 힌트: 에러를 만나면 바로 `return` 하세요.
2. `strings.Builder` 로 `1,2,3,...,n` 형태의 문자열을 만드는 함수를 쓰고, 마지막에 쉼표가 붙지 않게 하세요. 힌트: 첫 번째 반복인지 구분하거나 `strings.Join` 과 비교해 보세요.
3. `concatPlus` 와 `concatBuilder` 를 `testing.B` 벤치마크로 만들어 `go test -bench . -benchmem` 으로 `allocs/op` 를 비교하세요. 힌트: 함수 이름은 `BenchmarkXxx(b *testing.B)` 이고, 반복은 `for b.Loop()` 또는 `for i := 0; i < b.N; i++` 입니다.

## 더 읽기

- strings 패키지: https://pkg.go.dev/strings
- strconv 패키지: https://pkg.go.dev/strconv
- Go 블로그, Strings, bytes, runes and characters in Go: https://go.dev/blog/strings