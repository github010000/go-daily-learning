# 주제 37: 워커 풀 (worker pool)

## 한 줄 요약

작업을 채널에 넣고, 정해진 수의 goroutine(워커)이 꺼내 처리한 뒤 결과를 다른 채널로 내보내는 구조입니다. 동시에 일하는 수를 제한하는 것이 핵심입니다.

## 왜 필요한가

goroutine 은 싸다고 배웁니다. 맞는 말이지만 공짜는 아닙니다. 작업 10만 개에 goroutine 10만 개를 띄우면 메모리만 늘어나는 게 아니라, 그 각각이 쓰는 **바깥 자원**이 먼저 바닥납니다. 파일 디스크립터, DB 커넥션, 상대 서버가 허용하는 동시 요청 수 같은 것들입니다. 「동시에 몇 개까지 돌려도 되는가」는 대개 CPU 가 아니라 이런 외부 한도가 정합니다.

다른 언어에서는 이 문제를 이미 만들어진 풀로 풉니다. Java 는 `Executors.newFixedThreadPool(n)`, Python 은 `ThreadPoolExecutor(max_workers=n)`, JavaScript 는 `p-limit` 같은 라이브러리를 씁니다. 스레드가 비싸서 풀이 필수였던 문화입니다. Go 는 표준 라이브러리에 「풀」 타입을 두지 않았습니다. 대신 채널과 goroutine 이라는 재료만 주고, 풀은 그 위에서 20줄 안팎으로 직접 만들게 합니다. 풀의 정책(큐 크기, 에러 처리, 취소)이 프로그램마다 다르기 때문에 한 가지 모양을 강요하지 않겠다는 선택입니다. 그래서 Go 에서 워커 풀은 「라이브러리 사용법」이 아니라 「채널 패턴」입니다.

에러 처리도 다릅니다. Java 의 `Future.get()` 은 예외를 던지고, JavaScript 의 `Promise.all` 은 첫 실패에서 reject 합니다. Go 의 goroutine 은 반환값이 없어서 에러를 **직접 밖으로 꺼내야** 합니다. 결과 구조체에 `Err` 를 넣거나, `golang.org/x/sync/errgroup` 을 씁니다. 이 자료는 두 방법을 모두 표준 라이브러리만으로 보여 줍니다.

## 기본 사용

뼈대는 세 부분입니다. 작업 채널(jobs), 결과 채널(results), 그리고 워커의 종료를 기다리는 `sync.WaitGroup` 입니다.

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	for range 3 { // 워커 3개 (Go 1.22 이상의 정수 range)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs { // jobs 가 close 되면 루프 종료
				results <- j * 2
			}
		}()
	}

	go func() { // 투입은 다른 고루틴에서
		for i := 1; i <= 5; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	go func() { // 워커가 모두 끝나면 results 를 닫는다
		wg.Wait()
		close(results)
	}()

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println(sum)
}
```

합계는 항상 30 이 나옵니다. 하지만 결과가 도착하는 **순서**는 실행마다 다릅니다. 순서가 필요하면 main.go 의 `Result.Index` 처럼 표식을 같이 보내고 나중에 제자리에 꽂으세요.

외워 둘 규칙 세 가지입니다.

- 채널은 **보내는 쪽**이 닫습니다. jobs 는 투입자가, results 는 「모든 워커가 끝난 뒤」 별도 goroutine 이 닫습니다.
- `wg.Add` 는 `go` 문 **바깥**에서 부릅니다.
- 결과를 읽는 루프(`for r := range results`)는 main 에 두고, `wg.Wait()` 는 별도 goroutine 으로 보냅니다.

에러 수집은 두 갈래입니다.

- 전부 모으기: 결과에 `Err` 를 담고 마지막에 `errors.Join` 으로 합칩니다(main.go 의 `JoinErrors`).
- 첫 에러만: errgroup 을 씁니다. 아래는 사용 모양이며 외부 모듈이라 이 자료의 코드에서는 직접 만든 `Group` 으로 대신했습니다.

```text
g := new(errgroup.Group)
g.SetLimit(4)                 // 동시에 4개까지. 넘치면 g.Go 가 막힘
for _, u := range urls {
    g.Go(func() error { return fetch(u) })
}
if err := g.Wait(); err != nil { ... }   // 첫 에러 하나만 돌려줌
```

`errgroup.WithContext` 를 쓰면 첫 에러가 나는 순간 ctx 가 취소되어 나머지 작업이 일찍 멈출 수 있습니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
go test -race ./... # 경쟁 상태 검사
```

