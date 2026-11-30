## 한 줄 요약

atomic 은 「값 하나」를 락 없이 안전하게 읽고 쓰는 도구이고, 두 값 이상이 함께 맞아야 하는 순간부터는 Mutex 의 일입니다.

## 왜 필요한가

여러 고루틴이 같은 카운터를 올릴 때 `n++` 는 읽기, 더하기, 쓰기의 세 단계라서 중간에 다른 고루틴이 끼면 갱신이 사라집니다. Java 에는 `AtomicLong`, `AtomicReference` 가 있고, JavaScript 는 단일 스레드라서 보통 이 문제를 겪지 않으며(SharedArrayBuffer 를 쓸 때만 `Atomics` 가 등장합니다), Python 은 GIL 이 있어도 `n += 1` 이 안전하지 않아서 `threading.Lock` 을 씁니다. 즉 「락을 쓸까, 원자 연산을 쓸까」는 어느 언어에서나 나오는 질문입니다.

Go 는 sync/atomic 을 제공하되 철학이 분명합니다. 표준 문서도 저수준 도구이니 특별한 경우에만 쓰라고 하고, 일반적인 동기화는 채널이나 sync 패키지를 권합니다. 그리고 Go 1.19 부터 `atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]` 같은 타입이 생겼습니다. 예전의 `atomic.AddInt64(&n, 1)` 는 같은 변수를 일반 코드로 읽는 실수를 막지 못했는데, 타입 방식은 값을 `Load`, `Store`, `Add` 로만 만지게 강제하고 64비트 정렬 문제도 알아서 해결합니다.

핵심 한계는 이것입니다. atomic 연산 하나는 원자적이지만, atomic 연산 둘의 「조합」은 원자적이지 않습니다. 계좌 A 에서 빼고 B 에 더하는 사이에 다른 고루틴은 중간 상태를 봅니다. 그래서 여러 값이 함께 바뀌어야 하면 Mutex 를 쓰거나, 값을 불변 구조체로 묶어 `atomic.Pointer` 로 통째로 교체하는 방법을 씁니다.

## 기본 사용

타입별 메서드는 `Load`, `Store`, `Add`, `Swap`, `CompareAndSwap` 입니다(`Add` 는 정수 타입에만 있습니다).

```go
package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var hits atomic.Int64
	hits.Add(3)
	fmt.Println(hits.Load())

	var ready atomic.Bool
	fmt.Println(ready.CompareAndSwap(false, true)) // 처음 한 번만 true
	fmt.Println(ready.CompareAndSwap(false, true)) // 이미 true 이므로 false
}
```

읽고, 판단하고, 쓰는 작업은 CompareAndSwap 을 루프로 돌립니다. 실패하면 누군가 먼저 바꿨다는 뜻이니 다시 읽습니다.

```go
package main

import "sync/atomic"

func updateMax(m *atomic.Int64, v int64) {
	for {
		cur := m.Load()
		if v <= cur || m.CompareAndSwap(cur, v) {
			return
		}
	}
}

func main() {
	var m atomic.Int64
	updateMax(&m, 10)
}
```

여러 필드를 함께 바꿔야 하는데 락을 피하고 싶다면 불변 구조체를 포인터로 교체합니다. 읽는 쪽은 항상 완성된 한 벌만 봅니다.

