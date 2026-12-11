# text/template 과 html/template

## 한 줄 요약

`text/template` 은 어떤 텍스트든 만드는 범용 템플릿이고, `html/template` 은 같은 문법에 **값이 놓인 위치(본문·속성·URL·JS)를 파악해 알맞게 이스케이프**를 더해 XSS 를 막는 템플릿이다. HTML 을 만들 때는 항상 후자를 쓴다.

## 왜 필요한가

웹 페이지나 이메일, 설정 파일은 고정된 틀에 값을 끼워 넣어 만든다. 문자열 `+` 로 이어 붙이면 틀과 값의 경계가 흐려지고, 사용자 입력이 `<script>` 를 품고 있으면 그대로 실행되는 XSS 가 생긴다. 다른 언어에는 Jinja2(Python), Handlebars·EJS(JavaScript), Thymeleaf·JSP(Java) 같은 템플릿 엔진이 있고, 대부분 엔진이 별도 설치 대상이다. 이스케이프도 엔진마다 기본값이 다르다. 예를 들어 Jinja2 는 설정을 켜야 자동 이스케이프가 되고, EJS 에서는 `<%=` 와 `<%-` 를 헷갈리면 바로 구멍이 난다.

Go 는 두 패키지를 **표준 라이브러리에 같은 API 로** 넣었다. 문법과 메서드(`Parse`, `Execute`, `Funcs`)가 똑같아서 `import` 한 줄만 바꾸면 전환된다. 핵심 차이는 이스케이프가 **기본값이고 끌 때 명시해야 한다**는 점이다. 또 html/template 은 단순히 `<` 를 `&lt;` 로 바꾸는 게 아니라 템플릿을 HTML·속성·URL·JS·CSS 문맥으로 파싱해서 `{{.}}` 가 놓인 자리마다 다른 이스케이프 함수를 자동으로 끼워 넣는다. 본문에서는 HTML 이스케이프, `href` 에서는 URL 검사, `<script>` 안에서는 JS 값으로 인코딩한다. 개발자가 `{{.}}` 마다 어떤 이스케이프를 쓸지 고를 필요가 없고, 고르다 틀릴 일도 없다.

Go 가 이렇게 한 이유는 "안전한 쪽이 기본이어야 한다"는 설계 때문이다. 대가도 있다. 템플릿 문법이 의도적으로 빈약해서(복잡한 로직 금지) 파이썬 엔진처럼 템플릿 안에서 마음대로 코드를 짜기 어렵다. 로직은 Go 코드에서 처리하고 템플릿은 표시만 맡는 구조를 강제하는 셈이다.

## 기본 사용

핵심 문법은 `{{ }}` 하나다. 점(`.`)은 "현재 데이터"를 뜻한다.

```go
package main

import (
	"os"
	"text/template"
)

func main() {
	t := template.Must(template.New("hi").Parse("안녕 {{.Name}}!\n"))
	if err := t.Execute(os.Stdout, map[string]string{"Name": "gopher"}); err != nil {
		panic(err)
	}
}
```

자주 쓰는 동작은 다음과 같다.

- `{{.Field}}`: 구조체 필드나 맵 키. 구조체 필드는 **대문자로 시작**해야 한다
- `{{if .Ok}}...{{else}}...{{end}}`: 조건. 빈 문자열, 0, nil, 빈 슬라이스는 거짓
- `{{range $i, $x := .Items}}...{{else}}...{{end}}`: 반복. 비었을 때 else 가 실행된다
- `{{with .X}}...{{end}}`: X 가 비어 있지 않을 때만 `.` 를 X 로 바꿔 실행
- `{{.Name | upper}}`: 파이프라인. `Funcs` 로 등록한 함수를 연결
- `{{define "x"}}...{{end}}` 와 `{{template "x" .}}`: 조각 정의와 호출
- `{{- ... -}}`: 앞뒤 공백 제거

같은 코드를 html/template 으로 바꾸려면 import 만 바꾼다.