- `go vet ./...`: 아무것도 출력되지 않으면 정상입니다. 락 복사나 잘못된 Printf 형식 같은 것을 잡아 줍니다.
- `go run .`: 「실수 버전 최대 동시 실행」이 작업 수와 같은 50 으로 나오고, 「고친 버전」은 `true` 가 나오는지 보세요. 「실수 버전(Wait 먼저) 멈췄나: true」가 찍히는 것도 확인하세요.
- `go test -v ./...`: `TestRunPool` 아래 하위 테스트 네 개가 `PASS` 로 나오는지 보세요.
- `go test -race ./...`: `DATA RACE` 경고 없이 통과해야 합니다. 워커들이 공유하는 카운터를 `atomic` 으로 다뤘기 때문입니다.

## 실전에서는 이렇게 쓴다

**1. 채널 세마포어: 풀 구조 없이 동시 수만 제한**

작업이 이미 슬라이스에 있고 결과를 순서대로 모으기만 하면 된다면, 워커 풀보다 이 방법이 더 짧습니다. 용량이 n 인 채널을 「입장권 통」으로 씁니다. 표준 라이브러리 바깥에서는 `golang.org/x/sync/semaphore` 와 errgroup 의 `SetLimit` 이 같은 발상입니다.

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	sem := make(chan struct{}, 3) // 동시에 3개까지
	out := make([]int, 10)
	var wg sync.WaitGroup
	for i := range out {
		sem <- struct{}{} // 자리가 날 때까지 여기서 막힘
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = i * i // 인덱스마다 다른 칸이라 경쟁 없음
		}()
	}
	wg.Wait()
	fmt.Println(out)
}
```

**2. 취소 가능한 워커: 서버 종료·CLI 중단에 대응**

장시간 도는 워커는 `context` 를 받아 멈출 수 있어야 합니다. 크롤러, 이미지 변환기, 큐 소비자(consumer)가 이 모양입니다. 작업 투입 쪽도 `select` 로 ctx 를 봐야 투입자가 영원히 막히지 않습니다.

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

func process(ctx context.Context, workers int, jobs <-chan int) int {
	var mu sync.Mutex
	total := 0
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					mu.Lock()
					total += j
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return total
}

func main() {
	jobs := make(chan int)
	go func() {
		for i := 1; i <= 100; i++ {
			jobs <- i
		}
		close(jobs)
	}()
	fmt.Println(process(context.Background(), 4, jobs))
}
```

1부터 100 까지의 합이므로 5050 이 나옵니다.

참고로 표준 라이브러리의 `net/http` 서버도 요청마다 goroutine 을 띄우는 구조이고, 동시 요청 제한이 필요하면 위의 세마포어를 미들웨어에 두는 것이 관용구입니다.

## 흔한 실수

### 1. 결과를 읽기 전에 wg.Wait() 를 먼저 부른다

```go
// 틀린 코드
for range 3 {
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := range jobs {
			results <- j * j // 받는 사람이 없으면 여기서 막힘
		}
	}()
}
wg.Wait() // 워커가 안 끝나니 영원히 대기
close(results)
for r := range results { fmt.Println(r) }
```

모든 goroutine 이 잠들면 `fatal error: all goroutines are asleep - deadlock!` 이 나옵니다. 다른 goroutine 이 하나라도 살아 있으면 메시지도 없이 그냥 멈춥니다. 이쪽이 더 고약합니다. 워커는 결과를 보내려고 막혀 있고, main 은 워커가 끝나기를 기다리니 서로가 서로를 기다립니다. 버퍼 없는 채널에서는 보내는 쪽과 받는 쪽이 동시에 있어야 하기 때문입니다. main.go 의 `brokenPool` 이 이 상황을 200ms 로 끊어서 보여 줍니다.

고치는 법은 `wg.Wait()` 와 `close(results)` 를 별도 goroutine 으로 보내고, main 은 먼저 읽는 것입니다.

```go
go func() {
	wg.Wait()
	close(results)
}()
for r := range results {
	fmt.Println(r)
}
```

결과 개수를 미리 안다면 `make(chan Result, len(inputs))` 로 버퍼를 충분히 주는 방법도 있습니다. 다만 작업이 많을 때 메모리를 그만큼 쓴다는 값을 치릅니다.

### 2. jobs 를 close 하지 않는다

```go
// 틀린 코드
go func() {
	for i := 0; i < 5; i++ {
		jobs <- i
	}
	// close(jobs) 를 빼먹음
}()
```

