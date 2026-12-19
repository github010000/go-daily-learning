package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"time"
)

// sink 는 결과를 버리지 않고 어딘가에 저장해 두기 위한 변수입니다.
// 컴파일러가 "결과를 안 쓰네?" 하고 작업을 지워 버리면 프로파일에 아무것도 안 찍힙니다.
var sink string
var fibSink int

// ConcatSlow 는 실수 버전입니다. += 는 매번 새 문자열을 만들어 앞부분을 통째로 복사합니다.
func ConcatSlow(n int) string {
	s := ""
	for range n {
		s += "x"
	}
	return s
}

// ConcatFast 는 고친 버전입니다. Builder 는 내부 버퍼를 늘려 가며 쓰므로 복사가 적습니다.
// Grow 로 미리 크기를 알려 주면 할당이 거의 한 번으로 줄어듭니다.
func ConcatFast(n int) string {
	var b strings.Builder
	b.Grow(n)
	for range n {
		b.WriteByte('x')
	}
	return b.String()
}

// fib 는 일부러 비효율적인 재귀입니다. CPU 프로파일에서 맨 위에 뜨는 모습을 보기 위한 재료입니다.
func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

// Work 는 프로파일링 대상 작업입니다. 어느 쪽이 더 느린지 짐작하지 말고 재 보라는 취지입니다.
func Work() {
	sink = ConcatSlow(20000)
	fibSink = fib(35)
}

// CollectCPUProfile 은 work 를 실행하는 동안 CPU 프로파일을 path 에 쓰고 파일 크기를 돌려줍니다.
// Start 와 Stop 은 반드시 짝이 맞아야 합니다. Stop 을 빠뜨리면 파일이 비거나 깨집니다.
func CollectCPUProfile(path string, work func()) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if err := pprof.StartCPUProfile(f); err != nil {
		return 0, err
	}
	work()
	pprof.StopCPUProfile()
	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// WriteHeapProfile 은 힙 프로파일을 path 에 씁니다.
// 직전에 GC 를 한 번 돌려야 "살아 있는 메모리" 통계가 최신 상태가 됩니다.
func WriteHeapProfile(path string) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	runtime.GC()
	if err := pprof.Lookup("heap").WriteTo(f, 0); err != nil {
		return 0, err
	}
	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// AllocsCompare 는 같은 결과를 내는 두 구현의 호출당 할당 횟수를 잽니다.
func AllocsCompare(n int) (slow, fast float64) {
	slow = testing.AllocsPerRun(5, func() { sink = ConcatSlow(n) })
	fast = testing.AllocsPerRun(5, func() { sink = ConcatFast(n) })
	return slow, fast
}

func demoAllocs() {
	slow, fast := AllocsCompare(200)
	fmt.Println("실수 버전(+=) 호출당 할당 횟수:", slow)
	fmt.Println("고친 버전(Builder) 호출당 할당 횟수:", fast)
}

func demoTiming() {
	start := time.Now()
	sink = ConcatSlow(20000)
	fmt.Println("실수 버전 소요 시간:", time.Since(start))
	start = time.Now()
	sink = ConcatFast(20000)
	fmt.Println("고친 버전 소요 시간:", time.Since(start))
}

func demoProfiles(dir string) {
	cpuPath := filepath.Join(dir, "cpu.prof")
	size, err := CollectCPUProfile(cpuPath, Work)
	if err != nil {
		fmt.Println("CPU 프로파일 실패:", err)
		return
	}
	fmt.Println("CPU 프로파일 파일:", cpuPath, "크기(바이트):", size)

	memPath := filepath.Join(dir, "mem.prof")
	size, err = WriteHeapProfile(memPath)
	if err != nil {
		fmt.Println("힙 프로파일 실패:", err)
		return
	}
	fmt.Println("힙 프로파일 파일:", memPath, "크기(바이트):", size)
	fmt.Println("임시 디렉토리는 곧 지워지므로, 직접 읽어 보려면 README 의 net/http/pprof 나 -cpuprofile 방법을 쓰세요")
}

func main() {
	dir, err := os.MkdirTemp("", "pprof-demo")
	if err != nil {
		fmt.Println("임시 디렉토리 생성 실패:", err)
		return
	}
	defer os.RemoveAll(dir)

	demoAllocs()
	demoTiming()
	demoProfiles(dir)
}