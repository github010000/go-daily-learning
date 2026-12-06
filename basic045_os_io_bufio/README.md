## 한 줄 요약

파일은 `os` 로 열고, 읽고 쓰는 일은 `io.Reader` 와 `io.Writer` 로 조립하며, `bufio.Scanner` 의 줄 길이 한계와 쓰기 파일의 `Close` 에러는 반드시 직접 챙겨야 합니다.

## 왜 필요한가

Python 은 `with open(...) as f` 로 닫기를 맡기고, Java 는 `try-with-resources` 와 `BufferedReader` 를, JavaScript(Node.js)는 `fs.createReadStream().pipe(...)` 를 씁니다. 공통된 고민은 "큰 파일을 통째로 메모리에 올리지 않고 흘려보내면서, 열린 자원을 반드시 닫는 것"입니다. Go 는 이 문제를 언어 기능이 아니라 아주 작은 인터페이스 두 개로 풉니다. `Read(p []byte) (n int, err error)` 를 가진 것이 `io.Reader`, `Write` 를 가진 것이 `io.Writer` 입니다. 파일, 네트워크 연결, HTTP 본문, 압축 스트림, 메모리 버퍼가 모두 이 모양이라서 서로 자유롭게 끼워 맞출 수 있습니다.

닫기는 `defer f.Close()` 라는 관용구로 처리합니다. `with` 같은 전용 문법이 없는 대신 `defer` 하나로 모든 자원에 통하게 한 것입니다. 그 대가로 `Close` 가 돌려주는 에러를 직접 다뤄야 합니다. 읽기 파일에서는 무시해도 대개 무해하지만, 쓰기 파일에서는 버퍼링된 데이터가 `Close` 시점에 실제로 반영되며 실패가 드러날 수 있습니다. Python 이나 Java 는 예외로 올라오지만, Go 는 반환값이라서 버리면 조용히 사라집니다. 또 `bufio.Scanner` 는 편하게 줄을 읽어 주는 대신 한 줄 최대 길이가 기본 64KB(`bufio.MaxScanTokenSize`)로 제한되어 있고, 넘으면 조용히 멈춥니다. 이 두 가지가 이번 주제의 핵심 함정입니다.

## 기본 사용

파일 열기와 닫기의 기본형입니다. 에러 확인 후에 `defer` 를 거는 순서가 중요합니다. 열기에 실패한 `f` 는 `nil` 이기 때문입니다.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("없는파일.txt")
	if err != nil {
		fmt.Println("열기 실패:", err)
		return
	}
	defer f.Close()
}
```

작은 파일은 `os.ReadFile` 과 `os.WriteFile` 로 한 번에 처리하고, 큰 파일은 스트림으로 다룹니다. 스트림을 이어 붙이는 도구는 `io` 패키지에 있습니다.

```go
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	h := sha256.New()
	// 한 번 읽은 데이터를 표준 출력과 해시에 동시에 보냅니다.
	w := io.MultiWriter(os.Stdout, h)
	io.Copy(w, io.LimitReader(strings.NewReader("hello, world\n"), 5))
	fmt.Println()
}
```

줄 단위로 읽을 때는 `bufio.Scanner` 를 쓰고, 반복이 끝난 뒤 반드시 `Err()` 를 확인합니다.

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	sc := bufio.NewScanner(strings.NewReader("a\nb\n"))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20) // 한 줄 최대 1MB 까지 허용
	for sc.Scan() {
		fmt.Println(sc.Text())
	}
	if err := sc.Err(); err != nil {
		fmt.Println("읽기 실패:", err)
	}
}
```

