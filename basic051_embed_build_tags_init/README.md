## 한 줄 요약

`//go:embed` 는 파일을 실행 파일 안에 넣고, `//go:build` 는 어떤 파일을 빌드에 포함할지 정하며, `init` 은 main 보다 먼저 자동으로 도는 함수인데 편하지만 숨은 동작을 만들기 쉬우니 아껴 써야 한다.

## 왜 필요한가

서버를 배포할 때 HTML 템플릿, SQL 마이그레이션, 기본 설정 파일이 따로 따라다니면 "실행 파일만 복사했더니 템플릿이 없다" 같은 사고가 납니다. Python 은 패키지 안의 데이터 파일을 `importlib.resources` 로 읽고, Java 는 jar 안의 리소스를 `getResourceAsStream` 으로 읽으며, JavaScript 는 번들러(webpack 등)가 파일을 묶어 줍니다. 모두 별도의 도구나 런타임 기능에 기대는 방식입니다. Go 는 1.16 부터 컴파일러가 직접 파일을 바이너리에 넣어 주므로, 결과물이 단일 실행 파일 하나라는 Go 의 장점이 그대로 유지됩니다.

조건부 컴파일도 마찬가지입니다. C 는 전처리기 `#ifdef` 로 한 파일 안에서 코드를 가르지만, Go 는 파일 단위로 포함 여부를 정합니다. 한 파일 안에서 조건을 섞지 않으니 "이 OS 에서는 어떤 코드가 컴파일되나" 가 파일 목록만 봐도 드러납니다. 한편 `init` 은 Python 의 모듈 최상위 코드, Java 의 static 초기화 블록과 비슷한 자리를 차지합니다. Go 는 이것을 허용하되 실행 순서를 언어 명세로 엄격히 정해 두었습니다. 다만 호출하는 곳이 코드에 보이지 않아서, 표준 라이브러리 바깥에서는 남용하지 말라는 것이 커뮤니티의 합의입니다.

## 기본 사용

**embed.** 패키지 수준 변수 바로 위에 지시어를 둡니다. 변수 타입으로 내용 형태를 고릅니다.

```go
package main

import (
	"embed"
	"fmt"
)

//go:embed main.go
var one string // 파일 하나를 문자열로

//go:embed main.go
var raw []byte // 바이트 슬라이스로

//go:embed main.go
var files embed.FS // 읽기 전용 파일 시스템 (여러 파일, 디렉터리)

func main() {
	data, _ := files.ReadFile("main.go")
	fmt.Println(len(one) == len(raw), len(data) > 0)
}
```

`string`, `[]byte` 에는 `import _ "embed"` 만 있어도 되지만 `embed.FS` 를 쓰면 정식 import 가 필요합니다. 경로는 해당 소스 파일이 있는 디렉터리 기준이고, 그 밖(`..`)으로는 나갈 수 없습니다. 디렉터리를 임베드하면 `.` 이나 `_` 로 시작하는 파일은 빠지는데, `all:` 접두사를 붙이면 포함됩니다 (`//go:embed all:static`).

**빌드 태그.** 파일 맨 위에 두고, 뒤에 빈 줄을 둡니다.

```text
//go:build linux && amd64

package platform
```

`go build -tags debug` 로 직접 만든 태그를 켤 수 있습니다. 파일 이름도 조건이 됩니다. `db_linux.go` 는 Linux 에서만, `x_test.go` 는 테스트 때만 컴파일됩니다. 표현식은 `&&`, `||`, `!`, 괄호를 씁니다.

**init.** 인자도 반환값도 없고, 한 패키지(심지어 한 파일)에 여러 개 둘 수 있습니다. 순서는 다음과 같습니다.

1. 의존하는 import 패키지가 먼저 완전히 초기화됩니다.
2. 패키지 수준 변수가 의존 관계 순서로 초기화됩니다 (선언 순서가 기본, 의존이 있으면 앞당겨짐).
3. `init` 함수들이 소스에 나온 순서대로 실행됩니다 (파일이 여러 개면 go 도구가 파일 이름 순으로 넘기는 것이 관례).
4. 그 다음에 `main` 이 시작됩니다.

