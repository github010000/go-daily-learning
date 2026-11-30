package main

import (
	"sync/atomic"
	"testing"
)

// 카운터가 고루틴 수와 반복 수의 곱과 정확히 같은지 확인합니다.
// atomic 과 Mutex 두 구현이 같은 답을 내야 「대체 가능」하다는 주장이 성립합니다.
func TestCounters(t *testing.T) {
	tests := []struct {
		name         string
		workers, per int
		want         int64
	}{
		{"단일 고루틴", 1, 100, 100},
		{"여덟 고루틴", 8, 1000, 8000},
		{"반복 없음", 4, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CountAtomic(tt.workers, tt.per); got != tt.want {
				t.Errorf("CountAtomic = %d, want %d", got, tt.want)
			}
			if got := CountMutex(tt.workers, tt.per); got != tt.want {
				t.Errorf("CountMutex = %d, want %d", got, tt.want)
			}
		})
	}
}

// CAS 루프로 만든 최댓값 갱신이 순차 호출과 동시 호출 모두에서 맞는지 확인합니다.
func TestUpdateMax(t *testing.T) {
	tests := []struct {
		name string
		in   []int64
		want int64
	}{
		{"단일", []int64{5}, 5},
		{"여러 값", []int64{3, 41, 7, 19, 2}, 41},
		{"음수 포함", []int64{-5, -1, -9}, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m atomic.Int64
			m.Store(-1 << 62)
			for _, v := range tt.in {
				UpdateMax(&m, v)
			}
			if got := m.Load(); got != tt.want {
				t.Errorf("순차 = %d, want %d", got, tt.want)
			}
			if got := MaxConcurrent(tt.in); got != tt.want {
				t.Errorf("동시 = %d, want %d", got, tt.want)
			}
		})
	}
}

// Mutex 로 보호한 쌍은 동시 이체 중에도 합계가 어긋나지 않고,
// 포인터 교체 방식의 설정은 엇갈린 값이 읽히지 않으며, CAS 는 정확히 한 번만 성공함을 확인합니다.
func TestInvariants(t *testing.T) {
	t.Run("Mutex 쌍", func(t *testing.T) {
		if bad := AuditLocked(4, 500); bad != 0 {
			t.Errorf("어긋난 관찰 %d 회", bad)
		}
	})
	t.Run("설정 포인터 교체", func(t *testing.T) {
		if torn := ConfigTorn(2000); torn != 0 {
			t.Errorf("엇갈린 읽기 %d 회", torn)
		}
	})
	t.Run("CAS 승자는 하나", func(t *testing.T) {
		if w := FirstWinners(30); w != 1 {
			t.Errorf("winners = %d, want 1", w)
		}
	})
	t.Run("순차 이체 합계", func(t *testing.T) {
		p := NewLockedPair(100, 0)
		p.Transfer(30)
		if p.Sum() != 100 {
			t.Errorf("sum = %d", p.Sum())
		}
	})
}