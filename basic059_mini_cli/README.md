## 한 줄 요약

`flag` 로 인자를 파싱하고, `io.Reader`/`io.Writer` 로 입출력을 추상화하고, `run(args, stdin, stdout, stderr) int` 하나에 로직을 모은 뒤 `main` 에서는 `os.Exit(run(...))` 만 부르면 테스트 가능한 CLI 가 됩니다.

## 왜 필요한가

CLI 는 인자 파싱, 입력 읽기, 결과 출력, 종료 코드라는 네 가지 일을 합니다. Python 은 `argparse` 와 `sys.exit()`, Node.js 는 `process.argv` 와 `process.exit()`, Java 는 `main(String[] args)` 와 `System.exit()` 를 씁니다. 이 언어들에서는 전역 상태(`sys.stdin`, `process.stdout`)를 직접 건드리는 코드가 흔하고, 그래서 테스트하려면 모킹이나 서브프로세스 실행이 필요해지곤 합니다.

Go 는 표준 라이브러리 `flag` 가 단순합니다. 서브커맨드나 자동 완성 같은 기능은 없는 대신 의존성 없이 바로 씁니다. 더 중요한 것은 관용구입니다. Go 의 입출력은 `io.Reader` 와 `io.Writer` 라는 아주 작은 interface 로 통일되어 있습니다. 파일, 네트워크 연결, 표준 입력, 메모리 버퍼가 모두 같은 interface 를 만족하므로, 함수가 `*os.File` 대신 `io.Reader` 를 받으면 테스트에서 `strings.NewReader` 를 넘길 수 있습니다. 이 프로젝트의 `run` 함수가 바로 그렇게 설계되어 있습니다.

또 하나, Go 에는 예외가 없어서 에러는 값으로 위로 올라오고, `os.Exit` 은 `main` 의 맨 끝 한 곳에서만 부릅니다. `os.Exit` 은 `defer` 를 실행하지 않고 즉시 프로세스를 끝내므로 곳곳에서 부르면 정리 코드가 건너뛰어지고 테스트도 불가능해집니다.

## 기본 사용

플래그는 전역 `flag.Bool` 대신 `FlagSet` 을 새로 만들어 등록합니다. 에러를 돌려받도록 `ContinueOnError` 를 씁니다.

```go
package main

import (
	"flag"
	"fmt"
	"io"
)

func main() {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	n := fs.Bool("n", false, "줄 번호")
	if err := fs.Parse([]string{"-n", "pattern", "file.txt"}); err != nil {
		fmt.Println("파싱 실패:", err)
		return
	}
	fmt.Println(*n, fs.NArg(), fs.Args())
}
```

핵심은 세 가지입니다. 첫째, 플래그 뒤의 남은 인자는 `fs.Args()` 로 얻습니다. 둘째, 종료 코드는 `main` 에서만 정합니다. 셋째, 사람이 읽는 에러는 stderr, 파이프로 넘어갈 결과는 stdout 에 씁니다.

```go
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "인자가 필요합니다")
		return 2
	}
	fmt.Fprintln(stdout, strings.ToUpper(args[0]))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
```

이 main.go 의 도구 이름은 `mgrep` 이고 grep 의 축소판입니다. 인자 없이 실행하면 시연 모드, 인자가 있으면 진짜 도구로 동작합니다. 사용법은 `mgrep [-i] [-n] [-c] 패턴 [파일...]` 이고 파일이 없으면 stdin 을 읽습니다. 종료 코드는 일치 있음 0, 일치 없음 1, 사용법·입출력 오류 2 입니다.

## 돌려보기

