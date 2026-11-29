package main

import (
	"fmt"
	"sync"
	"testing"
)

// 동시에 몇 개의 고루틴이 불러도 OnceValue 의 초기화 함수는 정확히 1번만 실행되어야 한다.
// 테이블 주도로 고루틴 수를 바꿔 가며 확인한다. -race 로도 통과해야 한다.
func TestCountedInitRunsOnce(t *testing.T) {
	tests := []struct {
		name string
		n    int
	}{
		{"하나", 1},
		{"열 개", 10},
		{"백 개", 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls, val := countedInit(tc.n)
			if calls != 1 {
				t.Errorf("초기화 횟수 = %d, want 1", calls)
			}
			if val != "설정 로드 완료" {
				t.Errorf("값 = %q", val)
			}
		})
	}
}

// Once.Do 안에서 panic 이 나도 "실행됨"으로 기록되어 함수가 다시 실행되지 않음을 확인한다.
func TestOncePanicCountsAsDone(t *testing.T) {
	if got := oncePanicDemo(); got != 1 {
		t.Errorf("실행 횟수 = %d, want 1", got)
	}
}

// 고친 버전(Lazy)은 실패 후 재시도하고, 성공한 뒤에는 값을 기억해 더 이상 시도하지 않아야 한다.
func TestRetryLazy(t *testing.T) {
	tests := []struct {
		name         string
		calls, fails int
		wantAttempts int
		wantVal      string
		wantErr      bool
	}{
		{"실패 없음", 3, 0, 1, "준비됨", false},
		{"한 번 실패 후 성공", 3, 1, 2, "준비됨", false},
		{"계속 실패", 2, 5, 2, "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			att, val, err := retryLazy(tc.calls, tc.fails)
			if att != tc.wantAttempts || val != tc.wantVal || (err != nil) != tc.wantErr {
				t.Errorf("got (%d, %q, %v)", att, val, err)
			}
		})
	}
}

// 여러 고루틴이 같은 Pool 을 써도 각자 올바른 결과를 얻어야 한다.
// Reset 덕분에 이전 사용자의 내용이 섞이지 않음을 검증한다.
func TestRenderConcurrent(t *testing.T) {
	p := newBufferPool()
	const n = 50
	got := make([]string, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = render(p, fmt.Sprint("user", i))
		}()
	}
	wg.Wait()
	for i := range n {
		want := fmt.Sprint("안녕, user", i)
		if got[i] != want {
			t.Errorf("got[%d] = %q, want %q", i, got[i], want)
		}
	}
}

// Reset 을 호출하면 Pool 이 객체를 돌려주든 새로 만들든 길이는 항상 0 이어야 한다.
func TestLeftoverLenWithReset(t *testing.T) {
	if got := leftoverLen(true); got != 0 {
		t.Errorf("길이 = %d, want 0", got)
	}
}