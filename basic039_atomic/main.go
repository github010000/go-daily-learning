package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// CountAtomic 은 여러 고루틴이 하나의 카운터를 올리는 가장 전형적인 atomic 사용입니다.
// 값 하나만 올리므로 Mutex 없이 atomic.Int64 한 개로 충분합니다.
func CountAtomic(workers, per int) int64 {
	var c atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range per {
				c.Add(1)
			}
		}()
	}
	wg.Wait()
	return c.Load()
}

// CountMutex 는 같은 일을 Mutex 로 합니다. 결과는 같고, 락 구간에 코드를 더 넣을 수 있다는 점이 다릅니다.
func CountMutex(workers, per int) int64 {
	var mu sync.Mutex
	var c int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range per {
				mu.Lock()
				c++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return c
}

// CountRacy 는 실수 버전입니다. 일반 int 에 ++ 를 동시에 하면 갱신이 사라집니다.
// 테스트에서는 부르지 않습니다(-race 에서 경고가 나므로 main 시연 전용).
func CountRacy(workers, per int) int {
	c := 0
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range per {
				c++
			}
		}()
	}
	wg.Wait()
	return c
}

// AtomicPair 는 「두 값의 합이 늘 같아야 한다」는 불변식을 atomic 두 개로 지키려는 실수 버전입니다.
// 각 연산은 원자적이지만, 두 연산 사이의 틈은 다른 고루틴에게 그대로 보입니다.
type AtomicPair struct {
	A, B atomic.Int64
}

// Transfer 는 A 에서 빼고 B 에 더합니다. between 은 그 틈에서 관찰자를 흉내 내기 위한 훅입니다.
func (p *AtomicPair) Transfer(amount int64, between func()) {
	p.A.Add(-amount)
	if between != nil {
		between()
	}
	p.B.Add(amount)
}

// Sum 은 두 값을 각각 읽습니다. 읽는 두 번 사이에도 틈이 있습니다.
func (p *AtomicPair) Sum() int64 { return p.A.Load() + p.B.Load() }

// LockedPair 는 고친 버전입니다. 여러 값을 함께 바꿔야 하므로 Mutex 로 한 덩어리로 보호합니다.
type LockedPair struct {
	mu   sync.Mutex
	a, b int64
}

func NewLockedPair(a, b int64) *LockedPair { return &LockedPair{a: a, b: b} }

func (p *LockedPair) Transfer(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.a -= amount
	p.b += amount
}

func (p *LockedPair) Sum() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.a + p.b
}

// AuditLocked 는 이체 고루틴들이 도는 동안 관찰자가 합계를 계속 확인해
// 합계가 어긋난 횟수를 돌려줍니다. Mutex 버전은 항상 0 이어야 합니다.
func AuditLocked(writers, per int) int {
	p := NewLockedPair(100, 0)
	var done atomic.Bool // 관찰자에게 끝을 알리는 플래그: atomic 이 딱 맞는 용도
	bad := make(chan int)
	go func() {
		n := 0
		for !done.Load() {
			if p.Sum() != 100 {
				n++
			}
		}
		bad <- n
	}()
	var wg sync.WaitGroup
	for range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range per {
				p.Transfer(1)
			}
		}()
	}
	wg.Wait()
	done.Store(true)
	return <-bad
}

// UpdateMax 는 CompareAndSwap 루프로 「최댓값 갱신」 같은 읽고-판단하고-쓰기를 안전하게 합니다.
// Load 후 Store 로 나누면 그 사이에 다른 고루틴이 끼어듭니다.
func UpdateMax(m *atomic.Int64, v int64) {
	for {
		cur := m.Load()
		if v <= cur {
			return
		}
		if m.CompareAndSwap(cur, v) {
			return
		}
		// 실패 = 그 사이 누군가 바꿨다는 뜻. 다시 읽고 재시도합니다.
	}
}

// MaxConcurrent 는 values 를 여러 고루틴에 나눠 최댓값을 구합니다.
func MaxConcurrent(values []int64) int64 {
	var m atomic.Int64
	m.Store(-1 << 62)
	var wg sync.WaitGroup
	for _, v := range values {
		wg.Add(1)
		go func() {
			defer wg.Done()
			UpdateMax(&m, v)
		}()
	}
	wg.Wait()
	return m.Load()
}

// FirstWinners 는 n 개의 고루틴이 동시에 CAS 를 시도했을 때 성공한 수를 돌려줍니다. 늘 1 입니다.
func FirstWinners(n int) int64 {
	var flag atomic.Bool
	var winners atomic.Int64
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if flag.CompareAndSwap(false, true) {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	return winners.Load()
}

// Config 는 여러 필드를 가진 설정입니다. 필드를 따로 atomic 으로 두는 대신
// 불변 구조체를 만들어 포인터째 교체하면 「여러 값을 한 번에」 바꾼 효과를 냅니다.
type Config struct {
	Host string
	Port int
}

type ConfigHolder struct {
	p atomic.Pointer[Config]
}

func NewConfigHolder(c Config) *ConfigHolder {
	h := &ConfigHolder{}
	h.p.Store(&c)
	return h
}

func (h *ConfigHolder) Set(c Config) { h.p.Store(&c) }
func (h *ConfigHolder) Get() Config  { return *h.p.Load() }

// ConfigTorn 은 설정을 계속 교체하는 동안 읽는 쪽이 Host 와 Port 가 엇갈린 값을 본 횟수입니다.
// 항상 0 이어야 합니다(a 는 1, b 는 2 와 짝).
func ConfigTorn(swaps int) int {
	h := NewConfigHolder(Config{"a", 1})
	var done atomic.Bool
	res := make(chan int)
	go func() {
		torn := 0
		for !done.Load() {
			c := h.Get()
			if (c.Host == "a" && c.Port != 1) || (c.Host == "b" && c.Port != 2) {
				torn++
			}
		}
		res <- torn
	}()
	for i := range swaps {
		if i%2 == 0 {
			h.Set(Config{"b", 2})
		} else {
			h.Set(Config{"a", 1})
		}
	}
	done.Store(true)
	return <-res
}

func demoCounter() {
	fmt.Println("== 1. 카운터: atomic vs Mutex vs 실수 ==")
	fmt.Println("atomic.Int64 :", CountAtomic(8, 10000), "(기대값 80000)")
	fmt.Println("Mutex        :", CountMutex(8, 10000), "(기대값 80000)")
	fmt.Println("실수 버전(int++):", CountRacy(8, 10000), "(기대값 80000, 보통 더 작고 실행마다 다름)")
}

func demoPair() {
	fmt.Println("== 2. 여러 값을 함께 바꾸기 ==")
	p := &AtomicPair{}
	p.A.Store(100)
	var seen int64
	p.Transfer(10, func() { seen = p.Sum() })
	fmt.Println("실수 버전: 이체 도중 관찰한 합계 =", seen, "(원래 100 이어야 함)")
	fmt.Println("실수 버전: 이체 후 합계 =", p.Sum())
	fmt.Println("고친 버전: Mutex 로 보호하고 관찰한 어긋난 횟수 =", AuditLocked(4, 2000))
}

func demoCAS() {
	fmt.Println("== 3. CAS 와 포인터 교체 ==")
	fmt.Println("동시 최댓값:", MaxConcurrent([]int64{3, 41, 7, 19, 41, 2}))
	fmt.Println("CAS 성공한 고루틴 수:", FirstWinners(50))
	fmt.Println("설정 교체 중 엇갈려 읽은 횟수:", ConfigTorn(20000))
}

func main() {
	demoCounter()
	demoPair()
	demoCAS()
}