먼저 디렉토리에 `go.mod` 가 없다면 `go mod init minigrep` 으로 만드세요.

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...` : 아무 출력 없이 끝나야 정상입니다. 출력이 있으면 vet 이 잡은 의심 코드입니다.
- `go run .` : 인자가 없으므로 시연 모드입니다. 「종료 코드」 절의 세 줄(0, 1, 2), 「플래그 위치」 절에서 실수 버전과 고친 버전의 `ignoreCase` 값이 다른지, 「아주 긴 줄」 절에서 실수 버전만 에러를 내는지 확인하세요.
- `go test -v ./...` : `TestRun` 아래에 `t.Run` 하위 테스트가 줄줄이 PASS 로 나옵니다. 마지막이 `ok` 면 통과입니다.

진짜 도구로도 돌려 보세요.

```bash
go run . -n -i go main.go        # 파일에서 검색, 줄 번호 포함
printf 'a\nGo\n' | go run . -i go   # stdin 에서 검색
go run . zzzzzz main.go; echo $?    # 일치 없음 -> 1 이 찍힘
go run . -i; echo $?                # 패턴 없음 -> 2 와 안내 메시지
```

`echo $?` 가 방금 실행한 명령의 종료 코드입니다. `go run` 은 자식의 종료 코드를 `exit status 1` 같은 메시지로 따로 알려 주기도 합니다.

## 실전에서는 이렇게 쓴다

**1. `run` 함수 패턴.** 표준 도구와 많은 오픈소스 CLI 가 `main` 을 한 줄짜리로 두고 `run(args, stdin, stdout, stderr) int` 또는 `run() error` 에 본문을 둡니다. 테스트에서는 `bytes.Buffer` 두 개와 `strings.NewReader` 를 넘기고 반환값만 검사합니다. 이 프로젝트의 `TestRun` 이 그 예입니다.

**2. 에러를 종료 코드로 바꾸는 한 곳.** 큰 도구는 `run() error` 를 두고 main 에서 이렇게 씁니다.

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

func run() error { return errors.New("실패") }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
```

**3. 파일과 stdin 을 같은 함수로.** `search(r io.Reader, ...)` 처럼 Reader 하나만 받으면 파일 인자가 없을 때 `os.Stdin` 을 그대로 넘기면 됩니다. `bufio.Scanner` 로 줄 단위, `bufio.Reader` 로 바이트 단위를 읽는 것이 표준 관용구입니다.

**4. 커스텀 usage.** `fs.Usage = func() { ... }` 로 도움말 문구를 바꿀 수 있고, `-h` 를 주면 `flag.ErrHelp` 가 돌아오는데 이때는 보통 종료 코드 0 으로 끝냅니다. `errors.Is(err, flag.ErrHelp)` 로 검사합니다.

## 흔한 실수

### 1. 위치 인자 뒤에 플래그를 쓴다

```go
// 틀린 코드
package main

import "flag"

func main() {
	i := flag.Bool("i", false, "대소문자 무시")
	flag.Parse()
	_ = i
	// 실행: mgrep go -i main.go
}
```

`mgrep go -i main.go` 처럼 실행하면 `-i` 가 플래그로 인식되지 않고 그냥 위치 인자(파일 이름)가 됩니다. 결과적으로 `-i` 라는 이름의 파일을 열려다 `open -i: no such file or directory` 가 납니다. Go 의 `flag` 는 첫 번째 플래그가 아닌 인자를 만나면 파싱을 멈추기 때문입니다. GNU 도구나 Python `argparse` 는 섞어 써도 되는 것과 다릅니다. main.go 의 `mistakeFlagOrder` 가 이것을 보여 주므로 출력의 `ignoreCase=false` 와 `files` 를 확인하세요.

```go
package main

import "fmt"

func main() {
	// 고친 사용법: 플래그를 패턴과 파일보다 앞에 둔다.
	fmt.Println("mgrep -i go main.go")
}
```

### 2. 함수 깊은 곳에서 `os.Exit` 을 부른다

```go
// 틀린 코드
package main

import (
	"fmt"
	"os"
)

func process(path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println("에러:", err)
		os.Exit(1)
	}
	defer f.Close()
}

func main() {
	defer fmt.Println("정리 작업")
	process("없는파일")
}
```

"정리 작업" 이 출력되지 않습니다. `os.Exit` 은 deferred 함수를 실행하지 않고 프로세스를 즉시 끝냅니다. 또 테스트에서 이 함수를 부르면 테스트 프로세스 자체가 죽어 버립니다. 에러는 `return err` 로 올리고, `os.Exit` 은 `main` 의 마지막 줄 한 곳에서만 부르세요.