```go
package main

import "sync/atomic"

type Config struct {
	Host string
	Port int
}

var current atomic.Pointer[Config]

func main() {
	current.Store(&Config{"localhost", 8080})
	c := current.Load()
	_ = c.Port
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. atomic 타입을 값으로 복사하는 코드가 있으면 여기서 copies lock value 경고가 나옵니다.
- `go run .`: 1번 절에서 atomic 과 Mutex 는 기대값과 같고, 실수 버전(`int++`)만 기대값보다 작게 나오며 실행마다 달라지는지 보세요. 2번 절에서는 이체 도중 합계가 100 이 아닌 값으로 관찰되는 것(실수 버전)과, Mutex 버전의 어긋난 횟수가 0 인 것을 비교하세요.
- `go test -v ./...`: 세 테스트와 하위 테스트가 모두 PASS 인지 보세요.

```bash
go test -race ./...   # 데이터 레이스 검출
```

- `go test -race ./...`: 경고 없이 통과해야 합니다. 테스트는 고친 버전만 부르므로 레이스가 없습니다. 반대로 `go run -race .` 를 돌리면 실수 버전(`CountRacy`)에서 DATA RACE 보고가 나오는 것을 볼 수 있습니다.

## 실전에서는 이렇게 쓴다

**1. 요청 수·바이트 수 같은 통계 카운터.** 서버에서 처리한 요청 수나 에러 수는 값 하나이고 서로 독립이므로 `atomic.Int64` 가 이상적입니다. 매 요청마다 락을 잡는 비용을 아낄 수 있습니다.

**2. 종료·준비 플래그.** `atomic.Bool` 로 「닫혔는지」를 표시하고, `CompareAndSwap(false, true)` 로 「처음 호출한 한 명만 정리 작업을 한다」를 구현합니다. 표준 라이브러리의 `sync.Once` 도 내부에 같은 발상의 atomic 필드를 갖고 있습니다.

**3. 설정 핫 리로드.** 설정 파일이 바뀌면 새 `Config` 를 만들어 `atomic.Pointer[Config].Store` 로 교체하고, 요청 처리 쪽은 `Load` 로 한 벌을 받아 끝까지 씁니다. 읽기가 매우 많고 쓰기가 드문 경우에 락 없이 일관된 스냅샷을 줍니다. 이때 한번 저장한 `Config` 는 절대 수정하지 않는 것이 규칙입니다.

**4. 최댓값·최솟값 추적.** 이 자료의 `UpdateMax` 처럼 CAS 루프로 구현합니다.

## 흔한 실수

### 1. 일반 변수에 ++ 를 동시에 하기

```go
// 틀린 코드
package main

import "sync"

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10000 {
				count++
			}
		}()
	}
	wg.Wait()
}
```

컴파일은 되고 에러도 없지만 결과가 기대값보다 작게 나오고 실행마다 다릅니다. `go run -race .` 로 돌리면 `WARNING: DATA RACE` 가 보고됩니다. `count++` 가 읽기, 더하기, 쓰기로 나뉘어 두 고루틴이 같은 값을 읽고 같은 값을 쓰면 한 번의 증가가 사라지기 때문입니다. 값 하나라면 atomic 으로 고칩니다.

```go
package main

import (
	"sync"
	"sync/atomic"
)

func main() {
	var count atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10000 {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
}
```

### 2. atomic 연산 두 개로 불변식 지키기

```go
// 틀린 코드
package main

import "sync/atomic"

func transfer(a, b *atomic.Int64, amount int64) {
	a.Add(-amount)
	// 이 틈에서 다른 고루틴이 a + b 를 읽으면 합계가 어긋나 보임
	b.Add(amount)
}

func main() {
	var a, b atomic.Int64
	a.Store(100)
	transfer(&a, &b, 10)
}
```

각 `Add` 는 안전하지만 둘 사이는 비어 있습니다. 이 틈에서 합계를 읽으면 100 이 아니라 10 이 모자란 값이 보입니다. main.go 의 `AtomicPair` 가 이 틈에 훅을 끼워 결정적으로 보여 줍니다. atomic 은 여러 값을 함께 바꾸는 문제를 풀지 못합니다. Mutex 로 한 덩어리로 보호하세요.

```go
package main

import "sync"

type Pair struct {
	mu   sync.Mutex
	a, b int64
}

func (p *Pair) Transfer(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.a -= amount
	p.b += amount
}

func (p *Pair) Sum() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.a + p.b
}

func main() {
	p := &Pair{a: 100}
	p.Transfer(10)
	_ = p.Sum()
}
```

### 3. Load 한 뒤 Store 하기 (확인 후 행동)

```go
// 틀린 코드
package main

import "sync/atomic"

func tryTake(stock *atomic.Int64) bool {
	if stock.Load() > 0 {
		stock.Add(-1) // 확인과 감소 사이에 다른 고루틴이 먼저 감소시킬 수 있음
		return true
	}
	return false
}

