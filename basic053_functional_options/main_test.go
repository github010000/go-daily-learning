package main

import (
	"testing"
	"time"
)

// 테이블 주도 테스트: 여러 옵션 조합이 기대한 필드 값과 오류를 만드는지 확인합니다.
// 기본값, 검증 실패, nil 옵션 무시를 한 번에 점검하려고 표로 묶었습니다.
func TestNewServer(t *testing.T) {
	tests := []struct {
		name        string
		addr        string
		opts        []Option
		wantErr     bool
		wantPort    int
		wantRetries int
	}{
		{"기본값", "h", nil, false, 8080, 3},
		{"포트 지정", "h", []Option{WithPort(9000)}, false, 9000, 3},
		{"재시도 0", "h", []Option{WithRetries(0)}, false, 8080, 0},
		{"잘못된 포트", "h", []Option{WithPort(0)}, true, 0, 0},
		{"음수 재시도", "h", []Option{WithRetries(-1)}, true, 0, 0},
		{"addr 없음", "", nil, true, 0, 0},
		{"nil 옵션 무시", "h", []Option{nil, WithPort(1234)}, false, 1234, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewServer(tc.addr, tc.opts...)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("오류를 기대했지만 nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("예상치 못한 오류: %v", err)
			}
			if s.port != tc.wantPort {
				t.Errorf("port = %d, 기대 %d", s.port, tc.wantPort)
			}
			if s.retries != tc.wantRetries {
				t.Errorf("retries = %d, 기대 %d", s.retries, tc.wantRetries)
			}
		})
	}
}

// 같은 옵션을 여러 번 주면 나중 것이 이긴다는 규칙을 고정합니다.
// 호출자가 기본 옵션 뒤에 덮어쓰기를 하는 용법이 이 규칙에 의존하기 때문입니다.
func TestOptionOrder(t *testing.T) {
	s, err := NewServer("h", WithPort(1), WithPort(2), WithTimeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if s.port != 2 {
		t.Errorf("port = %d, 기대 2", s.port)
	}
	if s.timeout != time.Second {
		t.Errorf("timeout = %v", s.timeout)
	}
}

// WithTags 가 슬라이스를 복사하는지 검증합니다.
// 복사하지 않으면 호출자의 이후 수정이 서버 설정에 새어 들어가기 때문입니다.
func TestWithTagsCopies(t *testing.T) {
	tags := []string{"a", "b"}
	s, err := NewServer("h", WithTags(tags...))
	if err != nil {
		t.Fatal(err)
	}
	tags[0] = "z"
	if s.tags[0] != "a" {
		t.Errorf("태그가 복사되지 않았습니다: %v", s.tags)
	}
}

// 구조체 방식 대비: 옵션 방식은 0 을 명시적으로 줄 수 있어야 합니다.
func TestExplicitZeroRetries(t *testing.T) {
	s, err := NewServer("h", WithRetries(0), WithTLS())
	if err != nil {
		t.Fatal(err)
	}
	if s.retries != 0 || !s.tls {
		t.Errorf("retries=%d tls=%t", s.retries, s.tls)
	}
}