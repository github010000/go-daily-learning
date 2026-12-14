package main

import (
	"fmt"
	"time"
)

// Server 는 설정이 여러 개인 객체의 예입니다.
// 필드를 소문자로 둔 이유: 외부 패키지가 구조체 리터럴로 직접 만들지 못하게 하고,
// 반드시 생성자(NewServer)와 옵션을 거치게 해서 기본값과 검증을 보장하기 위해서입니다.
type Server struct {
	addr    string
	port    int
	timeout time.Duration
	retries int
	tls     bool
	tags    []string
}

func (s *Server) String() string {
	return fmt.Sprintf("Server{addr=%s port=%d timeout=%v retries=%d tls=%t tags=%v}",
		s.addr, s.port, s.timeout, s.retries, s.tls, s.tags)
}

// Option 은 Server 를 고치는 함수입니다.
// error 를 돌려주게 만든 이유: 잘못된 값(음수 포트 등)을 조용히 삼키지 않고
// 생성 시점에 호출한 쪽에 알려 주기 위해서입니다.
type Option func(*Server) error

// WithPort 는 포트를 지정합니다.
func WithPort(p int) Option {
	return func(s *Server) error {
		if p < 1 || p > 65535 {
			return fmt.Errorf("잘못된 포트: %d", p)
		}
		s.port = p
		return nil
	}
}

// WithTimeout 은 타임아웃을 지정합니다.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) error {
		if d <= 0 {
			return fmt.Errorf("타임아웃은 양수여야 합니다: %v", d)
		}
		s.timeout = d
		return nil
	}
}

// WithRetries 는 재시도 횟수를 지정합니다. 0 도 "0번 재시도"라는 유효한 값입니다.
func WithRetries(n int) Option {
	return func(s *Server) error {
		if n < 0 {
			return fmt.Errorf("재시도 횟수는 0 이상이어야 합니다: %d", n)
		}
		s.retries = n
		return nil
	}
}

// WithTLS 는 인자가 없는 옵션이라도 반드시 Option 을 돌려주는 함수로 만듭니다.
// 그래야 모든 옵션이 WithXxx(...) 형태로 일관됩니다.
func WithTLS() Option {
	return func(s *Server) error {
		s.tls = true
		return nil
	}
}

// WithTags 는 태그를 복사해서 저장합니다.
// 왜 복사하나: 호출자가 나중에 자기 슬라이스를 바꿔도 서버 설정이 흔들리지 않게 하려고요.
func WithTags(tags ...string) Option {
	return func(s *Server) error {
		s.tags = append([]string(nil), tags...)
		return nil
	}
}

// WithTagsAliased 는 「실수 버전」입니다. 슬라이스를 복사하지 않고 그대로 보관합니다.
func WithTagsAliased(tags ...string) Option {
	return func(s *Server) error {
		s.tags = tags
		return nil
	}
}

// NewServer 는 필수값(addr)만 인자로 받고 나머지는 옵션으로 받습니다.
func NewServer(addr string, opts ...Option) (*Server, error) {
	if addr == "" {
		return nil, fmt.Errorf("addr 는 필수입니다")
	}
	// 기본값을 먼저 채우고 옵션이 덮어쓰게 합니다. 옵션이 하나도 없어도 쓸 만한 객체가 나옵니다.
	s := &Server{addr: addr, port: 8080, timeout: 30 * time.Second, retries: 3}
	for _, opt := range opts {
		if opt == nil {
			continue // nil 옵션을 호출하면 panic 이라 건너뜁니다
		}
		if err := opt(s); err != nil {
			return nil, fmt.Errorf("옵션 적용 실패: %w", err)
		}
	}
	return s, nil
}

// Config 는 비교용 구조체 방식입니다.
type Config struct {
	Port    int
	Timeout time.Duration
	Retries int
}

// NewServerFromConfig 는 「제로값이면 기본값」 규칙을 씁니다. 이 규칙이 함정입니다.
func NewServerFromConfig(addr string, cfg Config) *Server {
	s := &Server{addr: addr, port: 8080, timeout: 30 * time.Second, retries: 3}
	if cfg.Port != 0 {
		s.port = cfg.Port
	}
	if cfg.Timeout != 0 {
		s.timeout = cfg.Timeout
	}
	if cfg.Retries != 0 {
		s.retries = cfg.Retries
	}
	return s
}

func demoZeroValue() {
	fmt.Println("== 1. 구조체 설정의 제로값 문제 ==")
	bad := NewServerFromConfig("localhost", Config{Retries: 0})
	fmt.Println("실수 버전(구조체): 재시도 0 을 원했지만 retries =", bad.retries)

	good, err := NewServer("localhost", WithRetries(0))
	if err != nil {
		fmt.Println("예상치 못한 오류:", err)
		return
	}
	fmt.Println("고친 버전(옵션): 재시도 0 을 원했고 retries =", good.retries)
}

func demoAliasing() {
	fmt.Println("== 2. 슬라이스 옵션과 별칭 문제 ==")
	list := []string{"a", "b"}
	bad, _ := NewServer("h", WithTagsAliased(list...))
	list[0] = "바뀜"
	fmt.Println("실수 버전: 호출자가 고친 뒤 서버 태그 =", bad.tags)

	list2 := []string{"a", "b"}
	good, _ := NewServer("h", WithTags(list2...))
	list2[0] = "바뀜"
	fmt.Println("고친 버전: 호출자가 고친 뒤 서버 태그 =", good.tags)
}

func demoBasic() {
	fmt.Println("== 3. 기본 사용과 검증 ==")
	s, err := NewServer("example.com", WithPort(9090), WithTLS(), WithTimeout(5*time.Second))
	fmt.Println("옵션 적용:", s, err)

	d, _ := NewServer("example.com")
	fmt.Println("옵션 없음(기본값):", d)

	_, err = NewServer("example.com", WithPort(70000))
	fmt.Println("잘못된 포트:", err)
}

func main() {
	demoBasic()
	demoZeroValue()
	demoAliasing()
}