```go
package main

import (
	"fmt"
	"os"
)

func process(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

func main() {
	if err := process("없는파일"); err != nil {
		fmt.Fprintln(os.Stderr, "에러:", err)
		os.Exit(1)
	}
}
```

### 3. `bufio.Scanner` 의 줄 길이 한도를 모른다

```go
// 틀린 코드
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		fmt.Println(sc.Text())
	}
	// sc.Err() 를 확인하지 않음
}
```

기본 설정에서는 한 줄이 약 64KB 를 넘으면 `Scan()` 이 그냥 false 를 돌려주고 멈춥니다. 에러를 확인하지 않으면 입력이 잘린 줄도 모르고 "정상 종료" 하기 때문에 가장 찾기 어려운 버그가 됩니다. `sc.Err()` 는 `bufio.Scanner: token too long` 입니다. main.go 의 「아주 긴 줄」 시연으로 직접 보세요. 고치려면 `sc.Buffer` 로 한도를 늘리고, 반복이 끝난 뒤 반드시 `sc.Err()` 를 돌려줍니다.

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	sc := bufio.NewScanner(strings.NewReader("a\nb\n"))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		fmt.Println(sc.Text())
	}
	if err := sc.Err(); err != nil {
		fmt.Println("에러:", err)
	}
}
```

### 4. 에러 메시지를 stdout 에 찍는다

```go
// 틀린 코드
package main

import "fmt"

func main() {
	fmt.Println("에러: 파일을 열 수 없습니다")
}
```

`mgrep foo a.txt | sort` 처럼 파이프로 이으면 에러 문구가 결과 데이터에 섞여 다음 프로그램으로 흘러갑니다. 에러와 진단은 `fmt.Fprintln(os.Stderr, ...)` 로 보냅니다. 이 프로젝트처럼 `stderr io.Writer` 를 인자로 받으면 테스트에서 따로 검사할 수도 있습니다.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "에러: 파일을 열 수 없습니다")
}
```

### 5. 반복문 안에서 `defer f.Close()` 를 쓴다

```go
// 틀린 코드
package main

import "os"

func main() {
	for _, p := range []string{"a.txt", "b.txt"} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		defer f.Close() // 함수가 끝나야 실행됨
	}
}
```

`defer` 는 반복 한 번이 아니라 함수가 끝날 때 실행됩니다. 파일이 수천 개면 전부 열린 채로 쌓여 `too many open files` 가 날 수 있습니다. 파일 하나를 처리하는 함수(`searchFile`)로 분리하면 그 함수가 끝날 때마다 닫힙니다.

### 6. 쓰지 않는 변수와 import

```go
// 틀린 코드
package main

import (
	"fmt"
	"os"
)

func main() {
	count := 0
	fmt.Println("hi")
}
```

컴파일 오류입니다. `declared and not used: count` 와 `"os" imported and not used` 가 나옵니다. Go 는 경고가 아니라 오류로 취급합니다. 지우거나, 정말 필요하면 `_ = count` 로 쓰세요. 반복 번호를 안 쓰면 `for range n` 이나 `for _, v := range xs` 를 씁니다.

## 주의할 점

