# 주제 46: time 패키지

## 한 줄 요약

`time.Duration` 은 나노초를 센 정수이고(`5` 는 5나노초), 날짜 레이아웃은 `YYYY` 가 아니라 기준 시각 `2006-01-02 15:04:05` 로 쓰며, 시간대를 지정하지 않으면 UTC 로 해석되고, `time.Now()` 에는 단조 시계가 숨어 있어 `==` 비교가 어긋날 수 있습니다.

## 왜 필요한가

시간 처리는 거의 모든 서버 코드에 나옵니다. 타임아웃, 재시도 간격, 만료 시각, 로그 타임스탬프, 경과 시간 측정이 전부 여기에 속합니다. Python 은 `datetime` 과 `timedelta`, JavaScript 는 `Date` 와 밀리초 정수, Java 는 `java.time` 의 `Duration`·`Instant`·`ZonedDateTime` 을 씁니다. JavaScript 에서 `setTimeout(fn, 5000)` 처럼 밀리초 정수를 넘기는 습관, Python 에서 `strftime("%Y-%m-%d")` 처럼 기호로 형식을 쓰는 습관이 Go 에서는 그대로 통하지 않습니다.

Go 는 기간을 별도의 정수 타입 `time.Duration` (내부는 int64 나노초)으로 만들고, 단위는 `time.Second` 같은 상수를 곱해서 표현하게 했습니다. 단위가 타입에 들어 있지 않고 상수에 있으므로 `time.Sleep(5)` 도 컴파일됩니다. 이것이 가장 흔한 실수의 뿌리입니다. 대신 `5 * time.Second` 라고 쓰면 의도가 코드에 그대로 보이고, 정수 하나로 표현되니 비교·덧셈이 단순합니다. 표현 범위는 약 290년 정도라서, 아주 먼 미래 계산에는 Duration 을 쓰지 말고 `Time` 의 `AddDate` 를 쓰세요.

레이아웃은 `Mon Jan 2 15:04:05 MST 2006` 이라는 기준 시각의 각 부분(1월=01, 2일=02, 15시, 04분, 05초, 2006년)을 "예시로" 적는 방식입니다. 기호를 외우는 대신 원하는 출력의 실제 모양을 적으면 된다는 발상인데, 익숙해지기 전까지는 낯섭니다. 또한 Go 의 `Time` 은 벽시계 값과 단조 시계 값을 함께 들고 다닙니다. 시스템 시계가 NTP 로 조정되어도 경과 시간 측정이 틀어지지 않게 하려는 설계이고, 그 대가로 `Time` 을 `==` 로 비교하면 안 됩니다.

## 기본 사용

기간은 상수를 곱해서 만듭니다.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	timeout := 5 * time.Second
	fmt.Println(timeout, timeout.Seconds())
}
```

날짜 문자열은 `Parse` 와 `Format` 에 같은 레이아웃을 씁니다. 시간대가 없는 문자열은 `Parse` 가 UTC 로 보므로, 지역 시각이라면 `ParseInLocation` 을 쓰세요.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		fmt.Println(err)
		return
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", "2024-03-01 09:00", loc)
	fmt.Println(t, err)
	fmt.Println(t.UTC().Format(time.RFC3339))
}
```

경과 시간은 `start := time.Now()` 후 `time.Since(start)` 로 잽니다. 이 계산은 단조 시계를 쓰므로 벽시계가 조정되어도 안전합니다.

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다.
- `go run .`: 1번 절에서 `time.Duration(5)` 가 몇 초가 아니라 나노초 단위 문자열로 찍히는지, 2번 절의 에러 메시지가 어떤 모양인지, 3번 절의 "두 순간의 차이" 가 9시간인지, 4번 절에서 `==` 는 false 인데 `Equal` 은 true 인지 보세요.
- `go test -v ./...`: `TestTimeoutFromConfig`, `TestParseDate`, `TestLocation`, `TestMonotonic` 과 하위 테스트가 모두 PASS 인지 확인하세요.

## 실전에서는 이렇게 쓴다