워커의 `for j := range jobs` 는 채널이 닫혀야 끝납니다. 안 닫으면 마지막 작업을 처리한 워커들이 다음 작업을 기다리며 영원히 남고, `wg.Wait()` 도 풀리지 않습니다. 증상은 「결과는 다 나왔는데 프로그램이 안 끝난다」 입니다. 서버에서는 요청이 올 때마다 goroutine 이 하나씩 쌓이는 누수가 됩니다.

고치는 법: 투입이 끝나는 자리에서 `close(jobs)` 를 부르세요. 투입 도중 에러로 일찍 반환할 수 있다면 `defer close(jobs)` 로 쓰는 편이 안전합니다.

### 3. wg.Add 를 goroutine 안에서 부른다

```go
// 틀린 코드
for range 3 {
	go func() {
		wg.Add(1) // 고루틴이 아직 안 떴으면 Wait 가 이미 지나감
		defer wg.Done()
		work()
	}()
}
wg.Wait()
```

`go` 문은 goroutine 을 「예약」만 하고 바로 다음 줄로 넘어갑니다. 그 사이 `wg.Wait()` 가 카운터 0 을 보고 즉시 반환할 수 있습니다. 결과는 실행마다 다릅니다. 어떤 때는 작업이 일부만 끝난 채 프로그램이 끝나고, 어떤 때는 멀쩡히 돕니다. 재현이 안 돼서 찾기 어려운 버그입니다. `go test -race` 가 잡아 주는 경우도 있습니다.

고치는 법: `wg.Add(1)` 을 `go` 문 바로 앞, 같은 goroutine 안에서 부르세요.

### 4. 이미 닫힌 채널에 보낸다

```go
// 틀린 코드
go func() {
	defer wg.Done()
	for j := range jobs {
		results <- j
	}
	close(results) // 워커 3개 중 먼저 끝난 하나가 닫아 버림
}()
```

먼저 끝난 워커가 results 를 닫으면, 아직 일하던 다른 워커가 보내는 순간 `panic: send on closed channel` 이 납니다. 두 번 닫아도 `panic: close of closed channel` 입니다. 닫는 일은 「보내는 쪽이 여럿이면, 전부 끝났음을 아는 제3자」가 해야 합니다. 그 제3자가 바로 `wg.Wait()` 후 `close` 를 부르는 별도 goroutine 입니다.

### 5. 에러를 버린다 / 첫 에러만 보고 만족한다

```go
// 틀린 코드
go func() {
	defer wg.Done()
	for j := range jobs {
		v, _ := square(j) // 에러를 버림
		results <- v
	}
}()
```

컴파일도 되고 돌기도 하지만 실패한 작업이 값 0 으로 둔갑해 정상 결과 사이에 섞입니다. 어디서도 에러가 보이지 않아서 나중에 엉뚱한 곳에서 터집니다. 결과 구조체에 `Err` 필드를 두세요(main.go 의 `Result`). 실패를 전부 알고 싶으면 `errors.Join`, 하나라도 실패하면 즉시 중단해도 되면 errgroup 을 고르세요.

### 6. 선언하고 쓰지 않는 변수

```go
// 틀린 코드
for i, in := range inputs { // i 를 안 씀
	jobs <- in
}
```

컴파일 오류가 납니다. 메시지는 `declared and not used: i` 입니다(버전에 따라 문구가 조금 다를 수 있습니다). Go 에서는 경고가 아니라 오류입니다. 값만 쓰면 `for _, in := range inputs`, 번호만 쓰면 `for i := range inputs`, 반복 횟수만 필요하면 `for range n` 으로 쓰세요.

## 주의할 점

**Go 1.22 의 루프 변수.** 1.22 부터 `for` 의 변수는 반복마다 새로 만들어집니다. 그 전에는 모든 클로저가 같은 변수를 공유해서, `go func() { use(i) }()` 가 대부분 마지막 값만 봤습니다. 이 자료의 코드는 `go.mod` 의 go 버전이 1.22 이상이라고 가정합니다(`for range 3` 도 1.22 문법). 옛 버전을 지원해야 하면 `in := in` 으로 복사하거나 인자로 넘기세요. main.go 의 `runGroup` 이 복사 쪽입니다.

**워커 수는 어떻게 정하나.** 정답은 없습니다. CPU 를 쓰는 작업이면 `runtime.NumCPU()` 근처가 출발점이고, 네트워크·디스크를 기다리는 작업이면 상대 서버와 커넥션 한도가 정합니다. 숫자를 바꿔 가며 측정하세요. 또 워커를 늘리면 무조건 빨라진다고 믿기 쉬운데, 공유 락이나 DB 한 곳에 몰리면 오히려 느려집니다.

