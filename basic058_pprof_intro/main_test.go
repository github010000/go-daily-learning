package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// 두 구현이 같은 문자열을 만드는지 확인합니다.
// 최적화는 결과를 바꾸면 안 되므로, 빠른 버전을 믿기 전에 먼저 동등성을 검증합니다.
func TestConcatEquivalent(t *testing.T) {
	tests := []struct {
		n int
	}{{0}, {1}, {10}, {1000}}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("n=%d", tc.n), func(t *testing.T) {
			got := ConcatFast(tc.n)
			want := ConcatSlow(tc.n)
			if got != want {
				t.Fatalf("결과 불일치: 길이 %d vs %d", len(got), len(want))
			}
			if len(got) != tc.n {
				t.Fatalf("길이 기대 %d, 실제 %d", tc.n, len(got))
			}
		})
	}
}

// Builder 버전이 += 버전보다 할당을 적게 하는지 확인합니다.
// 시간 대신 할당 횟수를 비교하므로 기계 속도와 무관하게 안정적입니다.
func TestFastAllocatesLess(t *testing.T) {
	slow, fast := AllocsCompare(200)
	if fast >= slow {
		t.Fatalf("고친 버전 할당(%v)이 실수 버전(%v)보다 적어야 합니다", fast, slow)
	}
}

// CPU 프로파일과 힙 프로파일이 실제로 비어 있지 않은 파일로 써지는지 확인합니다.
// Start 와 Stop 이 짝이 맞는지, 파일 경로 처리가 맞는지를 검증합니다.
func TestProfilesWritten(t *testing.T) {
	dir := t.TempDir()

	size, err := CollectCPUProfile(filepath.Join(dir, "cpu.prof"), func() { sink = ConcatFast(1000) })
	if err != nil {
		t.Fatal(err)
	}
	if size <= 0 {
		t.Fatalf("CPU 프로파일이 비어 있음: %d", size)
	}

	memPath := filepath.Join(dir, "mem.prof")
	size, err = WriteHeapProfile(memPath)
	if err != nil {
		t.Fatal(err)
	}
	if size <= 0 {
		t.Fatalf("힙 프로파일이 비어 있음: %d", size)
	}
	if _, err := os.Stat(memPath); err != nil {
		t.Fatal(err)
	}
}