`init` 은 직접 호출할 수 없고, 이름으로 참조할 수도 없습니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 지시어나 빌드 태그 형식에 문제가 있으면 여기서 경고가 나올 수 있습니다.
- `go run .`: 「init 실행 순서」 목록에서 depB 가 depA 보다 먼저 나오는지, 그리고 「실수 버전」 환경 변수 값이 빈 문자열인데 「고친 버전」은 prod 인지 보세요. embed 쪽에서는 「실수 버전」 줄이 true, 「고친 버전」 줄이 false 인 것이 핵심입니다.
- `go test -v ./...`: `TestLoadMode` 의 하위 테스트 이름(`t.Run`)과 `TestInitOrder` 등 네 개가 PASS 인지 확인하세요.

빌드 태그를 직접 체험하려면 임시 파일 `extra_debug.go` 에 `//go:build debug` 와 `package main` 을 쓰고 `go build -tags debug .` 와 `go build .` 를 비교해 보세요. 파일을 만들었다면 끝난 뒤 지우는 것을 잊지 마세요.

## 실전에서는 이렇게 쓴다

**1. 웹 서버의 정적 파일과 템플릿.** 가장 흔한 모습입니다.

```text
//go:embed templates/*.html
var tmplFS embed.FS

//go:embed all:static
var staticFS embed.FS

// 사용: template.ParseFS(tmplFS, "templates/*.html")
//       http.FileServer(http.FS(staticFS)) 
```

`html/template` 의 `ParseFS`, `net/http` 의 `http.FS` 가 `fs.FS` 인터페이스를 받으므로 `embed.FS` 가 그대로 들어갑니다. 개발 중에는 `os.DirFS("static")` 으로 바꿔 끼워 재컴파일 없이 확인하기도 합니다. 둘 다 `fs.FS` 이기 때문입니다.

**2. 플랫폼별 구현 분리.** 표준 라이브러리 `os`, `syscall`, `net` 이 이 방식입니다. `file_unix.go`, `file_windows.go` 를 두고 같은 이름의 함수를 각각 구현하면 컴파일러가 해당 OS 의 파일만 고릅니다. 디버그 전용 로깅은 `debug.go` (`//go:build debug`) 와 `nodebug.go` (`//go:build !debug`) 쌍으로 만듭니다.

**3. init 의 정당한 용도: 등록.** `database/sql` 드라이버, `image/png` 같은 포맷은 `init` 에서 자기 자신을 등록합니다. 사용자는 `import _ "github.com/lib/pq"` 처럼 빈 식별자로 가져오기만 합니다. 또 `regexp.MustCompile` 을 패키지 변수로 두는 관용구도 있습니다. 실패하면 개발자 실수이므로 시작 시 바로 터지는 것이 낫습니다.

## 흔한 실수

### 함수 안에서 embed 를 쓴다

```go
// 틀린 코드
func load() string {
	//go:embed hello.txt
	var s string
	return s
}
```

컴파일 오류로 `go:embed cannot apply to var inside func` 가 나옵니다. 지시어는 링커가 데이터를 심는 작업이라 지역 변수에는 적용할 수 없습니다. 패키지 수준으로 옮기세요.

```go
//go:embed hello.txt
var hello string

func load() string { return hello }
```

### embed 를 쓰면서 embed 패키지를 import 하지 않는다

```go
// 틀린 코드
package main

//go:embed hello.txt
var hello string
```

`//go:embed only allowed in Go files that import "embed"` 라는 오류가 납니다. `string`, `[]byte` 만 쓸 때는 `import _ "embed"` 한 줄이면 충분합니다. 지시어는 주석처럼 보이지만 컴파일러가 해석하므로, 패키지를 가져왔다는 표시가 있어야 합니다.

```go
import _ "embed"
```

### 부모 디렉터리나 존재하지 않는 파일을 가리킨다

`//go:embed ../config.yaml` 은 빌드가 실패합니다. 임베드 대상은 해당 소스 파일이 속한 패키지 디렉터리와 그 아래만 가능합니다(모듈 바깥이나 `..` 불가). 패턴이 아무 파일과도 맞지 않아도 오류입니다. 런타임이 아니라 빌드 때 걸러지는 점이 장점이니, 파일을 패키지 아래로 옮기거나 임베드를 담당하는 작은 패키지를 최상위에 두고 다른 곳에서 import 하세요.

