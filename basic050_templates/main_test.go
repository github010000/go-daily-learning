package main

import (
	"strings"
	"testing"
)

// range/else 의 기본 동작을 검증한다. 빈 슬라이스에서 else 로 가는지는 초심자가 자주 놓치는 부분이다.
func TestRenderList(t *testing.T) {
	tests := []struct {
		name string
		page Page
		want string
	}{
		{"항목 있음", Page{"T", []string{"a", "b"}}, "T: 0=a 1=b"},
		{"항목 없음", Page{"T", nil}, "T: (없음)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderList(tc.page)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// with 는 값이 비어 있으면 else 로 가고, FuncMap 파이프라인이 동작하는지 검증한다.
func TestWithAndFuncs(t *testing.T) {
	if got, _ := renderGreeting("철수"); got != "안녕 철수" {
		t.Errorf("with 값 있음: %q", got)
	}
	if got, _ := renderGreeting(""); got != "이름 없음" {
		t.Errorf("with 빈 값: %q", got)
	}
	if got, err := renderUpper("go"); err != nil || got != "GO" {
		t.Errorf("upper: %q, %v", got, err)
	}
}

// missingkey=error 가 오타 난 키를 오류로 돌려주는지, 키가 있으면 정상 출력하는지 검증한다.
func TestStrict(t *testing.T) {
	if _, err := renderStrict(map[string]any{}); err == nil {
		t.Error("없는 키인데 오류가 없다")
	}
	got, err := renderStrict(map[string]any{"name": "ok"})
	if err != nil || got != "ok" {
		t.Errorf("got %q, %v", got, err)
	}
}

// html/template 이 본문의 스크립트를 문자 그대로 이스케이프하는지 검증한다.
func TestHTMLEscapesBody(t *testing.T) {
	got := commentWithHTMLTemplate(`<script>alert(1)</script>`)
	want := `<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// 어떤 문맥에 넣어도 스크립트 태그가 원문 그대로 살아남지 않는지 검증한다.
func TestContextsNeverLeakRawScript(t *testing.T) {
	for _, c := range contextCases() {
		t.Run(c.Name, func(t *testing.T) {
			out, err := renderHTML(c.Tpl, c.Payload)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out, "<script>alert(1)") {
				t.Errorf("원문 스크립트가 남았다: %q", out)
			}
		})
	}
}

// href 에 javascript: 스킴이 들어오면 안전하지 않은 값으로 치환되는지 검증한다.
func TestHrefBlocksJavascriptScheme(t *testing.T) {
	out, err := renderHTML(`<a href="{{.}}">x</a>`, "javascript:alert(1)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ZgotmplZ") {
		t.Errorf("차단 표식이 없다: %q", out)
	}
	if strings.Contains(out, "javascript:") {
		t.Errorf("javascript: 가 남았다: %q", out)
	}
}