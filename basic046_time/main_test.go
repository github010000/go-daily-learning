package main

import (
	"testing"
	"time"
)

// 설정값(int 초)이 올바른 Duration 으로 바뀌는지 검증합니다.
// 단위를 곱하는 실수가 가장 흔하므로 여러 값을 테이블로 확인합니다.
func TestTimeoutFromConfig(t *testing.T) {
	tests := []struct {
		name    string
		seconds int
		want    time.Duration
	}{
		{"영", 0, 0},
		{"3초", 3, 3 * time.Second},
		{"90초", 90, 90 * time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := timeoutFromConfig(tc.seconds); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
	if rightTimeout() != 5*time.Second {
		t.Errorf("rightTimeout 은 5초여야 합니다: %v", rightTimeout())
	}
}

// 기준 시각 레이아웃으로 날짜를 파싱하고, 잘못된 입력은 에러를 내는지 검증합니다.
func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
		year    int
		month   time.Month
		day     int
	}{
		{"정상", "2024-03-01", false, 2024, time.March, 1},
		{"윤day", "2024-02-29", false, 2024, time.February, 29},
		{"없는 날짜", "2024-02-30", true, 0, 0, 0},
		{"형식 오류", "2024/03/01", true, 0, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDate(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got.Year() != tc.year || got.Month() != tc.month || got.Day() != tc.day {
				t.Errorf("got %v", got)
			}
		})
	}
	if err := parseWrongLayout("2024-03-01"); err == nil {
		t.Error("YYYY-MM-DD 레이아웃은 에러여야 합니다")
	}
}

// 같은 문자열이라도 UTC 와 서울로 해석하면 정확히 9시간 차이가 나는지,
// 그리고 In 변환은 순간을 바꾸지 않고 표현만 바꾸는지 검증합니다.
func TestLocation(t *testing.T) {
	utc, err := parseAsUTC("2024-03-01 09:00")
	if err != nil {
		t.Fatal(err)
	}
	seoul, err := parseInSeoul("2024-03-01 09:00")
	if err != nil {
		t.Fatal(err)
	}
	if got := utc.Sub(seoul); got != 9*time.Hour {
		t.Errorf("차이 = %v, want 9h", got)
	}
	s, err := toSeoul(time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if s != "2024-03-01 09:00" {
		t.Errorf("toSeoul = %q", s)
	}
}

// time.Now() 에는 단조 시계가 있고 Round(0) 이 제거하며,
// Equal 은 둘을 같은 순간으로 본다는 것을 검증합니다.
func TestMonotonic(t *testing.T) {
	nowHas, strippedHas, _, sameByEqual := monotonicReport()
	if !nowHas {
		t.Error("time.Now() 는 단조 시계를 가져야 합니다")
	}
	if strippedHas {
		t.Error("Round(0) 후에는 단조 시계가 없어야 합니다")
	}
	if !sameByEqual {
		t.Error("Equal 은 true 여야 합니다")
	}
}