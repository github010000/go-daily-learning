## 한 줄 요약

pprof 는 "어디가 느린 것 같다"는 추측을 "여기서 시간과 메모리를 쓴다"는 측정으로 바꿔 주는 Go 기본 도구입니다. 먼저 재고, 그다음에 고치세요.

## 왜 필요한가

성능 문제를 만나면 사람은 거의 항상 엉뚱한 곳을 의심합니다. "JSON 파싱이 느릴 거야", "락 때문일 거야" 하고 코드를 고치고 나서도 결과는 그대로인 경우가 흔합니다. 프로파일러는 프로그램이 실제로 어디에서 CPU 시간을 쓰고 어디에서 메모리를 할당하는지 표본을 모아 보여 주는 도구입니다. Python 에는 cProfile, Java 에는 JFR 과 VisualVM, JavaScript 에는 브라우저와 Node 의 inspector 가 있습니다. 대개 별도 도구를 설치하고 에이전트를 붙이거나 실행 옵션을 바꿔야 합니다.

Go 는 이것을 표준 라이브러리에 넣었습니다. `runtime/pprof` 로 파일에 쓰고, `net/http/pprof` 를 import 하면 실행 중인 서버에서 HTTP 로 바로 프로파일을 받을 수 있으며, 읽는 도구인 `go tool pprof` 도 Go 설치에 들어 있습니다. `go test -cpuprofile` 처럼 테스트와 벤치마크에도 바로 연결됩니다. 별도 에이전트 없이 운영 중인 프로세스에서도 켤 수 있을 만큼 부담이 작게 설계되어, "나중에 필요하면 붙이자"가 아니라 "처음부터 붙어 있다"는 문화가 생겼습니다.

CPU 프로파일은 정해진 주기(보통 초당 100회 정도)로 실행 중인 호출 스택을 표본 추출하는 방식입니다. 그래서 프로그램이 너무 짧게 끝나면 표본이 거의 없어 의미가 없습니다. 힙 프로파일은 할당 위치를 통계적으로 기록합니다. 어느 쪽이든 정확한 값이 아니라 표본이라는 점을 기억하세요.

## 기본 사용

**1. 파일로 CPU 프로파일 찍기** (CLI 도구나 짧은 배치용)

```go
package main

import (
	"log"
	"os"
	"runtime/pprof"
)

func work() int {
	total := 0
	for i := range 200_000_000 {
		total += i % 7
	}
	return total
}

func main() {
	f, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := pprof.StartCPUProfile(f); err != nil {
		log.Fatal(err)
	}
	defer pprof.StopCPUProfile()

	log.Println(work())
}
```

**2. 힙 프로파일 찍기**

```go
package main

import (
	"log"
	"os"
	"runtime"
	"runtime/pprof"
)

func main() {
	f, err := os.Create("mem.prof")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	runtime.GC() // 최신 통계를 위해 먼저 GC
	if err := pprof.WriteHeapProfile(f); err != nil {
		log.Fatal(err)
	}
}
```

**3. 읽기**

```bash
go tool pprof cpu.prof
```

대화형 프롬프트가 뜨면 알아야 할 명령은 몇 개뿐입니다.

- `top` : 많이 쓰는 함수 순서로 표를 보여 줍니다. `flat` 은 그 함수 자체가 쓴 몫, `cum` 은 그 함수가 부른 함수까지 합친 몫입니다.
- `list 함수이름` : 소스 줄 단위로 어디서 썼는지 보여 줍니다.
- `web` : 호출 그래프를 그립니다(graphviz 필요).

브라우저로 보고 싶다면 `go tool pprof -http=:8080 cpu.prof` 를 쓰세요. flame graph 도 여기서 볼 수 있습니다.