```go
package main

import (
	"html/template"
	"os"
)

func main() {
	t := template.Must(template.New("c").Parse("<p>{{.}}</p>\n"))
	if err := t.Execute(os.Stdout, "<script>alert(1)</script>"); err != nil {
		panic(err)
	}
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없어야 정상이다.
- `go run .`: "2. 실수 버전 vs 고친 버전" 절에서 text/template 버전은 `<script>` 가 그대로, html/template 버전은 `&lt;script&gt;` 로 바뀐 줄을 비교한다. 3절에서는 같은 `{{.}}` 가 위치에 따라 다르게 변환되는 것을 본다. `href` 줄에서 `javascript:` 가 어떻게 바뀌었는지도 확인하자.
- `go test -v ./...`: 모든 테스트가 `PASS` 이고 `t.Run` 하위 테스트 이름이 들여쓰기로 보인다.

## 실전에서는 이렇게 쓴다

**1. 레이아웃과 조각을 나누고 서버 시작 시 한 번만 파싱하기.** 실제 웹 서버는 템플릿을 패키지 변수로 한 번만 파싱하고, 요청마다 `Execute` 만 한다. 파싱 오류는 시작할 때 바로 죽게 하려고 `template.Must` 를 쓴다.

```go
package main

import (
	"html/template"
	"os"
)

var page = template.Must(template.New("layout").Parse(
	`{{define "layout"}}<h1>{{.Title}}</h1>{{template "body" .}}{{end}}` +
		`{{define "body"}}<p>{{.Text}}</p>{{end}}`))

func main() {
	data := map[string]string{"Title": "제목", "Text": "<b>본문</b>"}
	if err := page.ExecuteTemplate(os.Stdout, "layout", data); err != nil {
		panic(err)
	}
}
```

**2. 파일은 embed 로 묶기.** 템플릿 파일이 많으면 `//go:embed templates/*.html` 로 바이너리에 넣고 `template.ParseFS` 로 읽는 방식이 관용적이다. 배포할 때 파일을 따로 챙길 필요가 없다.

**3. 핸들러에서는 버퍼에 먼저 렌더링.** 표준 라이브러리 `net/http` 를 쓰는 서버는 `bytes.Buffer` 에 `Execute` 한 뒤 성공했을 때만 `w.Write` 한다. main.go 의 `renderHTML` 이 그 모양이다.

**4. 이메일·설정 파일·코드 생성은 text/template.** `go generate` 를 쓰는 도구, Kubernetes 의 Helm 같은 프로젝트가 text/template 계열 문법을 쓴다. HTML 이 아니면 이스케이프가 오히려 방해다.

## 흔한 실수

### 1. HTML 을 text/template 으로 만든다

```go
// 틀린 코드
package main

import (
	"os"
	"text/template"
)

func main() {
	t := template.Must(template.New("c").Parse("<p>{{.}}</p>\n"))
	t.Execute(os.Stdout, "<script>alert(1)</script>")
}
```

컴파일도 되고 오류도 없다. 하지만 출력은 `<p><script>alert(1)</script></p>` 그대로이고, 이 문자열이 브라우저로 가면 스크립트가 실행된다. text/template 은 "텍스트는 그냥 텍스트"라고 보기 때문에 아무것도 바꾸지 않는다. import 한 줄이 보안 구멍이 되는 점이 무섭다. 고치는 방법은 import 경로를 바꾸는 것이다.

```go
package main

import (
	"html/template"
	"os"
)

func main() {
	t := template.Must(template.New("c").Parse("<p>{{.}}</p>\n"))
	if err := t.Execute(os.Stdout, "<script>alert(1)</script>"); err != nil {
		panic(err)
	}
}
```

### 2. 사용자 입력을 template.HTML 로 감싼다

```go
// 틀린 코드
package main

import (
	"html/template"
	"os"
)

func main() {
	comment := "<script>alert(1)</script>"
	t := template.Must(template.New("c").Parse("<p>{{.}}</p>\n"))
	t.Execute(os.Stdout, template.HTML(comment))
}
```

"이스케이프가 되어서 `<b>` 가 안 먹는다"는 불만 때문에 `template.HTML(...)` 로 감싸는 경우가 많다. 이 타입은 "이 문자열은 내가 안전하다고 보증한다"는 선언이라 엔진이 이스케이프를 건너뛴다. 출력은 위 1번과 똑같이 원문 스크립트가 나간다. `template.JS`, `template.URL`, `template.HTMLAttr` 도 마찬가지다. 고치는 방법은 사용자 입력은 그냥 `string` 으로 넘기는 것이다. 정말 서식이 필요하면 신뢰할 수 있는 sanitizer 라이브러리로 허용 태그만 남긴 결과에만 `template.HTML` 을 쓴다. 코드 리뷰에서는 `template.HTML(` 이 보이면 출처를 반드시 묻자.