쓰기 쪽 `bufio.Writer` 는 내부 버퍼(기본 4096바이트)에 모았다가 한꺼번에 내보냅니다. 마지막에 `Flush` 를 부르지 않으면 버퍼에 남은 데이터가 사라집니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...` : 아무 출력 없이 끝나야 정상입니다.
- `go run .` : 「Close 에러」 절에서 실수 버전은 `<nil>`, 고친 버전은 에러 메시지가 찍히는 차이를 보세요. 「Scanner」 절에서는 실수 버전의 줄 수가 실제(3줄)보다 적게 나오고, `ErrTooLong` 인가 항목이 `true` 인 것을 확인하세요. 「Flush」 절에서는 두 파일 크기가 다릅니다.
- `go test -v ./...` : `t.Run` 으로 나뉜 하위 테스트 이름(짧은 줄, 긴 줄 한도 확장, 긴 줄 한도 부족)이 모두 `PASS` 로 나와야 합니다.

## 실전에서는 이렇게 쓴다

**1. 설정·로그 파일을 줄 단위로 처리하는 CLI.** `os.Open` 후 `bufio.Scanner` 로 한 줄씩 읽고, 끝나면 `sc.Err()` 를 확인하는 것이 표준 모양입니다. 표준 입력도 `os.Stdin` 이 `io.Reader` 이므로 똑같은 함수에 그대로 넘길 수 있습니다. 함수 인자를 `*os.File` 이 아니라 `io.Reader` 로 받으면, 테스트에서 `strings.NewReader` 를 넣을 수 있어 임시 파일조차 필요 없습니다. 이 프로젝트의 `countLinesFixed` 가 그 예입니다.

**2. 파일 쓰기 함수.** 표준 라이브러리 코드와 여러 오픈소스에서 이름 있는 반환값과 `defer` 를 조합해 `Close` 에러를 살리는 패턴을 흔히 봅니다. 위의 `writeFileSafe` 가 그 형태입니다. 더 안전하게 하려면 임시 파일에 쓰고 `Sync` 후 `os.Rename` 으로 교체하는 방식을 씁니다. 도중에 죽어도 원본이 반쯤 쓰인 상태로 남지 않기 때문입니다.

**3. 스트림 조립.** `io.Copy(dst, src)` 로 파일을 복사하고, `io.TeeReader` 로 읽는 동안 로그나 해시를 곁들이고, `io.LimitReader` 로 요청 본문 크기를 제한합니다. HTTP 서버에서 `http.MaxBytesReader` 로 업로드 크기를 막는 것도 같은 발상입니다. `io.ReadAll` 은 크기 제한 없이 전부 읽으므로 신뢰할 수 없는 입력에는 `LimitReader` 와 함께 쓰세요.

## 흔한 실수

### 1. 쓰기 파일의 `Close` 에러를 버린다

```go
// 틀린 코드
package main

import "os"

func save(path string, data []byte) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close() // 에러가 사라집니다
	_, err = f.Write(data)
	return err
}

func main() { _ = save("x", nil) }
```

컴파일도 되고 대부분 잘 돕니다. 하지만 디스크가 가득 찼거나 네트워크 파일시스템에서 마지막 반영이 실패하면, `Write` 는 성공했는데 `Close` 만 실패할 수 있습니다. 이때 `save` 는 `nil` 을 돌려주어 호출자는 저장에 성공했다고 믿습니다. 이 프로젝트의 `saveBuggy` 가 바로 그 상황이며, 실행하면 `<nil>` 이 찍힙니다. 고치려면 이름 있는 반환값에 `Close` 에러를 합칩니다.

```go
package main

import "os"

func save(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = f.Write(data)
	return err
}

func main() { _ = save(os.DevNull, nil) }
```

`if err == nil` 조건은 쓰기 에러가 이미 있으면 그것을 덮어쓰지 않으려는 것입니다. 둘 다 남기고 싶다면 `errors.Join` 도 쓸 수 있습니다.

### 2. `Scanner` 가 긴 줄에서 조용히 멈춘다

```go
// 틀린 코드
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	sc := bufio.NewScanner(strings.NewReader("a\n" + strings.Repeat("x", 70000) + "\nb\n"))
	n := 0
	for sc.Scan() {
		n++
	}
	fmt.Println(n) // 3 이 아니라 더 적게 나옵니다
}
```

한 줄이 기본 한도(64KB)를 넘으면 `Scan` 이 `false` 를 돌려주고 루프가 끝납니다. panic 도 없고 로그도 없이 뒤의 줄을 전부 놓칩니다. 원인은 `sc.Err()` 에 `bufio.ErrTooLong`("bufio.Scanner: token too long")이 담겨 있기 때문인데, 확인하지 않으면 모릅니다. 고치는 방법은 두 가지입니다. 한도를 늘리고 `Err()` 를 확인하거나, 줄 길이에 제한이 없어야 한다면 `bufio.Reader.ReadString('\n')` 를 씁니다.

```go
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	sc := bufio.NewScanner(strings.NewReader("a\n" + strings.Repeat("x", 70000) + "\nb\n"))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	n := 0
	for sc.Scan() {
		n++
	}
	fmt.Println(n, sc.Err())
}
```

### 3. `bufio.Writer` 의 `Flush` 를 잊는다

```go
// 틀린 코드
package main