메모리는 `go tool pprof -sample_index=alloc_space mem.prof` 처럼 어떤 지표를 볼지 고를 수 있습니다. 기본은 지금 살아 있는 메모리(inuse_space)이고, alloc_space 는 지금까지 할당한 총량입니다. 이 둘은 질문이 다릅니다. 누수를 찾는지, 할당이 잦아서 GC 가 바쁜지에 따라 골라야 합니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...` : 아무 출력이 없으면 정상입니다.
- `go run .` : 먼저 "호출당 할당 횟수" 두 줄을 보세요. 실수 버전(+=)이 고친 버전(Builder)보다 훨씬 큰 값이어야 합니다. 그다음 소요 시간 두 줄은 실행할 때마다 값이 다르니 자릿수 차이만 보세요. 마지막에 프로파일 파일 크기가 0 보다 크게 찍힙니다.
- `go test -v ./...` : `TestConcatEquivalent` 의 하위 테스트 네 개, `TestFastAllocatesLess`, `TestProfilesWritten` 이 모두 PASS 인지 보세요.

직접 프로파일을 읽어 보려면 테스트로 파일을 뽑는 방법이 가장 쉽습니다(벤치마크가 있는 패키지에서).

```bash
go test -bench . -cpuprofile cpu.prof -memprofile mem.prof
go tool pprof cpu.prof   # 프롬프트에서 top 입력
```

`top` 의 맨 위 줄이 실제로 가장 많이 쓰는 함수입니다. 예상과 다르면 그게 정상적인 학습입니다.

## 실전에서는 이렇게 쓴다

**1. 서버에 net/http/pprof 붙이기.** 가장 흔한 형태입니다. 빈 import 하나로 `/debug/pprof/` 경로가 등록됩니다. 아래처럼 별도 포트를 로컬에서만 열어 두는 것이 관례입니다.

```go
package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()
	select {} // 여기에 실제 서버 로직이 들어갑니다
}
```

그다음 실행 중인 프로세스에서 30초 동안 표본을 모읍니다.

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
go tool pprof http://localhost:6060/debug/pprof/heap
```

`/debug/pprof/goroutine?debug=2` 는 모든 고루틴의 스택을 텍스트로 보여 주어 고루틴 누수나 교착을 볼 때 유용합니다.

**2. 벤치마크와 함께 쓰기.** 표준 라이브러리 기여자들도 성능 변경 전에 `go test -bench` 와 `-cpuprofile` 로 먼저 근거를 만듭니다. 최적화 전후를 `benchstat` 으로 비교하는 흐름이 관례입니다.

**3. 프로파일 두 개를 비교하기.** `go tool pprof -base before.prof after.prof` 는 두 프로파일의 차이만 보여 줍니다. 수정이 정말 효과가 있었는지 확인할 때 씁니다.

**4. 필요한 구간에서만 켜기.** CLI 도구에서는 `-cpuprofile` 같은 플래그를 받아 켜는 방식이 흔합니다. Go 컴파일러 자체도 그런 플래그를 가지고 있습니다.

## 흔한 실수

### 1. StopCPUProfile 을 빠뜨리거나 os.Exit 로 defer 를 건너뜀

```go
// 틀린 코드
package main

import (
	"log"
	"os"
	"runtime/pprof"
)

func main() {
	f, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal(err)
	}
	defer pprof.StopCPUProfile()
	if err := pprof.StartCPUProfile(f); err != nil {
		log.Fatal(err)
	}
	// ... 작업 ...
	os.Exit(0) // defer 는 실행되지 않습니다
}
```

프로그램은 정상 종료하지만 `cpu.prof` 가 비어 있거나 읽을 수 없는 파일이 됩니다. `go tool pprof cpu.prof` 를 하면 파일 형식 오류가 나거나 표본이 없다는 메시지가 나옵니다. `os.Exit` 와 `log.Fatal` 은 defer 를 실행하지 않기 때문입니다. 프로파일 데이터는 Stop 때 마무리되어 써집니다. 고치려면 프로파일링 구간을 함수로 분리해 그 함수가 끝날 때 defer 가 돌게 하고, 종료 코드는 그 바깥에서 결정하세요.

```go
package main

import (
	"log"
	"os"
	"runtime/pprof"
)

func run() error {
	f, err := os.Create("cpu.prof")
	if err != nil {
		return err
	}
	defer f.Close()
	if err := pprof.StartCPUProfile(f); err != nil {
		return err
	}
	defer pprof.StopCPUProfile()
	// ... 작업 ...
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
```

### 2. 너무 짧은 작업을 프로파일링함

```go
// 틀린 코드
package main

import (
	"os"
	"runtime/pprof"
)

func main() {
	f, _ := os.Create("cpu.prof")
	defer f.Close()
	pprof.StartCPUProfile(f)
	_ = 1 + 2 // 몇 마이크로초짜리 작업
	pprof.StopCPUProfile()
}
```