```go
package main

import (
	"html/template"
	"os"
)

func main() {
	comment := "<script>alert(1)</script>"
	t := template.Must(template.New("c").Parse("<p>{{.}}</p>\n"))
	if err := t.Execute(os.Stdout, comment); err != nil {
		panic(err)
	}
}
```

### 3. 소문자 필드로 접근한다

```go
// 틀린 코드
package main

import (
	"os"
	"text/template"
)

type User struct{ name string }

func main() {
	t := template.Must(template.New("u").Parse("{{.name}}\n"))
	if err := t.Execute(os.Stdout, User{name: "kim"}); err != nil {
		panic(err)
	}
}
```

`Execute` 가 오류를 돌려주고, 메시지에 `name is an unexported field of struct type` 와 비슷한 문구가 들어 있다. 템플릿은 reflect 로 필드를 읽는데, 다른 패키지(템플릿 엔진)는 소문자 필드를 읽을 수 없다. Go 의 공개 규칙이 템플릿에도 그대로 적용되는 것이다. 필드를 대문자로 바꾸고 `{{.Name}}` 로 쓴다.

```go
package main

import (
	"os"
	"text/template"
)

type User struct{ Name string }

func main() {
	t := template.Must(template.New("u").Parse("{{.Name}}\n"))
	if err := t.Execute(os.Stdout, User{Name: "kim"}); err != nil {
		panic(err)
	}
}
```

### 4. Execute 오류를 무시하고 ResponseWriter 에 바로 쓴다

```go
// 틀린 코드
package main

import (
	"html/template"
	"net/http"
)

var tpl = template.Must(template.New("p").Parse("<h1>{{.Title}}</h1>{{.Missing.Field}}"))

func handler(w http.ResponseWriter, r *http.Request) {
	tpl.Execute(w, map[string]any{"Title": "hi"})
}

func main() { http.HandleFunc("/", handler) }
```

실행 도중에 오류가 나면 앞부분(`<h1>hi</h1>`)은 이미 네트워크로 나갔고 상태 코드는 200 으로 확정된 뒤다. 사용자는 깨진 페이지를 보고, 서버 로그에는 아무것도 없다. 버퍼에 먼저 렌더링하고 성공했을 때만 보내야 오류 시 500 을 돌려줄 수 있다.

```go
package main

import (
	"bytes"
	"html/template"
	"net/http"
)

var tpl = template.Must(template.New("p").Parse("<h1>{{.Title}}</h1>"))

func handler(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, map[string]any{"Title": "hi"}); err != nil {
		http.Error(w, "내부 오류", http.StatusInternalServerError)
		return
	}
	w.Write(buf.Bytes())
}

func main() { http.HandleFunc("/", handler) }
```

### 5. Funcs 를 Parse 뒤에 부른다

```go
// 틀린 코드
package main

import (
	"strings"
	"text/template"
)

func main() {
	t := template.Must(template.New("f").Parse("{{.|upper}}"))
	t.Funcs(template.FuncMap{"upper": strings.ToUpper})
}
```

`Must` 가 panic 하고 메시지에 `function "upper" not defined` 가 나온다. 파싱할 때 함수 이름을 확인하기 때문에 함수 등록이 먼저여야 한다. `template.New("f").Funcs(...).Parse(...)` 순서로 쓴다. main.go 의 `renderUpper` 가 정확히 이 모양이다.

## 주의할 점