func main() {
	var s atomic.Int64
	s.Store(1)
	tryTake(&s)
}
```

재고가 1 인데 두 고루틴이 동시에 `Load` 를 통과하면 둘 다 성공하고 재고가 음수가 됩니다. 눈에 잘 안 띄고 부하가 걸릴 때만 나타납니다. 판단과 변경을 CAS 하나로 묶으세요.

```go
package main

import "sync/atomic"

func tryTake(stock *atomic.Int64) bool {
	for {
		cur := stock.Load()
		if cur <= 0 {
			return false
		}
		if stock.CompareAndSwap(cur, cur-1) {
			return true
		}
	}
}

func main() {
	var s atomic.Int64
	s.Store(1)
	tryTake(&s)
}
```

### 4. atomic 타입을 값으로 복사하기

```go
// 틀린 코드
package main

import "sync/atomic"

type Stats struct {
	Hits atomic.Int64
}

func report(s Stats) int64 { // 값으로 받으면 복사됨
	return s.Hits.Load()
}

func main() {
	var s Stats
	s.Hits.Add(1)
	_ = report(s)
}
```

컴파일은 되지만 `go vet` 가 `passes lock by value` 또는 `copies lock value` 계열의 경고를 냅니다. 복사본은 원본과 연결이 끊긴 별개의 값이라서, 복사한 시점 이후의 변경이 보이지 않습니다. 포인터로 넘기세요.

```go
package main

import "sync/atomic"

type Stats struct {
	Hits atomic.Int64
}

func report(s *Stats) int64 {
	return s.Hits.Load()
}

func main() {
	var s Stats
	s.Hits.Add(1)
	_ = report(&s)
}
```

### 5. 옛 함수 방식에서 같은 변수를 일반 코드로 읽기

```go
// 틀린 코드
package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var n int64
	go func() { atomic.AddInt64(&n, 1) }()
	fmt.Println(n) // 일반 읽기: 쓰기와 동시에 일어나면 데이터 레이스
}
```

한쪽만 atomic 이면 소용이 없습니다. 모든 접근이 atomic 이어야 합니다. 그래서 새 코드에서는 `atomic.Int64` 타입을 쓰세요. 일반 읽기를 쓸 방법 자체가 없습니다.

```go
package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var n atomic.Int64
	go func() { n.Add(1) }()
	fmt.Println(n.Load())
}
```

### 6. atomic.Pointer 로 교체한 객체를 나중에 수정하기

```go
// 틀린 코드
package main

import "sync/atomic"

type Config struct{ Host string; Port int }

func main() {
	var p atomic.Pointer[Config]
	p.Store(&Config{"a", 1})
	c := p.Load()
	c.Port = 2 // 읽는 쪽이 보고 있는 객체를 직접 수정
}
```

포인터 교체가 안전한 이유는 저장된 객체가 절대 바뀌지 않기 때문입니다. 읽은 객체를 수정하면 그 순간 일반 변수에 대한 레이스가 됩니다. 복사해서 수정한 뒤 새 포인터를 Store 하세요.

```go
package main

import "sync/atomic"

type Config struct {
	Host string
	Port int
}

