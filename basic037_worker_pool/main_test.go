package main

import (
	"errors"
	"strings"
	"testing"
)

// 기본 동작 검증: 워커 수가 달라도 결과가 입력 순서대로, 같은 값으로 나와야 합니다.
// 워커 1개(순차)부터 입력보다 많은 워커까지 테이블로 돌려 경계를 확인합니다.
func TestRunPool(t *testing.T) {
	inputs := []int{1, 2, 3, 4, 5, 6}
	want := []int{1, 4, 9, 16, 25, 36}
	cases := []struct {
		name    string
		workers int
	}{
		{"워커1", 1},
		{"워커3", 3},
		{"입력보다 많은 워커", 20},
		{"워커0은 1로 보정", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rs := RunPool(c.workers, inputs, square)
			if len(rs) != len(want) {
				t.Fatalf("결과 수 %d, 기대 %d", len(rs), len(want))
			}
			for i, r := range rs {
				if r.Value != want[i] || r.Err != nil {
					t.Errorf("인덱스 %d: 값 %d, 에러 %v", i, r.Value, r.Err)
				}
			}
		})
	}
}

// 에러 수집 검증: 실패한 작업의 에러가 자기 자리에 들어가고,
// JoinErrors 가 실패 전부를 담으며 실패가 없으면 nil 이어야 합니다.
func TestRunPoolErrors(t *testing.T) {
	rs := RunPool(3, []int{2, -1, 3, -5}, square)
	if rs[1].Err == nil || rs[3].Err == nil {
		t.Fatal("음수 입력 자리에 에러가 있어야 함")
	}
	if rs[0].Err != nil || rs[2].Err != nil {
		t.Fatal("정상 입력 자리에는 에러가 없어야 함")
	}
	err := JoinErrors(rs)
	if err == nil || !strings.Contains(err.Error(), "-1") || !strings.Contains(err.Error(), "-5") {
		t.Fatalf("합쳐진 에러에 두 실패가 모두 있어야 함: %v", err)
	}
	if JoinErrors(RunPool(2, []int{1, 2}, square)) != nil {
		t.Fatal("실패가 없으면 nil")
	}
}

// 동시 실행 상한 검증: 최댓값이 워커 수 이하라는 것은 시간과 무관하게 항상 참입니다.
func TestPoolBoundsConcurrency(t *testing.T) {
	for _, workers := range []int{1, 2, 5} {
		peak, rs := demoPool(30, workers)
		if peak > workers {
			t.Errorf("워커 %d 인데 최대 동시 실행 %d", workers, peak)
		}
		if len(rs) != 30 {
			t.Errorf("결과 수 %d", len(rs))
		}
	}
}

// Group 검증: 에러가 없으면 nil, 실패가 하나면 정확히 그 에러를 돌려줍니다.
func TestGroup(t *testing.T) {
	if err := runGroup(2, []int{1, 2, 3}); err != nil {
		t.Fatalf("에러가 없어야 함: %v", err)
	}
	err := runGroup(2, []int{1, 2, -7, 4})
	if err == nil || !strings.Contains(err.Error(), "-7") {
		t.Fatalf("-7 에러 기대: %v", err)
	}
	g := NewGroup(1)
	sentinel := errors.New("boom")
	g.Go(func() error { return sentinel })
	if !errors.Is(g.Wait(), sentinel) {
		t.Fatal("원래 에러가 그대로 전달되어야 함")
	}
}