- **없는 키는 조용히 넘어간다.** `map[string]any` 에서 키가 없으면 오류 없이 `<no value>` 가 찍힌다. 오타를 잡으려면 `Option("missingkey=error")` 를 쓰자. 구조체의 없는 필드는 반대로 실행 시 오류가 난다.
- **html/template 은 HTML 주석을 지운다.** 템플릿에 쓴 `<!-- 메모 -->` 는 출력에서 사라진다. 조건부 주석 같은 것에 의존하면 안 된다.
- **문맥을 깨는 템플릿은 오류가 난다.** 속성 따옴표를 열고 닫지 않거나 `<script>` 안에 템플릿 액션을 이상한 곳에 두면 엔진이 문맥을 확정하지 못해 `Execute` 단계에서 오류를 낸다. 파싱 때가 아니라 첫 실행 때 이스케이프 분석이 일어나므로, 테스트에서 한 번씩 실행해 두는 것이 좋다.
- **`href` 의 `#ZgotmplZ`.** 위험하다고 판단한 URL 은 `#ZgotmplZ` 라는 표식으로 바뀐다. 화면에 이 문자열이 보이면 엔진이 값을 차단했다는 신호다. 그 값이 정말 안전하다면 `template.URL` 을 쓰되 출처를 검증한 뒤에 쓰자.
- **요청마다 Parse 하지 않는다.** 파일 읽기와 파싱 비용이 반복된다. 패키지 초기화 시점에 한 번 만들고, 이후 `Execute` 는 여러 고루틴에서 동시에 불러도 안전하다.
- **다른 언어 습관.** Jinja2 처럼 템플릿 안에서 임의의 표현식을 쓰거나 `a + b` 를 하려 해도 안 된다. 비교는 `eq .A 1`, `lt`, `and`, `or` 같은 **함수 호출 형태**(전위 표기)다. 필요한 계산은 Go 코드에서 미리 해서 넘기자.
- **`{{.}}` 는 템플릿마다 다른 값.** `range` 나 `with` 안에서는 점이 바뀐다. 바깥 값이 필요하면 `$` (루트 데이터) 를 쓴다.

## 코드로 확인하기

`go run .` 의 출력은 세 덩어리다.

1. **문법**: `range` 는 항목이 있으면 `0=사과 1=배` 처럼 인덱스와 값을 찍고, 비어 있으면 else 의 `(없음)` 을 찍는다. `with` 는 빈 문자열이면 else 로 간다. 없는 키는 기본 설정에서 `<no value>` 를 찍지만, `missingkey=error` 를 켜면 오류로 바뀐다.
2. **실수 vs 고침**: text/template 버전의 `<script>` 는 한 글자도 안 바뀌고, html/template 버전은 `<`, `>` 가 `&lt;`, `&gt;` 로 바뀐다. 세 번째 줄(`template.HTML` 로 감싼 버전)이 첫 번째와 똑같이 위험한 출력이 나온다는 점이 핵심이다. **엔진은 막으려 했는데 개발자가 문을 열어 준 것**이다.
3. **문맥별 이스케이프**: 같은 `{{.}}` 인데 본문은 HTML 엔티티, 속성값은 따옴표까지 엔티티, `href` 의 `javascript:` 는 `#ZgotmplZ`, 쿼리는 퍼센트 인코딩, `<script>` 안은 JS 문자열 리터럴로 바뀐다. 정확한 문자열은 직접 돌려서 눈으로 확인해 보자.

`main_test.go` 는 `range`/`with`/`FuncMap`/`missingkey` 의 정상 동작을 테이블 주도로 검증하고, html/template 이 본문을 정확히 이스케이프하는지, 어떤 문맥에서도 원문 스크립트가 남지 않는지, `javascript:` 스킴이 차단되는지 확인한다. 실수 버전의 출력은 테스트가 아니라 실행 결과로만 보여 준다.

## 연습 문제

1. `Page` 의 `Items` 를 `<li>` 목록으로 렌더링하는 html/template 을 만들고, 항목에 `<b>` 를 넣어 이스케이프되는지 확인하라. (힌트: `<ul>{{range .Items}}<li>{{.}}</li>{{end}}</ul>`)
2. `Funcs` 로 가격을 `1,234원` 형태로 바꾸는 함수를 등록해 파이프라인으로 써 보라. (힌트: 정수를 문자열로 바꾼 뒤 뒤에서부터 세 자리마다 쉼표를 넣는다)
3. `{{define}}` 으로 `header`, `footer` 를 만들고 `embed` 와 `ParseFS` 로 파일에서 읽어 `httptest` 서버로 응답 본문을 검사하는 테스트를 써 보라. (힌트: `httptest.NewRecorder` 와 `strings.Contains`)

## 더 읽기

- https://pkg.go.dev/html/template : 문맥별 이스케이프 규칙과 `template.HTML` 같은 타입 설명
- https://pkg.go.dev/text/template : 템플릿 문법 전체(액션, 파이프라인, 함수 목록)
- https://go.dev/blog/ : Go 블로그에서 template 과 보안 관련 글을 검색해 보자
- https://owasp.org/www-community/attacks/xss/ : XSS 공격이 어떤 원리로 일어나는지