`go tool pprof` 에서 `top` 을 치면 표본이 하나도 없다는 취지의 안내가 나오거나 빈 표가 나옵니다. CPU 프로파일은 정해진 주기로 표본을 뽑는 방식이라 수 밀리초짜리 작업에는 한 번도 안 걸립니다. 작업을 반복해서 수 초 이상 돌리거나, 벤치마크로 `-benchtime` 을 늘리거나, 서버라면 `seconds=30` 처럼 길게 모으세요. 또 하나, `pprof.StartCPUProfile` 은 오류를 돌려주는데 위 코드처럼 무시하면 이미 다른 프로파일이 돌고 있어도 모르고 지나갑니다. 항상 오류를 확인하세요.

### 3. 힙 프로파일을 inuse 로만 보고 "할당이 없다"고 결론 냄

```go
// 틀린 코드
package main

import (
	"os"
	"runtime/pprof"
	"strings"
)

var sink string

func churn() {
	for range 1000 {
		sink = strings.Repeat("x", 100000) // 계속 만들고 버림
	}
}

func main() {
	churn()
	f, _ := os.Create("mem.prof")
	defer f.Close()
	pprof.WriteHeapProfile(f) // 기본으로 보면 inuse_space
}
```

기본 지표(inuse_space)로 열면 `churn` 이 거의 안 보입니다. 만든 문자열은 거의 다 버려졌고 살아 있는 것은 마지막 하나뿐이기 때문입니다. 그래서 "여기는 문제가 아니다"라고 결론 내리기 쉽지만, GC 부담은 총 할당량에서 옵니다. 고치려면 질문에 맞는 지표를 고르세요.

```bash
go tool pprof -sample_index=alloc_space mem.prof   # 지금까지의 총 할당량
go tool pprof -sample_index=alloc_objects mem.prof # 할당 횟수
```

반대로 누수를 의심할 때는 inuse_space 를 두 시점에서 찍어 `-base` 로 비교하세요.

### 4. pprof 포트를 외부에 그대로 노출함