import (
	"bufio"
	"os"
)

func main() {
	f, _ := os.Create(os.DevNull)
	defer f.Close()
	bw := bufio.NewWriter(f)
	bw.WriteString("hello\n") // Flush 가 없어 파일에 닿지 않습니다
}
```

에러도 panic 도 없이 빈 파일이 남습니다. 버퍼 크기보다 적게 쓰면 `f.Close()` 가 불려도 `bufio.Writer` 안의 데이터는 파일로 내려가지 않습니다. `Close` 는 `bufio.Writer` 가 아니라 `os.File` 의 메서드이기 때문입니다. 이 프로젝트의 「Flush」 시연에서 Flush 를 안 한 파일의 크기를 직접 확인하세요. 고친 코드는 `Flush` 의 에러까지 확인합니다.

```go
package main

import (
	"bufio"
	"os"
)

func main() {
	f, err := os.Create(os.DevNull)
	if err != nil {
		return
	}
	defer f.Close()
	bw := bufio.NewWriter(f)
	bw.WriteString("hello\n")
	if err := bw.Flush(); err != nil {
		panic(err)
	}
}
```

### 4. 에러 확인 전에 `defer f.Close()` 를 건다

```go
// 틀린 코드
package main

import "os"

func main() {
	f, err := os.Open("없는파일.txt")
	defer f.Close()
	if err != nil {
		return
	}
}
```

열기에 실패하면 `f` 는 `nil` 입니다. `(*os.File).Close` 는 `nil` 리시버에 대해 `os.ErrInvalid` 를 돌려주도록 방어되어 있어서 이 경우 당장 터지지는 않지만, 다른 타입이나 `f.Name()` 같은 호출에서는 nil 포인터 panic(`invalid memory address or nil pointer dereference`)이 날 수 있습니다. 습관으로 항상 `err` 확인 뒤에 `defer` 를 두세요.

```go
package main

import "os"

func main() {
	f, err := os.Open("없는파일.txt")
	if err != nil {
		return
	}
	defer f.Close()
}
```

### 5. 반복문 안에서 `defer` 로 닫는다

```go
// 틀린 코드
package main

import "os"

func readAll(paths []string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		defer f.Close() // 함수가 끝날 때까지 하나도 안 닫힙니다
	}
}

func main() { readAll(nil) }
```

`defer` 는 반복이 아니라 함수가 끝날 때 실행됩니다. 파일이 수만 개면 `too many open files` 에러를 만납니다. 파일 하나를 처리하는 함수를 따로 빼서 그 안에서 `defer` 를 쓰세요.

```go
package main

import "os"