**1. 컨텍스트 타임아웃과 HTTP 클라이언트.** 거의 모든 서버 코드에서 볼 수 있는 모양입니다.

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = ctx
	client := &http.Client{Timeout: 10 * time.Second}
	fmt.Println(client.Timeout)
}
```

**2. 설정에서 기간 읽기.** 표준 `flag` 패키지는 `flag.Duration` 을 제공하고, `time.ParseDuration("1h30m")` 으로 "1h30m", "250ms" 같은 문자열을 직접 읽을 수도 있습니다. 환경 변수나 JSON 설정에 정수 초 대신 문자열을 받으면 단위 실수가 줄어듭니다.

**3. 경과 시간 측정과 로깅.** `defer` 와 함께 쓰는 관용구입니다.

```go
package main

import (
	"fmt"
	"time"
)

func work() {
	defer func(start time.Time) {
		fmt.Println("걸린 시간 측정됨:", time.Since(start) >= 0)
	}(time.Now())
}

func main() {
	work()
}
```

**4. 저장은 UTC, 표시할 때만 변환.** 데이터베이스나 API 에는 `t.UTC()` 또는 RFC 3339(`time.RFC3339`)를 쓰고, 사용자에게 보여 줄 때만 `t.In(loc)` 을 씁니다. `encoding/json` 도 `time.Time` 을 RFC 3339 로 직렬화합니다.

## 흔한 실수

### 1. 단위 없이 숫자만 넘기기

```go
// 틀린 코드
package main

import "time"

func main() {
	time.Sleep(5) // 5초를 기다릴 생각이었다
}
```

컴파일도 되고 에러도 없습니다. 하지만 상수 `5` 는 `Duration` 으로 변환되어 5나노초만 쉽니다. 타임아웃을 이렇게 쓰면 "요청이 항상 즉시 시간 초과된다" 같은 증상이 나옵니다. `Duration` 의 기본 단위가 나노초이기 때문입니다. `main.go` 의 1번 절에서 `time.Duration(5)` 를 찍어 직접 확인하세요.

```go
package main

import "time"

func main() {
	time.Sleep(5 * time.Millisecond)
}
```

### 2. int 변수에 time.Second 를 곱하기

```go
// 틀린 코드
package main

import "time"

func main() {
	n := 3
	time.Sleep(n * time.Second)
}
```

컴파일 오류가 납니다. 메시지는 `invalid operation: n * time.Second (mismatched types int and time.Duration)` 형태입니다. Go 는 서로 다른 타입끼리 암묵 변환을 하지 않습니다. 상수 `5 * time.Second` 는 상수라서 되지만 변수는 안 됩니다. 변환을 명시하세요.

```go
package main

import "time"

func main() {
	n := 3
	time.Sleep(time.Duration(n) * time.Millisecond)
}
```

주의: `time.Duration(n * 1000)` 처럼 변환을 곱셈 바깥에 두면 단위를 잊기 쉽습니다. `time.Duration(n) * time.Second` 순서를 습관으로 만드세요.

### 3. YYYY-MM-DD 를 레이아웃으로 쓰기

```go
// 틀린 코드
package main

import (
	"fmt"
	"time"
)

func main() {
	t, err := time.Parse("YYYY-MM-DD", "2024-03-01")
	fmt.Println(t, err)
}
```

`Parse` 가 `parsing time "2024-03-01" as "YYYY-MM-DD": cannot parse ...` 로 시작하는 에러를 돌려줍니다. `Format` 에 같은 레이아웃을 쓰면 에러조차 없이 `YYYY-MM-DD` 가 글자 그대로 찍히기도 합니다. Go 는 기호를 해석하지 않고 `2006`, `01`, `02` 같은 기준 시각의 숫자만 자리표시자로 알아보기 때문입니다. 정확한 에러 문구는 `go run .` 의 2번 절 출력으로 확인하세요.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t, err := time.Parse("2006-01-02", "2024-03-01")
	fmt.Println(t.Format("2006/01/02"), err)
}
```