**워커 안의 panic 은 프로그램 전체를 죽입니다.** 한 goroutine 에서 복구되지 않은 panic 이 나면 다른 goroutine 이 멀쩡해도 프로세스가 종료됩니다. main 이 `recover` 해도 소용없습니다. 외부 입력을 다루는 워커라면 워커 안에서 `defer` 와 `recover` 로 감싸고 `Err` 로 바꿔 내보내는 것을 고려하세요.

**errgroup 은 첫 에러만 돌려줍니다.** 에러가 여러 개 났을 때 어느 것이 「첫 번째」인지는 실행마다 다를 수 있습니다. 그래서 이 자료의 테스트도 실패가 하나인 입력으로만 단정합니다. 실패 전체가 필요하면 `errors.Join` 쪽입니다.

**작업 순서와 결과 순서는 다릅니다.** 워커가 여럿이면 결과는 끝난 순서로 나옵니다. 입력 순서가 중요하면 인덱스를 함께 보내고 제자리에 꽂으세요. 단, 각 goroutine 이 서로 다른 인덱스에만 쓰는 슬라이스는 락 없이도 안전합니다.

**취소를 고려하지 않은 풀은 종료가 어렵습니다.** 서버를 내릴 때 워커가 `jobs` 를 기다리고만 있으면 정리할 방법이 없습니다. 오래 사는 풀이라면 처음부터 `context` 를 받게 만드세요.

## 코드로 확인하기

`go run .` 은 세 묶음을 차례로 출력합니다.

1. **고루틴 수 제한.** 「실수 버전」은 작업마다 goroutine 을 띄우고, 전부 출발할 때까지 서로 기다리게 해 놨으므로 최대 동시 실행이 작업 수와 같게 나옵니다. 「고친 버전」은 작업 수가 같아도 워커 4개가 처리하므로 최대 동시 실행이 4 이하입니다(그래서 `true`). 정확한 최댓값이 아니라 「4 이하」를 출력하는 것은 그 값이 실행마다 달라질 수 있기 때문입니다.
2. **결과 채널 교착.** 「실수 버전」은 `wg.Wait()` 를 먼저 불러 200ms 안에 끝나지 않으므로 `true`(멈췄다)가 찍힙니다. 「고친 버전」은 같은 입력 `1..5` 를 처리해 제곱 결과를 입력 순서대로 보여 줍니다.
3. **에러 모으기.** `errors.Join` 은 실패한 두 작업의 메시지를 줄바꿈으로 이어서 모두 보여 주고, `Group` 은 실패가 있으면 그 에러를, 없으면 `<nil>` 을 보여 줍니다.

`main_test.go` 는 고친 버전만 검증합니다.

- `TestRunPool`: 워커 수 1, 3, 입력보다 많음, 0 에서 모두 같은 결과와 순서가 나오는지.
- `TestRunPoolErrors`: 실패가 제자리에 기록되고 `JoinErrors` 에 전부 담기는지.
- `TestPoolBoundsConcurrency`: 최대 동시 실행이 워커 수를 넘지 않는지(시간이 아닌 상한 검증).
- `TestGroup`: 에러 없음, 에러 하나, 원래 에러가 `errors.Is` 로 식별되는지.

## 연습 문제

1. (쉬움) main.go 의 `RunPool` 에서 워커 수를 1 로 바꿔 `demoPool` 의 최대 동시 실행이 1 이 되는지 확인하세요. 힌트: `go run .` 에서 `demoPool(50, 1)` 로 호출을 바꿔 보세요.
2. (보통) `RunPool` 에 `context.Context` 를 받게 해서, 취소되면 남은 작업을 건너뛰고 해당 `Result` 의 `Err` 에 `ctx.Err()` 를 담게 만드세요. 힌트: 워커 안에서 `select` 로 `ctx.Done()` 를 먼저 보고, 투입 goroutine 도 같은 방식으로 멈추게 합니다.
3. (어려움) `Group` 을 확장해 첫 에러가 나면 컨텍스트를 취소하고(`WithContext` 와 비슷하게), 아직 시작하지 않은 작업은 실행하지 않도록 만드세요. 힌트: `context.WithCancel` 로 만든 cancel 을 `once.Do` 안에서 부르고, `Go` 에서 큐에 들어가기 전에 ctx 를 확인합니다.

## 더 읽기

- Go by Example, Worker Pools: https://gobyexample.com/worker-pools
- Go Blog, Go Concurrency Patterns: Pipelines and cancellation: https://go.dev/blog/pipelines
- errgroup 패키지 문서: https://pkg.go.dev/golang.org/x/sync/errgroup
- errors.Join 문서: https://pkg.go.dev/errors#Join