### 임베드한 []byte 를 그대로 돌려줘서 원본이 바뀐다

```go
// 틀린 코드
//go:embed main.go
var data []byte

func Data() []byte { return data }

// 호출자:  Data()[0] = 'X'  // 전역 원본이 바뀐다
```

`string` 은 불변이라 안전하지만, `[]byte` 는 같은 배열을 공유하므로 한 곳의 수정이 모든 곳에 영향을 줍니다. 이 저장소의 main.go 를 돌리면 「실수 버전」이 true 로 찍히는 것으로 확인됩니다. 복사본을 주거나, 아예 `string` 으로 임베드하세요.

```go
import "bytes"

func SafeData() []byte { return bytes.Clone(data) }
```

### 빌드 태그 아래에 빈 줄이 없거나 옛 문법만 쓴다

```go
// 틀린 코드
//go:build linux
package platform
```

문서가 권하는 형식은 제약 뒤에 반드시 빈 줄을 두는 것입니다. 그래야 패키지 문서 주석과 구분됩니다. 또 `// +build linux` 는 Go 1.17 이전 문법이라 새 코드에서는 `//go:build` 를 쓰세요. 한 줄에 둘 다 쓰던 시절의 코드를 만나면 `gofmt` 가 정리해 줍니다. 위치도 중요해서, `package` 줄 뒤에 쓰면 효과가 없습니다.

```text
//go:build linux

package platform
```

### init 에서 환경 변수나 설정을 읽어 전역에 박는다

```go
// 틀린 코드
var mode string

func init() {
	mode = os.Getenv("DEMO_MODE")
}
```

main.go 가 이 장면을 재현합니다. 프로그램이 시작된 뒤에 `os.Setenv` 로 값을 바꿔도 `mode` 는 init 시점의 값(대개 빈 문자열) 그대로입니다. 테스트에서도 문제입니다. 테스트 바이너리가 시작될 때 이미 init 이 끝나 있어서, 테스트마다 다른 환경을 주기 어렵습니다. 값을 읽는 함수를 따로 만들고 호출하는 쪽이 시점을 정하게 하세요.

```go
func loadMode(getenv func(string) string) string {
	if m := getenv("DEMO_MODE"); m != "" {
		return m
	}
	return "dev"
}
```

### init 안에서 실패를 숨기거나 panic 한다

```go
// 틀린 코드
func init() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	globalDB = db
}
```

init 은 오류를 반환할 수 없어서 `log.Fatal` 이나 panic 으로 프로세스를 죽이는 수밖에 없습니다. 이 패키지를 import 만 해도 DB 연결이 일어나고, 테스트와 도구(`go vet` 제외)도 그 영향을 받을 수 있습니다. `main` 에서 `NewDB(cfg) (*DB, error)` 를 호출하고 명시적으로 넘기세요.

### init 호출을 시도하거나 순서를 import 순서로 착각한다

`init()` 을 직접 부르면 `undefined: init` 오류가 납니다. 또 여러 파일에 init 이 흩어져 있을 때 "A 파일 init 이 B 보다 먼저겠지" 하고 의존하면, 파일 이름 정렬 같은 우연에 기대게 됩니다. 순서가 중요한 일은 init 이 아니라 명시적인 함수 호출 한 줄씩으로 표현하세요.

## 주의할 점