비슷한 함정: `2006-1-2` 처럼 0 을 빼면 "한 자리 허용" 이라는 다른 의미가 되고, `15` 는 24시간제 시, `03` 은 12시간제 시입니다. 기준 시각의 숫자를 임의로 바꾸지 마세요. 예를 들어 `2024-03-01` 이라고 적으면 숫자가 자리표시자로 인식되지 않습니다. 미리 정의된 `time.RFC3339`, `time.DateOnly` 같은 상수를 쓰는 편이 안전합니다.

### 4. 시간대를 지정하지 않고 Parse 하기

```go
// 틀린 코드
package main

import (
	"fmt"
	"time"
)

func main() {
	// 서울 사용자가 입력한 오전 9시
	t, _ := time.Parse("2006-01-02 15:04", "2024-03-01 09:00")
	fmt.Println(t) // UTC 09:00 으로 저장됨
}
```

에러도 없고 잘 돌아가지만 순간이 9시간 어긋납니다. 서울 오전 9시는 UTC 자정이므로 실제 순간과 다릅니다. 문자열에 시간대 정보가 없으면 `Parse` 는 UTC 로 가정하기 때문입니다. 지역 시각이라면 `ParseInLocation` 을 쓰세요. 에러를 `_` 로 버리는 습관도 문제를 숨깁니다.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		fmt.Println(err)
		return
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", "2024-03-01 09:00", loc)
	fmt.Println(t, err)
}
```

`LoadLocation` 은 운영체제의 시간대 데이터베이스를 읽기 때문에, 최소 컨테이너 이미지에서는 실패할 수 있습니다. 이 예제의 `main.go` 는 `import _ "time/tzdata"` 로 데이터를 바이너리에 내장했습니다.

### 5. Time 을 == 로 비교하거나 map 키로 쓰기

```go
// 틀린 코드
package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Now()
	b := a.Round(0)
	fmt.Println(a == b) // 같은 순간인데 false
}
```

`Time` 구조체에는 벽시계 값, 단조 시계 값, `*Location` 이 들어 있습니다. `==` 는 이 필드를 전부 비교하므로, 같은 순간이라도 시간대 포인터나 단조 시계 값이 다르면 false 입니다. 같은 이유로 `time.Time` 을 map 키로 쓰면 같은 순간이 서로 다른 키가 될 수 있습니다. 순간 비교는 `Equal`, 순서는 `Before`·`After` 를 쓰세요.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Now()
	b := a.Round(0)
	fmt.Println(a.Equal(b), a.Before(b), a.After(b))
}
```

map 키가 필요하면 `t.UnixNano()` 같은 정수나 `t.UTC().Round(0)` 으로 정규화한 값을 쓰세요.

### 6. 날짜 수학을 Duration 으로 하기

```go
// 틀린 코드
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	nextMonth := t.Add(30 * 24 * time.Hour) // "한 달 뒤" 라고 생각
	fmt.Println(nextMonth)
}
```

