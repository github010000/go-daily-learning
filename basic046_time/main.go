package main

import (
	"fmt"
	"strings"
	"time"
	// 서버·컨테이너에 시간대 데이터베이스가 없어도 LoadLocation 이 동작하도록
	// 바이너리에 tzdata 를 내장합니다. (크기가 조금 늘어나는 대신 환경 의존이 사라집니다)
	_ "time/tzdata"
)

// 날짜+시간 파싱에 공통으로 쓰는 레이아웃.
// Go 는 YYYY 같은 기호 대신 "기준 시각" 2006-01-02 15:04:05 의 각 숫자를 자리표시자로 씁니다.
const dateTimeLayout = "2006-01-02 15:04"

// ---------- 1. Duration 단위 ----------

// wrongTimeout 은 초심자가 "5초"라고 생각하고 쓰는 값입니다. 실제로는 5나노초.
func wrongTimeout() time.Duration {
	return time.Duration(5)
}

// rightTimeout 은 단위 상수를 곱해 의도를 코드에 드러냅니다.
func rightTimeout() time.Duration {
	return 5 * time.Second
}

// timeoutFromConfig 는 설정 파일에서 읽은 int 초 값을 Duration 으로 바꿉니다.
// int 와 Duration 은 서로 다른 타입이라 변환을 명시해야 합니다.
func timeoutFromConfig(seconds int) time.Duration {
	return time.Duration(seconds) * time.Second
}

func demoDuration() {
	fmt.Println("== 1. Duration 단위 ==")
	fmt.Println("실수 버전 time.Duration(5):", wrongTimeout())
	fmt.Println("고친 버전 5 * time.Second:", rightTimeout())
	fmt.Println("설정값 3 을 변환:", timeoutFromConfig(3))
	d := 1500 * time.Millisecond
	fmt.Println("1500ms 의 String():", d, "/ Seconds():", d.Seconds())
}

// ---------- 2. 레이아웃 ----------

// parseWrongLayout 은 다른 언어 습관대로 YYYY-MM-DD 를 레이아웃으로 씁니다.
func parseWrongLayout(s string) error {
	_, err := time.Parse("YYYY-MM-DD", s)
	return err
}

// parseDate 는 기준 시각의 숫자로 쓴 올바른 레이아웃을 씁니다.
func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func formatKorean(t time.Time) string {
	return t.Format("2006년 01월 02일 15:04:05")
}

func demoLayout() {
	fmt.Println("== 2. 레이아웃 ==")
	fmt.Println("실수 버전 에러:", parseWrongLayout("2024-03-01"))
	t, err := parseDate("2024-03-01")
	fmt.Println("고친 버전:", t.Format(time.RFC3339), "err =", err)
	_, err = parseDate("2024-02-30")
	fmt.Println("존재하지 않는 날짜 에러:", err)
	fmt.Println("한국식 출력:", formatKorean(time.Date(2024, 3, 1, 9, 5, 7, 0, time.UTC)))
}

// ---------- 3. 시간대 ----------

// parseAsUTC 는 time.Parse 가 시간대 정보가 없는 문자열을 UTC 로 해석하는 것을 이용합니다.
// "서울 시각" 문자열에 쓰면 9시간 어긋난 순간이 됩니다.
func parseAsUTC(s string) (time.Time, error) {
	return time.Parse(dateTimeLayout, s)
}

// parseInSeoul 은 같은 문자열을 서울 시각으로 해석합니다.
func parseInSeoul(s string) (time.Time, error) {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return time.Time{}, err
	}
	return time.ParseInLocation(dateTimeLayout, s, loc)
}

// toSeoul 은 같은 순간을 서울 벽시계로 보여 줍니다. 순간은 그대로, 표현만 바뀝니다.
func toSeoul(t time.Time) (string, error) {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return "", err
	}
	return t.In(loc).Format(dateTimeLayout), nil
}

func demoLocation() {
	fmt.Println("== 3. 시간대 ==")
	wrong, _ := parseAsUTC("2024-03-01 09:00")
	right, err := parseInSeoul("2024-03-01 09:00")
	if err != nil {
		fmt.Println("시간대 로드 실패:", err)
		return
	}
	fmt.Println("실수 버전 (UTC 로 해석):", wrong)
	fmt.Println("고친 버전 (서울로 해석):", right)
	fmt.Println("두 순간의 차이:", wrong.Sub(right))
	s, _ := toSeoul(time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC))
	fmt.Println("UTC 자정을 서울로 변환:", s)
}

// ---------- 4. 단조 시계 ----------

// hasMonotonic 은 String() 출력에 단조 시계 값(m=+...)이 붙어 있는지 봅니다.
func hasMonotonic(t time.Time) bool {
	return strings.Contains(t.String(), "m=")
}

// monotonicReport 는 time.Now() 와 Round(0) 으로 단조 시계를 떼어 낸 값을 비교합니다.
func monotonicReport() (nowHas, strippedHas, sameByOp, sameByEqual bool) {
	now := time.Now()
	stripped := now.Round(0) // 벽시계 값은 같고 단조 시계만 제거
	return hasMonotonic(now), hasMonotonic(stripped), now == stripped, now.Equal(stripped)
}

func demoMonotonic() {
	fmt.Println("== 4. 단조 시계 ==")
	nowHas, strippedHas, sameByOp, sameByEqual := monotonicReport()
	fmt.Println("time.Now() 에 단조 시계 있음:", nowHas)
	fmt.Println("Round(0) 후 단조 시계 있음:", strippedHas)
	fmt.Println("실수 버전 now == stripped:", sameByOp)
	fmt.Println("고친 버전 now.Equal(stripped):", sameByEqual)
	start := time.Now()
	elapsed := time.Since(start) // 단조 시계로 계산되어 벽시계 조정에 흔들리지 않음
	fmt.Println("경과 시간이 음수가 아님:", elapsed >= 0)
}

func main() {
	demoDuration()
	demoLayout()
	demoLocation()
	demoMonotonic()
}