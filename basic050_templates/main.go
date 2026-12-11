package main

import (
	"bytes"
	"fmt"
	htmpl "html/template"
	"strings"
	ttmpl "text/template"
)

// Page 는 목록 템플릿에 넘기는 데이터다.
// 템플릿에서 접근하려면 필드 이름이 대문자(exported)로 시작해야 한다.
type Page struct {
	Title string
	Items []string
}

const (
	listTpl    = `{{.Title}}:{{range $i, $x := .Items}} {{$i}}={{$x}}{{else}} (없음){{end}}`
	greetTpl   = `{{with .}}안녕 {{.}}{{else}}이름 없음{{end}}`
	commentTpl = `<p>{{.}}</p>`
)

// renderText 는 text/template 으로 렌더링한다.
// 곧바로 writer 에 쓰지 않고 버퍼에 모으는 이유: 실행 도중 오류가 나면
// 이미 내보낸 절반짜리 출력을 되돌릴 수 없기 때문이다.
func renderText(src string, data any) (string, error) {
	t, err := ttmpl.New("t").Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// renderHTML 은 html/template 으로 렌더링한다. API 는 같지만 출력 위치(문맥)에 맞게 이스케이프한다.
func renderHTML(src string, data any) (string, error) {
	t, err := htmpl.New("h").Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func renderList(p Page) (string, error)     { return renderText(listTpl, p) }
func renderGreeting(n string) (string, error) { return renderText(greetTpl, n) }

// renderUpper 는 FuncMap 으로 함수를 등록해 파이프라인에서 쓴다.
// Funcs 는 반드시 Parse 보다 먼저 불러야 한다. 파싱 시점에 함수 이름을 검사하기 때문이다.
func renderUpper(name string) (string, error) {
	t, err := ttmpl.New("f").
		Funcs(ttmpl.FuncMap{"upper": strings.ToUpper}).
		Parse(`{{.Name | upper}}`)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{"Name": name})
	return buf.String(), err
}

// renderStrict 는 없는 키를 오류로 만든다. 기본 동작은 "<no value>" 를 조용히 찍는 것이라 오타를 놓치기 쉽다.
func renderStrict(data map[string]any) (string, error) {
	t, err := ttmpl.New("s").Option("missingkey=error").Parse(`{{.name}}`)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, data)
	return buf.String(), err
}

// 실수 버전: HTML 을 text/template 으로 만든다. 사용자 입력이 그대로 나간다.
func commentWithTextTemplate(comment string) string {
	out, err := renderText(commentTpl, comment)
	if err != nil {
		return "오류: " + err.Error()
	}
	return out
}

// 고친 버전: 같은 템플릿을 html/template 으로 렌더링한다.
func commentWithHTMLTemplate(comment string) string {
	out, err := renderHTML(commentTpl, comment)
	if err != nil {
		return "오류: " + err.Error()
	}
	return out
}

// 실수 버전 2: 사용자 입력을 template.HTML 로 감싸면 "안전하다고 내가 보증" 한 셈이라 이스케이프가 꺼진다.
func commentTrusted(comment string) string {
	out, err := renderHTML(commentTpl, htmpl.HTML(comment))
	if err != nil {
		return "오류: " + err.Error()
	}
	return out
}

type ctxCase struct{ Name, Tpl, Payload string }

// contextCases 는 같은 {{.}} 가 놓인 위치에 따라 다르게 이스케이프되는 것을 보이기 위한 목록이다.
func contextCases() []ctxCase {
	return []ctxCase{
		{"HTML 본문", `<p>{{.}}</p>`, `<script>alert(1)</script>`},
		{"속성값", `<input value="{{.}}">`, `"><script>alert(1)</script>`},
		{"href", `<a href="{{.}}">go</a>`, `javascript:alert(1)`},
		{"쿼리", `<a href="/s?q={{.}}">go</a>`, `a b&c=<script>alert(1)</script>`},
		{"JS", `<script>var v = {{.}};</script>`, `</script><script>alert(1)</script>`},
	}
}

func renderContexts() []string {
	var lines []string
	for _, c := range contextCases() {
		out, err := renderHTML(c.Tpl, c.Payload)
		if err != nil {
			out = "오류: " + err.Error()
		}
		lines = append(lines, c.Name+" => "+out)
	}
	return lines
}

func main() {
	fmt.Println("== 1. text/template 문법 ==")
	for _, p := range []Page{{"과일", []string{"사과", "배"}}, {"빈 목록", nil}} {
		out, _ := renderList(p)
		fmt.Println("range:", out)
	}
	for _, n := range []string{"철수", ""} {
		out, _ := renderGreeting(n)
		fmt.Printf("with(%q): %s\n", n, out)
	}
	up, _ := renderUpper("gopher")
	fmt.Println("파이프라인 + FuncMap:", up)

	loose, _ := renderText(`{{.name}}`, map[string]any{})
	fmt.Println("기본 설정에서 없는 키:", loose)
	_, err := renderStrict(map[string]any{})
	fmt.Println("missingkey=error:", err)

	fmt.Println("\n== 2. 실수 버전 vs 고친 버전 ==")
	evil := `<script>alert(1)</script>`
	fmt.Println("실수 버전 (text/template):", commentWithTextTemplate(evil))
	fmt.Println("고친 버전 (html/template):", commentWithHTMLTemplate(evil))
	fmt.Println("실수 버전 2 (template.HTML 로 감쌈):", commentTrusted(evil))

	fmt.Println("\n== 3. 문맥별 이스케이프 ==")
	for _, line := range renderContexts() {
		fmt.Println(line)
	}
}