package main

import (
	"net/http"
	"testing"
	"time"
)

// 상태 코드별로 fetchGood 이 성공/실패를 올바르게 가르는지 검증한다.
// 404, 500 은 전송 자체는 성공이므로 Go 가 알려 주지 않는다. 우리 코드가 직접 걸러야 한다.
// 또 어느 경로로 반환하든 Body 가 닫혔는지도 함께 확인한다.
func TestFetchGoodStatus(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    string
		wantErr bool
	}{
		{"정상 200", "/ok", "hello", false},
		{"서버 오류 500", "/error", "", true},
		{"없는 경로 404", "/missing", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ft := newFake()
			client := &http.Client{Transport: ft, Timeout: time.Second}
			got, err := fetchGood(client, "http://fake"+tc.path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("body = %q, want %q", got, tc.want)
			}
			if n := ft.unclosed(); n != 0 {
				t.Errorf("닫히지 않은 Body 가 %d 개 있다", n)
			}
		})
	}
}

// Client.Timeout 이 응답 없는 서버를 끊어 주는지 검증한다.
// 시간을 재서 단정하지 않고, 에러가 타임아웃으로 분류되는지만 본다.
func TestFetchGoodTimeout(t *testing.T) {
	client := &http.Client{Transport: newFake(), Timeout: 50 * time.Millisecond}
	_, err := fetchGood(client, "http://fake/slow")
	if err == nil {
		t.Fatal("타임아웃 에러가 나와야 한다")
	}
	if !isTimeout(err) {
		t.Errorf("타임아웃으로 분류되지 않음: %v", err)
	}
}

// http.DefaultClient 에 타임아웃이 없다는 사실 자체를 고정해 둔다.
// 이 값이 0 이라는 점이 이 주제의 출발점이다.
func TestDefaultClientHasNoTimeout(t *testing.T) {
	if http.DefaultClient.Timeout != 0 {
		t.Errorf("DefaultClient.Timeout = %v, 0 이어야 한다", http.DefaultClient.Timeout)
	}
}