달마다 일수가 다르므로 "30일 뒤" 는 "한 달 뒤" 가 아닙니다. 일광절약시간이 있는 지역에서는 하루가 24시간이 아닌 날도 있습니다. 달력 단위는 `AddDate` 로 계산하세요.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	fmt.Println(t.AddDate(0, 1, 0))
}
```

## 주의할 점

- **AddDate 의 정규화.** 1월 31일에 `AddDate(0, 1, 0)` 을 하면 존재하지 않는 2월 31일이 되고, Go 는 에러 대신 다음 달 날짜로 넘겨 계산합니다. "월말 + 1개월" 이 월말이 되지 않습니다. 월말 처리가 필요한 로직은 직접 보정하세요.
- **단조 시계는 벽시계와 따로 논다.** `time.Since`, `Sub`, `Before` 같은 계산은 양쪽에 단조 시계 값이 있으면 그것을 씁니다. 반면 `time.Unix(...)` 으로 만든 값이나 `Round(0)`, JSON 으로 읽은 값에는 단조 시계가 없습니다. 직렬화하면 단조 값은 사라지므로 "프로세스 안에서 경과 시간 측정" 용도로만 믿으세요.
- **Duration 출력은 사람용.** `Duration.String()` 은 `1.5s`, `2m0s` 같은 형태입니다. 로그에는 좋지만 API 응답 필드로는 단위가 모호합니다. 외부에 노출할 때는 필드 이름에 단위를 넣거나(`timeout_ms`) 정수 밀리초로 바꾸세요.
- **time.Local 은 실행 환경에 달려 있다.** `time.Now()` 가 돌려주는 값의 시간대는 서버 설정(예: TZ 환경 변수)에 따라 달라집니다. 개발 노트북에서 맞던 출력이 컨테이너에서 달라지는 흔한 원인입니다. 저장·전송은 UTC 로 통일하세요.
- **Sleep 대신 타이머와 컨텍스트.** `time.Sleep` 은 취소할 수 없습니다. 취소가 필요한 대기는 `select` 에서 `ctx.Done()` 과 `time.After` 를 함께 기다리세요. 반복문 안에서 `time.After` 를 매번 만들면 타이머가 쌓이므로, 반복이 잦다면 `time.NewTimer` 나 `time.Ticker` 를 재사용하세요.
- **Go 버전에 따라 타이머 동작이 달라졌다.** 최근 버전은 타이머·Ticker 의 정리 방식이 개선되었습니다. 옛 글의 `Stop` 후 채널 비우기 관용구는 버전에 따라 필요 여부가 다르니 사용하는 `go.mod` 의 `go` 버전과 공식 문서를 확인하세요.

## 코드로 확인하기

`go run .` 의 출력은 네 구역입니다.

1. **Duration 단위.** 실수 버전은 5나노초를 뜻하는 문자열이 찍히고, 고친 버전은 5초입니다. 같은 숫자 5 라도 곱한 상수에 따라 의미가 다릅니다. `1500ms` 는 `1.5s` 로 출력됩니다.
2. **레이아웃.** `YYYY-MM-DD` 는 파싱 에러를 내고 `2006-01-02` 는 성공합니다. `2024-02-30` 같은 없는 날짜는 에러가 납니다. 한국식 출력은 기준 시각의 숫자 사이에 한글을 섞어 만든 것입니다.
3. **시간대.** 같은 문자열 `2024-03-01 09:00` 을 UTC 로 해석한 값과 서울로 해석한 값의 차이가 9시간으로 찍힙니다. `In` 으로 바꾼 값은 순간은 같고 표현만 다릅니다.
4. **단조 시계.** `time.Now()` 는 단조 시계가 있고 `Round(0)` 은 제거하며, 같은 순간인데도 `==` 는 false, `Equal` 은 true 입니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. 설정값 변환(테이블 주도), 날짜 파싱 성공·실패, UTC 와 서울의 9시간 차이, 단조 시계 제거 후 `Equal` 이 true 인지를 확인합니다. 현재 시각에 의존하는 단정은 없습니다.

## 연습 문제

1. `time.ParseDuration` 으로 `"1h30m"` 을 읽어 몇 분인지 `Minutes()` 로 출력해 보세요. (힌트: 반환값은 `Duration` 과 `error` 입니다.)
2. 두 날짜 문자열 `2024-03-01` 과 `2024-12-25` 사이의 일수를 구하는 함수를 쓰세요. UTC 로 파싱한 뒤 `Sub` 를 쓰고 `Hours()` 를 24 로 나누면 됩니다. (힌트: 일광절약시간이 있는 시간대에서 이 방법이 왜 어긋날 수 있는지도 생각해 보세요.)
3. `time.Time` 을 map 키로 쓰는 코드가 같은 순간을 다른 키로 취급하는 상황을 직접 만들고, `UTC().Round(0)` 정규화로 고쳐 보세요. (힌트: `In` 으로 시간대를 바꾼 같은 순간 두 값을 키로 넣어 보세요.)

## 더 읽기

- 공식 문서: https://pkg.go.dev/time
- Go 블로그, 단조 시계 설계 배경은 위 문서의 "Monotonic Clocks" 절
- 시간대 데이터 내장: https://pkg.go.dev/time/tzdata
- context 와 타임아웃: https://pkg.go.dev/context