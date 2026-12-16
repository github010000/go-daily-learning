package main

import (
	"errors"
	"testing"
)

var errDisk = errors.New("disk full")

// 테이블 주도 테스트: 가입의 모든 분기(정상, 형식 오류, 중복, 메일 실패, 저장 실패)를
// fake 만으로 검증합니다. 진짜 DB 나 SMTP 없이도 모든 분기를 재현할 수 있다는 것이 DI 의 이득입니다.
func TestSignupTable(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		existing  bool
		mailErr   error
		saveErr   error
		wantErr   error
		wantSent  int
		wantSaved bool
	}{
		{name: "정상 가입", email: "a@x.com", wantSent: 1, wantSaved: true},
		{name: "형식 오류", email: "abc", wantErr: ErrInvalidEmail},
		{name: "중복 가입", email: "a@x.com", existing: true, wantErr: ErrDuplicate, wantSaved: true},
		{name: "메일 실패", email: "a@x.com", mailErr: errors.New("smtp down"), wantErr: ErrMailFailed, wantSaved: true},
		{name: "저장 실패", email: "a@x.com", saveErr: errDisk, wantErr: errDisk},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			store.saveErr = tc.saveErr
			if tc.existing {
				store.users[tc.email] = User{Email: tc.email}
			}
			spy := &spyMailer{err: tc.mailErr}
			svc := NewSignupService(store, spy, fixedClock{t: fixedTime})

			err := svc.Signup(tc.email)

			if tc.wantErr == nil && err != nil {
				t.Fatalf("에러가 없어야 하는데: %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("에러 = %v, want %v", err, tc.wantErr)
			}
			if len(spy.sent) != tc.wantSent {
				t.Errorf("보낸 메일 수 = %d, want %d", len(spy.sent), tc.wantSent)
			}
			if got := store.Exists(tc.email); got != tc.wantSaved {
				t.Errorf("저장 여부 = %v, want %v", got, tc.wantSaved)
			}
		})
	}
}

// 주입한 시계가 실제로 쓰이는지 확인합니다.
// time.Now() 를 직접 부르면 이 단정은 쓸 수 없습니다. 시각을 고정할 수 있다는 것이 Clock 주입의 목적입니다.
func TestSignupUsesInjectedClock(t *testing.T) {
	store := newMemStore()
	svc := NewSignupService(store, &spyMailer{}, fixedClock{t: fixedTime})
	if err := svc.Signup("a@x.com"); err != nil {
		t.Fatal(err)
	}
	if got := store.users["a@x.com"].CreatedAt; !got.Equal(fixedTime) {
		t.Errorf("CreatedAt = %v, want %v", got, fixedTime)
	}
}

// 고친 버전은 fake 에만 기록되고 진짜 발송 카운터는 건드리지 않아야 합니다.
func TestRunFixedDoesNotTouchRealMailer(t *testing.T) {
	sent, real, created := runFixed()
	if sent != 1 {
		t.Errorf("fake 가 받은 메일 수 = %d, want 1", sent)
	}
	if real != 0 {
		t.Errorf("진짜 발송 수 = %d, want 0", real)
	}
	if created != "2026-01-02 03:04:05" {
		t.Errorf("created = %q", created)
	}
}

// 메일 장애 상황에서 가입은 저장되고 에러는 ErrMailFailed 로 구분되어야 합니다.
func TestRunMailFailure(t *testing.T) {
	isMailErr, saved := runMailFailure()
	if !isMailErr || !saved {
		t.Errorf("isMailErr=%v saved=%v, 둘 다 true 여야 함", isMailErr, saved)
	}
}

// typed nil 함정이 실제로 존재함을 고정해 둡니다. 언어 규칙이라 값이 바뀌지 않습니다.
func TestTypedNilCheck(t *testing.T) {
	typed, plain := typedNilCheck()
	if typed {
		t.Error("nil 포인터를 담은 인터페이스는 nil 이 아니어야 함")
	}
	if !plain {
		t.Error("아무것도 안 담은 인터페이스는 nil 이어야 함")
	}
}