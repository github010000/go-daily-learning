package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ---- 도메인 ----

var (
	ErrInvalidEmail = errors.New("이메일 형식이 올바르지 않음")
	ErrDuplicate    = errors.New("이미 가입된 이메일")
	ErrMailFailed   = errors.New("환영 메일 발송 실패")
)

type User struct {
	Email     string
	CreatedAt time.Time
}

// 인터페이스는 "쓰는 쪽"(SignupService)에 두고, 필요한 메서드만 담습니다.
// 그래야 fake 를 만들 때 구현할 메서드가 한두 개로 끝납니다.
type Clock interface{ Now() time.Time }

type Mailer interface {
	Send(to, subject string) error
}

type UserStore interface {
	Save(u User) error
	Exists(email string) bool
}

// ---- 서비스: 의존성은 생성자로만 받는다 ----

type SignupService struct {
	store  UserStore
	mailer Mailer
	clock  Clock
}

// 생성자가 곧 "조립 지점"입니다. 프레임워크 없이도 인자 세 개면 충분합니다.
func NewSignupService(store UserStore, mailer Mailer, clock Clock) *SignupService {
	return &SignupService{store: store, mailer: mailer, clock: clock}
}

func (s *SignupService) Signup(email string) error {
	if !strings.Contains(email, "@") {
		return ErrInvalidEmail
	}
	if s.store.Exists(email) {
		return ErrDuplicate
	}
	if err := s.store.Save(User{Email: email, CreatedAt: s.clock.Now()}); err != nil {
		return fmt.Errorf("저장 실패: %w", err)
	}
	// 메일이 실패해도 가입 자체는 유지합니다. 에러는 호출자가 구분할 수 있게 감쌉니다.
	if err := s.mailer.Send(email, "가입을 환영합니다"); err != nil {
		return fmt.Errorf("%w: %v", ErrMailFailed, err)
	}
	return nil
}

// ---- 진짜 구현(운영용) ----

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// 진짜 SMTP 대신 카운터만 올립니다. "진짜 메일이 몇 번 나갔나"를 눈으로 보기 위함입니다.
var realSendCount int

type smtpMailer struct{}

func (smtpMailer) Send(to, subject string) error {
	realSendCount++
	return nil
}

// ---- 테스트 대역(fake) ----

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

type memStore struct {
	users   map[string]User
	saveErr error // 저장 실패 상황을 흉내 내기 위한 스위치
}

func newMemStore() *memStore { return &memStore{users: map[string]User{}} }

func (m *memStore) Save(u User) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.users[u.Email] = u
	return nil
}

func (m *memStore) Exists(email string) bool {
	_, ok := m.users[email]
	return ok
}

// spyMailer 는 호출을 기록하고, 원하면 에러를 돌려줍니다.
type spyMailer struct {
	sent []string
	err  error
}

func (s *spyMailer) Send(to, subject string) error {
	if s.err != nil {
		return s.err
	}
	s.sent = append(s.sent, to+": "+subject)
	return nil
}

var fixedTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// ---- 실수한 버전: 서비스가 안에서 직접 의존성을 만든다 ----

type BadSignupService struct{ store *memStore }

func (b *BadSignupService) Signup(email string) error {
	if !strings.Contains(email, "@") {
		return ErrInvalidEmail
	}
	// time.Now() 를 직접 부르니 시각을 고정할 수 없습니다.
	if err := b.store.Save(User{Email: email, CreatedAt: time.Now()}); err != nil {
		return err
	}
	// 메일러를 안에서 만드니 테스트에서도 진짜 발송이 일어납니다.
	m := smtpMailer{}
	return m.Send(email, "가입을 환영합니다")
}

// ---- 시연 함수들(테스트에서도 부릅니다) ----

// runFixed: fake 를 끼운 고친 버전. 가짜가 받은 메일 수, 진짜 발송 수, 기록된 시각을 돌려줍니다.
func runFixed() (fakeSent int, realSends int, created string) {
	realSendCount = 0
	store := newMemStore()
	spy := &spyMailer{}
	svc := NewSignupService(store, spy, fixedClock{t: fixedTime})
	_ = svc.Signup("a@example.com")
	return len(spy.sent), realSendCount, store.users["a@example.com"].CreatedAt.Format("2006-01-02 15:04:05")
}

// runBad: 안에서 직접 만든 버전. 진짜 발송 카운터가 올라갑니다.
func runBad() int {
	realSendCount = 0
	svc := &BadSignupService{store: newMemStore()}
	_ = svc.Signup("a@example.com")
	return realSendCount
}

// runMailFailure: 메일 서버가 죽은 상황을 fake 로 재현합니다. 진짜로는 만들기 어려운 상황입니다.
func runMailFailure() (isMailErr bool, saved bool) {
	store := newMemStore()
	spy := &spyMailer{err: errors.New("smtp 서버 다운")}
	svc := NewSignupService(store, spy, fixedClock{t: fixedTime})
	err := svc.Signup("b@example.com")
	return errors.Is(err, ErrMailFailed), store.Exists("b@example.com")
}

// typedNilCheck: nil 포인터를 인터페이스에 담으면 인터페이스는 nil 이 아닙니다.
func typedNilCheck() (typed bool, plain bool) {
	var p *spyMailer
	var typedIface Mailer = p
	var plainIface Mailer
	return typedIface == nil, plainIface == nil
}

// buildApp: 운영용 조립 지점. 진짜 구현을 한곳에서만 고릅니다.
func buildApp() *SignupService {
	return NewSignupService(newMemStore(), smtpMailer{}, realClock{})
}

func main() {
	sent, real, created := runFixed()
	fmt.Println("고친 버전: fake 가 받은 메일 수 =", sent, "/ 진짜 발송 카운터 =", real)
	fmt.Println("고친 버전: 고정 시계로 기록된 가입 시각 =", created)
	fmt.Println("실수 버전: 진짜 발송 카운터 =", runBad(), "(테스트 중에 진짜 메일이 나감)")

	isMailErr, saved := runMailFailure()
	fmt.Println("메일 장애 재현: ErrMailFailed 인가 =", isMailErr, "/ 가입은 저장됨 =", saved)

	typed, plain := typedNilCheck()
	fmt.Println("nil 포인터를 담은 인터페이스 == nil ?", typed, "/ 아무것도 안 담은 인터페이스 == nil ?", plain)

	realSendCount = 0
	err := buildApp().Signup("c@example.com")
	fmt.Println("조립 지점에서 만든 진짜 서비스 가입 결과:", err, "/ 진짜 발송 카운터 =", realSendCount)
}