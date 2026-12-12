package main

import (
	"strings"
	"testing"
)

func indexOf(xs []string, prefix string) int {
	for i, s := range xs {
		if strings.HasPrefix(s, prefix) {
			return i
		}
	}
	return -1
}

// loadMode 가 환경 변수 값이 있으면 그것을, 없으면 기본값 dev 를 주는지 본다.
// getenv 를 인자로 받는 설계 덕에 진짜 환경 변수를 건드리지 않고 테스트할 수 있다.
func TestLoadMode(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"비어 있으면 기본값", map[string]string{}, "dev"},
		{"값이 있으면 그 값", map[string]string{"DEMO_MODE": "prod"}, "prod"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := loadMode(func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// 초기화 순서 규칙을 검증한다: 의존 변수 -> 의존하는 변수 -> 나머지 변수 -> init 순서.
// 테스트 시작 전에 이미 초기화가 끝났으므로 initLog 를 바로 볼 수 있다.
func TestInitOrder(t *testing.T) {
	order := []string{
		"패키지 변수 depB",
		"패키지 변수 depA",
		"패키지 변수 _",
		"init #1",
		"init #2",
	}
	prev := -1
	for _, p := range order {
		i := indexOf(initLog, p)
		if i < 0 {
			t.Fatalf("%q 기록이 없음: %v", p, initLog)
		}
		if i <= prev {
			t.Fatalf("%q 의 순서가 잘못됨: %v", p, initLog)
		}
		prev = i
	}
	if depA != depB+1 {
		t.Fatalf("depA=%d depB=%d", depA, depB)
	}
}

// 임베드된 string, []byte, FS 가 모두 같은 내용인지 확인한다.
func TestEmbeddedContents(t *testing.T) {
	if !strings.HasPrefix(srcString, "package main") {
		t.Fatal("임베드된 소스가 package main 으로 시작하지 않음")
	}
	if string(srcBytes) != srcString {
		t.Fatal("string 과 []byte 내용이 다름")
	}
	data, err := srcFS.ReadFile("main.go")
	if err != nil || string(data) != srcString {
		t.Fatalf("FS 에서 읽은 내용이 다름: %v", err)
	}
	names, err := listEmbedded()
	if err != nil || len(names) != 1 || names[0] != "main.go" {
		t.Fatalf("names=%v err=%v", names, err)
	}
}

// 고친 버전 safeBytes 가 복사본을 주는지 본다. 복사본을 바꿔도 원본은 그대로여야 한다.
func TestSafeBytesIsCopy(t *testing.T) {
	orig := srcBytes[0]
	c := safeBytes()
	c[0] = '#'
	if srcBytes[0] != orig {
		t.Fatal("복사본 수정이 원본에 영향을 줌")
	}
}