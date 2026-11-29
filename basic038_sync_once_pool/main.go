package main

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

// countedInit: n 개의 고루틴이 동시에 lazy 값을 요청해도
// 초기화 함수가 몇 번 실행되는지 센다. OnceValue 는 "한 번 계산하고 값을 기억"하는 Once 의 값 버전이다.
// 별도 변수(cfg, ready 플래그)를 직접 관리하지 않아도 되므로 실수할 자리가 줄어든다.
func countedInit(n int) (int, string) {
	var calls atomic.Int32
	get := sync.OnceValue(func() string {
		calls.Add(1)
		return "설정 로드 완료"
	})

	var wg sync.WaitGroup
	results := make([]string, n) // 인덱스별로 쓰므로 락이 필요 없다
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = get()
		}()
	}
	wg.Wait()
	return int(calls.Load()), results[0]
}

// oncePanicDemo: Once.Do 안에서 panic 이 나도 Once 는 "실행됨"으로 기록된다.
// 두 번째 호출에서 f 는 다시 실행되지 않는다. 그래서 반환값(실행 횟수)은 1 이다.
func oncePanicDemo() (calls int) {
	var once sync.Once
	try := func() {
		defer func() { _ = recover() }()
		once.Do(func() {
			calls++
			panic("초기화 중 문제")
		})
	}
	try()
	try()
	return calls
}

// stickyOnce (실수 버전): 첫 시도가 실패해도 Once 는 다시 시도하지 않는다.
// 에러가 영원히 굳어 버린다.
func stickyOnce(calls int) (int, error) {
	var once sync.Once
	var initErr error
	attempts := 0
	for range calls {
		once.Do(func() {
			attempts++
			if attempts <= 1 {
				initErr = errors.New("첫 시도 실패")
			}
		})
	}
	return attempts, initErr
}

// Lazy (고친 버전): 성공할 때만 기억하고, 실패하면 다음 호출에서 재시도한다.
// Once 로는 표현할 수 없는 정책이라서 Mutex 로 직접 만든다.
type Lazy struct {
	mu        sync.Mutex
	val       string
	ok        bool
	attempts  int
	failFirst int
}

func (l *Lazy) Get() (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ok {
		return l.val, nil
	}
	l.attempts++
	if l.attempts <= l.failFirst {
		return "", errors.New("초기화 실패")
	}
	l.val, l.ok = "준비됨", true
	return l.val, nil
}

func retryLazy(calls, failFirst int) (attempts int, val string, err error) {
	l := &Lazy{failFirst: failFirst}
	for range calls {
		val, err = l.Get()
	}
	return l.attempts, val, err
}

// newBufferPool: 버퍼를 재사용해 할당을 줄이는 전형적인 Pool.
// New 가 있어야 Get 이 nil 을 돌려주지 않는다.
func newBufferPool() *sync.Pool {
	return &sync.Pool{New: func() any { return new(bytes.Buffer) }}
}

// render: Get -> Reset -> 사용 -> String 복사 -> Put.
// String() 은 내용을 복사하므로 Put 이후에도 결과가 안전하다.
func render(p *sync.Pool, name string) string {
	buf := p.Get().(*bytes.Buffer)
	buf.Reset() // 이전 사용자가 남긴 내용을 지운다
	defer p.Put(buf)
	buf.WriteString("안녕, ")
	buf.WriteString(name)
	return buf.String()
}

// leftoverLen: 버퍼에 "old" 를 쓰고 반환한 뒤 다시 꺼냈을 때의 길이.
// reset=false 면 이전 내용이 남아 있을 수 있다(Pool 이 버렸다면 0 이 나올 수도 있다).
// reset=true 면 언제나 0 이다.
func leftoverLen(reset bool) int {
	p := newBufferPool()
	b := p.Get().(*bytes.Buffer)
	b.WriteString("old")
	p.Put(b)

	b2 := p.Get().(*bytes.Buffer)
	if reset {
		b2.Reset()
	}
	return b2.Len()
}

// poolAfterGC: Pool 은 캐시가 아니다. GC 를 거치면 Put 한 객체가 사라질 수 있고,
// 그러면 New 가 다시 불린다. 정확한 횟수는 런타임 몫이므로 출력으로만 관찰한다.
func poolAfterGC() (before, after int) {
	created := 0
	p := &sync.Pool{New: func() any {
		created++
		return new(bytes.Buffer)
	}}
	b := p.Get()
	p.Put(b)
	p.Get() // 보통 방금 넣은 것이 다시 나온다(보장은 아님)
	before = created
	runtime.GC()
	runtime.GC()
	p.Get()
	after = created
	return before, after
}

func main() {
	n, v := countedInit(50)
	fmt.Printf("OnceValue: 고루틴 50개, 초기화 실행 %d회, 값=%q\n", n, v)
	fmt.Println("Once 안에서 panic 해도 실행 횟수:", oncePanicDemo())

	att, err := stickyOnce(3)
	fmt.Printf("실수 버전(Once): 시도 %d회, 에러=%v (3번 불렀는데 재시도 없음)\n", att, err)
	att2, val, err2 := retryLazy(3, 1)
	fmt.Printf("고친 버전(Mutex): 시도 %d회, 값=%q, 에러=%v\n", att2, val, err2)

	p := newBufferPool()
	fmt.Println("Pool 사용:", render(p, "Go"))
	fmt.Println("실수 버전: Reset 없이 재사용한 버퍼 길이 =", leftoverLen(false), "(0 이 아니면 잔여 데이터)")
	fmt.Println("고친 버전: Reset 후 버퍼 길이 =", leftoverLen(true))

	b, a := poolAfterGC()
	fmt.Printf("Pool 은 캐시가 아니다: GC 전 New 호출 %d회, GC 후 %d회\n", b, a)
}