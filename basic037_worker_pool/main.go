package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Result 는 작업 하나의 결과입니다. Index 를 함께 들고 다니는 이유:
// 워커들은 끝나는 순서대로 결과를 내보내므로, 입력 순서를 복원하려면 표식이 필요합니다.
type Result struct {
	Index int
	Value int
	Err   error
}

// square 는 시연용 작업입니다. 음수를 거부해서 에러 수집을 보여 줍니다.
func square(n int) (int, error) {
	if n < 0 {
		return 0, fmt.Errorf("음수 입력: %d", n)
	}
	return n * n, nil
}

// RunPool 은 고정된 수의 워커로 inputs 를 처리하고, 입력 순서대로 정렬된 결과를 돌려줍니다.
func RunPool(workers int, inputs []int, fn func(int) (int, error)) []Result {
	if workers < 1 {
		workers = 1 // 0 이면 아무도 jobs 를 읽지 않아 영원히 멈추므로 방어
	}
	jobs := make(chan int)
	results := make(chan Result)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1) // Add 는 go 문 바깥에서: 고루틴이 뜨기 전에 카운터를 올려야 Wait 가 일찍 풀리지 않음
		go func() {
			defer wg.Done()
			for idx := range jobs { // jobs 가 close 되면 루프가 끝남
				v, err := fn(inputs[idx])
				results <- Result{Index: idx, Value: v, Err: err}
			}
		}()
	}

	// 작업 투입은 별도 고루틴에서: main 이 결과를 읽는 동안 동시에 보내야 막히지 않음
	go func() {
		for i := range inputs {
			jobs <- i
		}
		close(jobs) // 보내는 쪽이 닫는다
	}()

	// results 를 닫는 일도 별도 고루틴: 모든 워커가 끝난 뒤에만 닫을 수 있음
	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]Result, len(inputs))
	for r := range results {
		out[r.Index] = r
	}
	return out
}

// JoinErrors 는 모든 실패를 하나로 합칩니다(Go 1.20 의 errors.Join). 실패가 없으면 nil.
func JoinErrors(rs []Result) error {
	var errs []error
	for _, r := range rs {
		if r.Err != nil {
			errs = append(errs, r.Err)
		}
	}
	return errors.Join(errs...)
}

// tracker 는 동시에 실행 중인 작업 수의 최댓값을 잽니다.
type tracker struct {
	cur, peak atomic.Int32
}

func (t *tracker) enter() {
	c := t.cur.Add(1)
	for {
		p := t.peak.Load()
		if c <= p || t.peak.CompareAndSwap(p, c) {
			return
		}
	}
}

func (t *tracker) exit() { t.cur.Add(-1) }

// demoUnbounded 는 「실수 버전」: 작업마다 고루틴을 하나씩 띄웁니다.
// 모두 출발할 때까지 서로 기다리게 해서, 최대 동시 실행 수가 항상 n 이 되도록 만들었습니다.
func demoUnbounded(n int) int {
	var tr tracker
	var ready, done sync.WaitGroup
	ready.Add(n)
	for range n {
		done.Add(1)
		go func() {
			defer done.Done()
			tr.enter()
			ready.Done()
			ready.Wait()
			tr.exit()
		}()
	}
	done.Wait()
	return int(tr.peak.Load())
}

// demoPool 은 「고친 버전」: 같은 n 개 작업을 워커 workers 개로 처리합니다.
func demoPool(n, workers int) (int, []Result) {
	var tr tracker
	inputs := make([]int, n)
	for i := range inputs {
		inputs[i] = i
	}
	rs := RunPool(workers, inputs, func(x int) (int, error) {
		tr.enter()
		defer tr.exit()
		time.Sleep(time.Millisecond)
		return x * x, nil
	})
	return int(tr.peak.Load()), rs
}

// brokenPool 은 「실수 버전」: 결과를 읽기 전에 wg.Wait() 부터 합니다.
// 워커가 results 에 보내려고 막혀 있는데 아무도 안 읽으니 Wait 가 영원히 안 끝납니다.
// 200ms 안에 안 끝나면 멈춘 것으로 보고 true 를 돌려주고, 뒷정리로 results 를 비워 줍니다.
func brokenPool(workers int, inputs []int) bool {
	jobs := make(chan int)
	results := make(chan int) // 버퍼 없음
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results <- j * j
			}
		}()
	}
	go func() {
		for _, in := range inputs {
			jobs <- in
		}
		close(jobs)
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return false
	case <-time.After(200 * time.Millisecond):
	}
	// 시연이 끝났으니 고루틴이 새지 않게 비워 준다
	go func() {
		<-done
		close(results)
	}()
	for range results {
	}
	return true
}

// Group 은 golang.org/x/sync/errgroup 을 표준 라이브러리만으로 흉내 낸 맛보기입니다.
// 동시 실행 수 제한(sem)과 첫 에러 보관(once)이 핵심입니다.
type Group struct {
	wg   sync.WaitGroup
	sem  chan struct{}
	once sync.Once
	err  error
}

func NewGroup(limit int) *Group {
	if limit < 1 {
		limit = 1
	}
	return &Group{sem: make(chan struct{}, limit)}
}

// Go 는 빈 자리가 날 때까지 호출자를 막아서, 고루틴 수가 limit 을 넘지 않게 합니다.
func (g *Group) Go(f func() error) {
	g.sem <- struct{}{}
	g.wg.Add(1)
	go func() {
		defer func() {
			<-g.sem
			g.wg.Done()
		}()
		if err := f(); err != nil {
			g.once.Do(func() { g.err = err }) // 첫 에러만 남김
		}
	}()
}

func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}

// runGroup 은 Group 으로 inputs 를 처리하고 첫 에러를 돌려줍니다.
func runGroup(limit int, inputs []int) error {
	g := NewGroup(limit)
	for _, in := range inputs {
		in := in // Go 1.21 이하에서도 안전하도록 복사
		g.Go(func() error {
			_, err := square(in)
			return err
		})
	}
	return g.Wait()
}

func showPeak() {
	fmt.Println("== 고루틴 수 제한 ==")
	fmt.Println("실수 버전(작업마다 고루틴) 최대 동시 실행:", demoUnbounded(50))
	peak, rs := demoPool(50, 4)
	fmt.Println("고친 버전(워커 4개) 최대 동시 실행 <= 4:", peak <= 4, ", 처리한 작업 수:", len(rs))
}

func showDeadlock() {
	fmt.Println("== 결과 채널 교착 ==")
	fmt.Println("실수 버전(Wait 먼저) 멈췄나:", brokenPool(2, []int{1, 2, 3, 4, 5}))
	rs := RunPool(2, []int{1, 2, 3, 4, 5}, square)
	vals := make([]int, len(rs))
	for i, r := range rs {
		vals[i] = r.Value
	}
	fmt.Println("고친 버전 결과(입력 순서):", vals)
}

func showErrors() {
	fmt.Println("== 에러 모으기 ==")
	rs := RunPool(3, []int{2, -1, 3, -5}, square)
	fmt.Println("errors.Join 으로 전부 모음:")
	fmt.Println(JoinErrors(rs))
	fmt.Println("Group(첫 에러만):", runGroup(2, []int{1, 2, -7, 4}))
	fmt.Println("Group(에러 없음):", runGroup(2, []int{1, 2, 3}))
}

func main() {
	showPeak()
	showDeadlock()
	showErrors()
}