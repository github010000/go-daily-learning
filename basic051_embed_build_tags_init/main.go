package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"
)

// ── 1. embed ────────────────────────────────────────────────
// 별도 파일 없이도 실행되도록 이 소스 파일(main.go) 자신을 임베드한다.
// 실무에서는 templates/index.html 같은 별도 파일을 가리킨다.
// //go:embed 지시어는 var 바로 위 줄에 붙어 있어야 하고,
// 함수 안의 지역 변수에는 쓸 수 없다. 반드시 패키지 수준 변수여야 한다.

//go:embed main.go
var srcString string

//go:embed main.go
var srcBytes []byte

//go:embed main.go
var srcFS embed.FS

// ── 2. init 실행 순서 추적 ──────────────────────────────────
// 초기화가 어떤 순서로 일어나는지 눈으로 보려고 기록을 남긴다.
var initLog []string

func record(s string) int {
	initLog = append(initLog, s)
	return len(initLog)
}

// depA 는 depB 에 의존한다. 선언 순서는 depA 가 앞이지만,
// Go 는 의존 관계를 분석해 depB 를 먼저 초기화한다.
var depA = makeA()
var depB = makeB()

func makeA() int { record("패키지 변수 depA (depB 이후)"); return depB + 1 }
func makeB() int { record("패키지 변수 depB"); return 10 }

var _ = record("패키지 변수 _ (선언 순서대로)")

// init 은 한 파일에 여러 개 둘 수 있고, 나온 순서대로 실행된다.
// 모든 패키지 변수 초기화가 끝난 뒤에야 시작된다.
func init() { record("init #1") }

// 실수 버전의 재료: 시작 시점에 환경 변수를 읽어 전역에 박아 둔다.
var modeAtInit string

func init() {
	record("init #2 (환경 변수 읽음)")
	modeAtInit = os.Getenv("DEMO_MODE")
}

// loadMode 는 getenv 를 인자로 받으므로 테스트에서 가짜를 넣을 수 있다.
// init 에 숨기지 않고 호출하는 쪽이 시점을 정한다.
func loadMode(getenv func(string) string) string {
	if m := getenv("DEMO_MODE"); m != "" {
		return m
	}
	return "dev"
}

// ── 임베드 시연 함수 ────────────────────────────────────────
func countLines(s string) int { return strings.Count(s, "\n") }

func listEmbedded() ([]string, error) {
	entries, err := fs.ReadDir(srcFS, ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names, nil
}

// 실수 버전: 임베드된 []byte 를 그대로 내준다.
// 호출자가 수정하면 전역 원본이 바뀐다.
func rawBytes() []byte { return srcBytes }

// 고친 버전: 복사본을 내준다.
func safeBytes() []byte { return bytes.Clone(srcBytes) }

func demoMutation() (rawChanged, safeChanged bool) {
	orig := srcBytes[0]

	b := rawBytes()
	b[0] = 'X'
	rawChanged = srcBytes[0] == 'X'
	b[0] = orig // 시연 후 원상 복구

	c := safeBytes()
	c[0] = 'Y'
	safeChanged = srcBytes[0] == 'Y'
	return
}

func demoInit() {
	fmt.Println("== init 실행 순서 ==")
	for i, s := range initLog {
		fmt.Printf("%d. %s\n", i+1, s)
	}
	os.Setenv("DEMO_MODE", "prod")
	defer os.Unsetenv("DEMO_MODE")
	fmt.Println("실수 버전 (init 에서 읽은 값):", fmt.Sprintf("%q", modeAtInit))
	fmt.Println("고친 버전 (호출 시점에 읽은 값):", loadMode(os.Getenv))
}

func demoEmbed() {
	fmt.Println("== embed ==")
	fmt.Println("임베드한 소스 줄 수는 0 보다 큰가:", countLines(srcString) > 0)
	names, err := listEmbedded()
	fmt.Println("embed.FS 안의 파일:", names, "오류:", err)
	raw, safe := demoMutation()
	fmt.Println("실수 버전: 반환값을 고쳤더니 원본도 바뀜?", raw)
	fmt.Println("고친 버전: 복사본을 고쳤더니 원본도 바뀜?", safe)
	fmt.Println("현재 OS (빌드 태그 linux, darwin 등과 같은 값):", runtime.GOOS)
}

func main() {
	demoInit()
	demoEmbed()
}