func readOne(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

func main() {
	for _, p := range []string{"a", "b"} {
		_ = readOne(p)
	}
}
```

## 주의할 점

- **`Read` 는 요청한 만큼 안 읽을 수 있습니다.** `n < len(p)` 여도 에러가 아닙니다. 정확히 필요한 길이가 있으면 `io.ReadFull` 을 쓰고, 끝은 `io.EOF` 로 판별합니다. `n > 0` 이면서 `err != nil` 인 경우도 있으니 `n` 을 먼저 처리하세요.
- **`Scanner.Text()` 와 `Bytes()` 의 수명.** `Bytes()` 가 돌려주는 슬라이스는 다음 `Scan` 에서 덮어써집니다. 모아 두려면 `Text()` 로 문자열 복사를 하거나 `append([]byte(nil), b...)` 로 복사하세요.
- **`os.ReadFile` / `io.ReadAll` 은 크기 제한이 없습니다.** 사용자가 올린 파일이나 네트워크 입력에 쓰면 메모리를 다 쓸 수 있습니다. `io.LimitReader` 를 앞에 두세요.
- **윈도우 줄바꿈.** `Scanner` 의 기본 분리 함수는 줄 끝의 `\r` 을 제거해 주지만, `bufio.Reader.ReadString('\n')` 는 `\r\n` 을 그대로 돌려줍니다. 두 방식의 결과가 다를 수 있습니다.
- **`Close` 를 두 번 부르면 에러.** `defer` 와 명시적 `Close` 를 함께 쓰면 두 번째 호출이 `os.ErrClosed` 를 돌려줍니다. 위 `writeBuffered` 처럼 한쪽으로 통일하세요.
- **`Sync` 는 별개.** `Close` 가 성공해도 운영체제 캐시에만 있을 수 있습니다. 전원 장애에도 살아남아야 하는 데이터는 `f.Sync()` 를 호출해야 합니다.

## 코드로 확인하기

`go run .` 의 출력은 네 구간입니다.

1. **Close 에러**: `saveBuggy` 와 `saveFixed` 는 같은 가짜 파일에 같은 데이터를 쓰지만, 앞은 `<nil>`, 뒤는 "디스크 가득 참(시뮬레이션)" 에러를 돌려줍니다. 차이는 오직 `defer` 에서 `Close` 의 반환값을 버렸느냐입니다.
2. **Scanner**: 같은 입력(짧은 줄, 70000자 줄, 짧은 줄)에 대해 실수 버전은 중간에서 멈춰 실제보다 적은 줄 수를 냅니다. 한도를 그대로 두고 `Err()` 만 확인하면 `ErrTooLong` 이 보이고, 한도를 늘리면 3줄을 모두 셉니다.
3. **Flush**: 같은 내용을 쓰고도 Flush 를 안 한 파일은 크기가 작게(작은 입력이면 비어서) 나옵니다.
4. **조립**: `io.MultiWriter` 로 복사와 해시를 동시에 하고, `io.LimitReader` 로 앞 5바이트만 읽습니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestCountLinesFixed` 는 테이블 주도 방식으로 짧은 줄, 확장한 한도, 부족한 한도(에러 발생)를 확인하고, `TestSaveFixedReturnsCloseError` 는 `Close` 에러가 반환되는지, 나머지 테스트는 파일 왕복, `Flush` 후 크기, 알려진 sha256 값, `LimitReader` 를 확인합니다.

## 연습 문제

1. (쉬움) `os.ReadFile` 로 읽은 파일의 줄 수를 `strings.Split` 으로 세는 함수를 만들고, 같은 일을 `bufio.Scanner` 로 하는 함수와 결과를 비교해 보세요. 힌트: 마지막 줄바꿈 뒤의 빈 문자열을 어떻게 처리할지 정해야 합니다.
2. (보통) `io.TeeReader` 를 써서 파일을 읽으면서 동시에 읽은 바이트 수를 세는 `io.Writer` 구현체를 연결해 보세요. 힌트: `Write` 가 `len(p)` 를 더하고 `len(p), nil` 을 돌려주면 됩니다.
3. (어려움) 임시 파일에 쓰고 `Sync`, `Close` 에러를 모두 확인한 뒤 `os.Rename` 으로 교체하는 `atomicWrite(path, data)` 를 만들어 보세요. 힌트: `os.CreateTemp` 를 대상 파일과 같은 디렉터리에 만들어야 `Rename` 이 안전하고, 실패 시 임시 파일을 `os.Remove` 로 지워야 합니다.

## 더 읽기

- https://pkg.go.dev/io — `Reader`, `Writer`, `Copy`, `MultiWriter`, `LimitReader`, `TeeReader` 정의
- https://pkg.go.dev/bufio — `Scanner.Buffer` 와 `ErrTooLong`, `Writer.Flush` 설명
- https://pkg.go.dev/os — `Open`, `Create`, `ReadFile`, `CreateTemp`, `MkdirTemp`
- https://go.dev/blog/errors-are-values — 에러를 값으로 다루는 Go 의 철학