```go
// 틀린 코드
package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	// 서비스 API 와 같은 mux, 같은 포트에 pprof 가 같이 열려 버립니다
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

컴파일도 되고 잘 돌지만 `/debug/pprof/` 가 인터넷에 열립니다. 힙 덤프에는 메모리의 문자열 조각이 담길 수 있고, 프로파일 요청은 서버에 부하도 줍니다. 빈 import 가 `http.DefaultServeMux` 에 등록하기 때문에 생기는 일입니다. 고치려면 pprof 용 서버를 `localhost` 에만 따로 열고, 서비스는 자체 `http.NewServeMux()` 를 쓰세요(위의 "실전" 절 예제 참고).

### 5. 최적화 후 측정을 안 하고 "빨라졌겠지" 하고 넘어감

고친 뒤에 같은 방법으로 다시 재지 않으면 효과를 모릅니다. 측정 조건(입력 크기, 머신 부하)이 다르면 비교도 무의미합니다. 변경 전후 프로파일을 같은 조건에서 찍고 `-base` 로 차이를 보세요. 이 자료의 main.go 가 할당 횟수와 시간을 둘 다 찍는 이유도 같습니다.

## 주의할 점

- **프로파일링 자체에 비용이 있습니다.** CPU 프로파일은 가볍지만 공짜는 아닙니다. 힙 프로파일은 표본 추출 비율(`runtime.MemProfileRate`)에 따라 정밀도와 비용이 달라집니다. 벤치마크 수치를 낼 때는 프로파일을 켠 실행과 끈 실행을 분리하세요.
- **inlining 과 최적화로 스택이 예상과 다르게 보입니다.** 작은 함수는 호출자에 인라인되어 별도 줄로 안 나올 수 있습니다(pprof 가 인라인 정보를 복원해 주는 경우도 많습니다). 그래도 이상하면 `-gcflags=-l` 로 인라인을 끄고 재 보세요. 단, 그러면 실제 환경과 달라집니다.
- **Go 1.22 이후 `for range n` 과 루프 변수.** 이 자료처럼 정수 range 를 쓰는 코드는 1.22 이상이 필요합니다. 프로파일 예제를 오래된 버전에서 돌리면 컴파일부터 실패합니다. 또 1.22 부터 루프 변수는 반복마다 새로 만들어지므로 클로저 캡처 동작이 예전과 다릅니다.
- **컴파일러가 결과를 안 쓰는 계산을 지울 수 있습니다.** 벤치마크나 시연에서 결과를 전역 변수에 저장하는 이유가 이것입니다(main.go 의 `sink`). 이걸 빼먹으면 "아무것도 안 걸리는" 프로파일이 나옵니다.
- **다른 언어 습관: 평균이 아니라 표본 분포입니다.** Python 의 cProfile 처럼 모든 호출을 계측하는 방식이 아니라 표본 방식이므로, 호출 횟수를 정확히 세는 용도가 아닙니다. 호출 횟수가 필요하면 trace 나 직접 카운터를 쓰세요.
- **CPU 가 아닌 대기 시간은 CPU 프로파일에 안 나옵니다.** 락 대기, I/O 대기, 채널 블로킹으로 느린 경우에는 CPU 프로파일이 한가해 보입니다. 이때는 block, mutex 프로파일이나 `go tool trace` 를 보세요.

## 코드로 확인하기

`go run .` 의 출력은 세 부분입니다.

1. **할당 횟수 비교.** `+=` 로 문자열을 이어 붙이는 실수 버전은 반복마다 새 문자열을 할당하므로 횟수가 반복 횟수에 가깝게 큽니다. Builder 에 `Grow` 로 크기를 미리 알려 준 고친 버전은 할당이 몇 번 안 됩니다. 정확한 숫자는 직접 돌려 확인하세요. 시간이 아니라 횟수로 비교한 이유는, 횟수는 머신이 달라도 거의 같아서 재현이 잘 되기 때문입니다.
2. **소요 시간.** 같은 입력(20000)에서 두 버전의 시간입니다. 실행할 때마다 달라지니 단위나 자릿수 차이 정도만 보세요. 한 번 잰 값은 벤치마크가 아니므로 증거로는 약합니다.
3. **프로파일 파일 크기.** `Work` 안에서 재귀 fib 와 `+=` 연결을 함께 돌리며 CPU 프로파일을 쓰고, 이어서 힙 프로파일도 씁니다. 크기가 0 보다 크면 Start 와 Stop 이 제대로 짝을 이룬 것입니다. 시연은 임시 디렉토리를 쓰고 끝나면 지웁니다.

`main_test.go` 는 세 가지를 검증합니다. 두 구현의 결과가 같은지(테이블 주도, 하위 테스트), 고친 버전이 할당을 더 적게 하는지(시간이 아닌 횟수 비교), 두 종류의 프로파일이 비어 있지 않은 파일로 써지는지입니다. 최적화 전에 "결과가 같은가"를 먼저 테스트로 못 박아 두는 것이 안전한 습관입니다.

## 연습 문제

1. `go test -bench . -cpuprofile cpu.prof` 로 직접 만든 벤치마크의 프로파일을 뽑고, `go tool pprof cpu.prof` 에서 `top` 을 쳐 보세요. (힌트: 벤치마크 함수는 `func BenchmarkX(b *testing.B)` 이고 `for range b.N` 으로 돌립니다.)
2. 이 자료의 `fib` 를 메모이제이션으로 고친 뒤, `-base` 로 전후 프로파일을 비교해 보세요. (힌트: `go tool pprof -base before.prof after.prof`)
3. 작은 HTTP 서버에 `net/http/pprof` 를 localhost 전용으로 붙이고, 요청을 부하로 보내는 동안 `/debug/pprof/profile?seconds=10` 을 받아 flame graph 로 보세요. (힌트: `go tool pprof -http=:8081 파일` 이고, 부하는 다른 터미널에서 반복 curl 로 충분합니다.)

## 더 읽기

- Profiling Go Programs (공식 블로그): https://go.dev/blog/pprof
- Diagnostics (공식 문서): https://go.dev/doc/diagnostics
- runtime/pprof 패키지 문서: https://pkg.go.dev/runtime/pprof
- net/http/pprof 패키지 문서: https://pkg.go.dev/net/http/pprof