- **임베드는 바이너리 크기와 메모리를 늘립니다.** 수백 MB 영상 같은 것을 넣으면 실행 파일도 그만큼 커집니다. 자주 바뀌는 큰 자원은 별도 배포가 낫습니다.
- **embed.FS 는 읽기 전용입니다.** 쓰기가 필요하면 시작할 때 임시 디렉터리에 꺼내 쓰는 방식을 써야 합니다. 파일의 수정 시각 정보도 의미 있게 제공되지 않으니 캐시 검증에 쓰지 마세요.
- **`.git` 같은 숨김 파일, `_` 시작 파일은 디렉터리 임베드에서 빠집니다.** `all:` 접두사 또는 파일 이름을 직접 지정하면 포함됩니다. 배포했더니 일부 파일만 없는 경우의 단골 원인입니다.
- **빌드 태그가 맞지 않는 파일은 `go vet` 와 컴파일 대상에서 통째로 빠집니다.** 그 파일의 오타나 컴파일 오류는 해당 조건으로 빌드하기 전까지 발견되지 않습니다. CI 에서 `GOOS=windows go vet ./...` 처럼 조건을 바꿔 돌려 보세요.
- **init 순서는 패키지 간 의존이 먼저입니다.** 하지만 서로 의존하지 않는 패키지끼리의 순서에 기대면 안 됩니다. 그리고 순환 import 는 허용되지 않으므로 init 으로 서로를 준비시키는 구조는 만들 수 없습니다.
- **테스트 파일의 init 도 같이 돕니다.** `_test.go` 에 있는 init 은 `go test` 에서만 실행되어 운영과 다른 상태를 만들 수 있습니다.
- **다른 언어 습관.** Python 의 `if __name__ == "__main__":` 같은 구분이 없으므로, init 의 부수효과는 import 한 모든 프로그램에서 실행됩니다.

## 코드로 확인하기

`go run .` 의 첫 구역(init 실행 순서)은 번호 목록으로 나옵니다. 선언은 `depA` 가 앞에 있는데도 depB 가 먼저 찍히는 것이 의존 분석의 결과입니다. 그 뒤에 이름 없는 변수, 마지막으로 init #1, init #2 가 나옵니다. 모든 변수 초기화가 init 보다 앞이라는 규칙이 그대로 보입니다.

이어지는 두 줄이 init 남용의 증거입니다. 「실수 버전」은 시작 시점에 읽은 값이라 나중에 `Setenv("DEMO_MODE", "prod")` 를 해도 따라오지 못하고, 「고친 버전」은 호출할 때 읽으므로 prod 가 나옵니다.

embed 구역에서는 main.go 자신을 임베드했기 때문에 `embed.FS` 목록에 main.go 하나만 나옵니다. 「실수 버전」은 반환받은 슬라이스를 고쳤더니 원본이 바뀌어 true, 「고친 버전」은 `bytes.Clone` 복사본이라 false 입니다.

main_test.go 는 고친 쪽과 기본 동작만 검증합니다. `TestLoadMode` 는 테이블 주도 방식으로 가짜 getenv 를 넣고, `TestInitOrder` 는 initLog 에서 순서 관계를 확인하며, `TestEmbeddedContents` 는 string, []byte, FS 가 같은 내용인지, `TestSafeBytesIsCopy` 는 복사본을 바꿔도 원본이 그대로인지 봅니다.

## 연습 문제

1. `hello.txt` 파일을 만들고 `//go:embed hello.txt` 로 string 변수에 넣어 출력해 보세요. (힌트: 파일은 main.go 와 같은 디렉터리, 변수는 패키지 수준.)
2. `templates/` 디렉터리에 HTML 두 개를 두고 `embed.FS` 와 `fs.WalkDir` 로 파일 이름을 모두 출력해 보세요. 그중 `_draft.html` 이 나오는지 확인하고, 나오게 하려면 어떻게 하는지도 해 보세요. (힌트: `all:` 접두사.)
3. `debug.go` (`//go:build debug`) 와 `nodebug.go` (`//go:build !debug`) 에 같은 이름의 상수 `Debug` 를 각각 true/false 로 정의하고 `go run -tags debug .` 와 `go run .` 의 차이를 확인해 보세요. 그다음 init 을 쓰던 설정 코드를 `NewConfig(getenv)` 형태로 바꾸는 리팩터링을 해 보세요. (힌트: 두 파일 모두 같은 package 이름, 빈 줄을 잊지 말 것.)

## 더 읽기

- [embed 패키지 문서](https://pkg.go.dev/embed)
- [Go 명세: 패키지 초기화](https://go.dev/ref/spec#Package_initialization)
- [go build 의 빌드 제약 설명](https://pkg.go.dev/cmd/go#hdr-Build_constraints)
- [Go 블로그: Go 1.16 의 embed](https://go.dev/blog/go1.16)