func main() {
	var p atomic.Pointer[Config]
	p.Store(&Config{"a", 1})
	next := *p.Load() // 복사
	next.Port = 2
	p.Store(&next)
}
```

## 주의할 점

- **atomic 이라고 항상 빠르지는 않습니다.** 많은 코어가 같은 카운터 하나를 계속 `Add` 하면 캐시 라인을 서로 뺏느라 느려집니다. 매우 뜨거운 카운터는 고루틴마다 나눠 세고 나중에 합치는 방식(샤딩)을 고려하고, 고치기 전에 벤치마크로 확인하세요.
- **Mutex 가 더 나은 경우가 많습니다.** 락 구간에 코드를 몇 줄 넣을 수 있고, 불변식이 한눈에 보이고, 읽기 쉽습니다. 「값 하나, 독립적, 단순 연산」이 아니면 Mutex 부터 생각하세요. 락이 병목이라는 측정 결과가 나온 뒤에 atomic 으로 옮겨도 늦지 않습니다.
- **`atomic.Value` 는 항상 같은 구체 타입만 저장해야 합니다.** 다른 타입을 Store 하면 panic 이 납니다. 새 코드에서는 타입이 고정되는 `atomic.Pointer[T]` 가 더 안전합니다.
- **Go 1.19 이전 버전에서는 타입 방식이 없습니다.** `go.mod` 의 go 버전을 확인하세요. 반대로 반복문 `for range n` 형태는 Go 1.22 이상이 필요하고, 같은 버전부터 루프 변수가 반복마다 새로 만들어져 위 예제의 `for _, v := range` 클로저 캡처 함정이 사라졌습니다.
- **일반 필드와 atomic 필드를 섞어 「이 필드는 이 락으로 보호된다」를 흐리지 마세요.** 한 구조체 안에서 어떤 필드는 Mutex, 어떤 필드는 atomic 이면 나중에 읽는 사람이 규칙을 놓칩니다. 주석으로 어느 쪽인지 적어 두세요.
- **atomic 은 순서도 보장합니다.** Go 의 메모리 모델에서 atomic 연산은 순차적 일관성을 가지므로 `Store` 로 올린 플래그를 `Load` 로 본 쪽은 그 이전의 쓰기도 봅니다. 다만 이것만 믿고 복잡한 동기화를 짜지 말고, 가능하면 채널이나 Mutex 로 의도를 드러내세요.

## 코드로 확인하기

`go run .` 의 1번 절에서 atomic 과 Mutex 는 기대값 80000 을 정확히 냅니다. 실수 버전은 갱신이 사라져서 기대값보다 작은 값이 나오고 실행마다 바뀝니다(가끔 우연히 같을 수도 있으니 여러 번 돌려 보세요).

2번 절의 「이체 도중 관찰한 합계」는 일부러 두 `Add` 사이에 관찰자를 끼워 넣어서 항상 같은 결과가 나옵니다. 합계가 100 이 아닌 이유는 A 에서 뺀 뒤 B 에 더하기 전의 상태를 읽었기 때문입니다. 이체가 끝난 뒤에는 100 으로 돌아옵니다. 즉 틈은 짧아도 존재합니다. 「고친 버전」은 Mutex 로 두 값을 함께 보호하기 때문에 관찰자가 몇 번을 읽어도 어긋난 횟수가 0 입니다.

3번 절은 CAS 루프가 최댓값을 정확히 구하고, 50 개의 고루틴 중 성공하는 CAS 는 정확히 1 개이며, `atomic.Pointer` 로 설정을 교체하는 동안 읽는 쪽이 Host 와 Port 가 엇갈린 값을 보지 않음을 보여 줍니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestCounters` 는 테이블 주도로 atomic 과 Mutex 가 같은 합을 내는지, `TestUpdateMax` 는 순차와 동시 호출 모두에서 최댓값이 맞는지, `TestInvariants` 는 Mutex 쌍과 포인터 교체에서 어긋남이 0 이고 CAS 승자가 1 인지 확인합니다. 시간에 의존하는 단정은 없습니다.

## 연습 문제

1. `CountAtomic` 의 workers 와 per 값을 바꿔 가며 `go run .` 을 돌려 보고, `CountRacy` 가 얼마나 틀리는지 여러 번 관찰하세요. (힌트: 고루틴 수와 반복 수를 크게 하면 차이가 잘 보입니다.)
2. `atomic.Int64` 로 「최대 10 개까지만 동시에 처리」하는 세마포 비슷한 카운터를 만들어 보세요. 10 이 넘으면 false 를 돌려줘야 합니다. (힌트: 흔한 실수 3번의 CAS 루프를 응용하세요.)
3. `ConfigHolder` 를 Mutex 로 보호한 구현으로 바꾸고, 읽기 비중이 매우 큰 벤치마크로 두 방식의 속도를 비교하세요. (힌트: `testing.B` 와 `b.RunParallel` 을 쓰고, 결과는 직접 측정한 값만 믿으세요.)

## 더 읽기

- sync/atomic 패키지 문서: https://pkg.go.dev/sync/atomic
- Go 메모리 모델: https://go.dev/ref/mem
- Go 블로그, Data Race Detector: https://go.dev/doc/articles/race_detector