- **불리언 플래그의 값 전달.** `-n false` 는 `-n` 을 켜고 `false` 를 위치 인자로 취급합니다. 끄려면 `-n=false` 로 써야 합니다. 값이 있는 플래그(`flag.String`, `flag.Int`)는 `-name value` 와 `-name=value` 둘 다 됩니다.
- **`-` 하나와 `--` 두 개의 차이.** `flag` 는 둘 다 같은 플래그로 받습니다. 하지만 `-abc` 처럼 짧은 옵션을 묶어 쓰는 방식은 지원하지 않습니다. 즉 `-inc` 는 `-i -n -c` 가 아니라 `inc` 라는 이름의 플래그입니다. 단독 `--` 는 이후를 모두 위치 인자로 취급하라는 표시입니다.
- **stdin 은 터미널일 수도 있습니다.** 파일 인자 없이 `mgrep go` 만 실행하면 도구는 키보드 입력을 기다리며 멈춘 것처럼 보입니다. 입력을 끝내려면 Ctrl+D 를 누릅니다. 실제 도구는 `os.Stdin.Stat()` 으로 터미널 여부를 확인해 안내하기도 합니다.
- **`bufio.Scanner` 는 개행을 제거합니다.** 마지막 줄에 개행이 없어도 한 줄로 읽히므로 원본 바이트를 그대로 복사하는 도구에는 맞지 않습니다. 그럴 때는 `io.Copy` 를 쓰세요.
- **대소문자 처리.** `strings.ToLower` 비교는 영어에는 충분하지만 모든 언어의 대소문자 규칙을 정확히 반영하지는 않습니다. 정확한 비교가 필요하면 `strings.EqualFold` 같은 도구를 검토하세요.
- **종료 코드의 범위.** 유닉스에서는 0 부터 255 까지만 의미가 있습니다. 256 이상의 값은 운영체제에 따라 잘려서 다른 값으로 보일 수 있으니 작은 정수로 정하세요.
- **전역 `flag.Parse()` 의 부작용.** 전역 `flag.CommandLine` 은 `ExitOnError` 라서 파싱이 실패하면 `os.Exit(2)` 를 직접 부릅니다. 한 프로세스 안에서 테스트하려면 새 `FlagSet` 을 만들어야 합니다.

## 코드로 확인하기

`go run .` 의 출력은 네 부분입니다.

1. **종료 코드**: 같은 stdin 으로 인자만 바꿔 `run` 을 부릅니다. 패턴 `go` 는 0, `zzz` 는 1, 인자가 없으면 2 와 함께 stderr 에 안내가 찍힙니다. `bytes.Buffer` 로 stdout 과 stderr 를 따로 받았기 때문에 각각 무엇이 나갔는지 구분됩니다.
2. **플래그 위치**: 실수 버전은 `-i` 가 `files` 쪽으로 밀려나고 `ignoreCase` 가 false 입니다. 고친 버전은 반대입니다. 둘의 입력 순서만 다릅니다.
3. **아주 긴 줄**: 70000 글자짜리 줄에서 실수 버전은 `token too long` 에러가 나고, 고친 버전은 일치 1줄 에러 없음으로 나옵니다.
4. **임시 파일**: 두 파일과 없는 파일 하나를 같이 검색합니다. 파일이 여러 개라 파일 이름이 앞에 붙고, 없는 파일은 stderr 로 나가며 종료 코드는 2 가 됩니다. 일치한 줄은 이미 stdout 에 나갔다는 점도 보세요.

`main_test.go` 는 고친 동작만 검증합니다. `TestRun` 은 테이블 주도로 일치·불일치·`-n`·`-i`·`-c`·인자 오류·모르는 플래그를 확인합니다. `TestRunFiles` 는 `t.TempDir()` 로 만든 파일에서 여러 파일 접두어와 없는 파일의 종료 코드를 확인합니다. 나머지 둘은 플래그 순서와 긴 줄 처리를 검사합니다.

## 연습 문제

1. `-v` 플래그를 추가해 패턴이 없는 줄만 출력하게 해 보세요. (힌트: `strings.Contains` 결과를 뒤집으면 되고, 테스트 표에 한 줄만 추가하면 됩니다.)
2. `-m N` 플래그(`fs.IntVar`)를 추가해 일치하는 줄을 N 개까지만 출력하고 멈추게 하세요. (힌트: 파일마다인지 전체인지 먼저 정하고, `search` 안에서 카운터가 N 에 닿으면 반복을 끝냅니다.)
3. 디렉토리를 인자로 주면 안에 있는 일반 파일을 모두 검색하는 `-r` 을 만들어 보세요. (힌트: `filepath.WalkDir` 와 `d.IsDir()` 를 쓰고, 테스트에는 `t.TempDir()` 안에 하위 디렉토리를 만들어 쓰세요.)

## 더 읽기

- flag 패키지 문서: https://pkg.go.dev/flag
- bufio 패키지 문서(Scanner 와 Buffer): https://pkg.go.dev/bufio
- os 패키지 문서(Exit 와 Stdin): https://pkg.go.dev/os
- Go 테스트 패키지: https://pkg.go.dev/testing