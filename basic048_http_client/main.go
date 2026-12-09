package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// trackedBody 는 Close 가 불렸는지 기록하는 가짜 응답 본문이다.
// 진짜 서버에서는 Close 를 빼먹으면 연결이 반환되지 않는데,
// 가짜 환경에서는 그 사실을 눈으로 볼 수 없으므로 직접 센다.
type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

type fakeReply struct {
	status int
	body   string
}

// fakeTransport 는 http.RoundTripper 를 구현한다.
// http.Client 는 실제 전송을 Transport 에 맡기므로, 이것만 바꿔 끼우면
// 포트를 열지 않고도 Client 의 동작(타임아웃, 상태 코드 처리)을 그대로 시험할 수 있다.
type fakeTransport struct {
	routes map[string]fakeReply
	bodies []*trackedBody
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path == "/slow" {
		// 응답하지 않는 서버를 흉내 낸다. Client 가 컨텍스트를 취소해 주기를 기다린다.
		// time.After 는 타임아웃이 안 먹혔을 때 시연이 영원히 멈추지 않게 하는 안전장치다.
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(2 * time.Second):
			return nil, errors.New("가짜 서버: 타임아웃이 동작하지 않았다")
		}
	}
	reply, ok := f.routes[req.URL.Path]
	if !ok {
		reply = fakeReply{status: 404, body: "no such page"}
	}
	b := &trackedBody{Reader: strings.NewReader(reply.body)}
	f.bodies = append(f.bodies, b)
	return &http.Response{
		StatusCode: reply.status,
		Status:     fmt.Sprintf("%d %s", reply.status, http.StatusText(reply.status)),
		Header:     make(http.Header),
		Body:       b,
		Request:    req,
	}, nil
}

// unclosed 는 아직 Close 되지 않은 본문의 수를 센다.
func (f *fakeTransport) unclosed() int {
	n := 0
	for _, b := range f.bodies {
		if !b.closed {
			n++
		}
	}
	return n
}

func newFake() *fakeTransport {
	return &fakeTransport{routes: map[string]fakeReply{
		"/ok":    {200, "hello"},
		"/error": {500, "internal failure"},
	}}
}

// fetchBad 는 초심자가 흔히 쓰는 형태다.
// err 만 보고, 상태 코드를 확인하지 않고, Body 를 닫지 않는다.
func fetchBad(c *http.Client, rawURL string) (string, error) {
	resp, err := c.Get(rawURL)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(resp.Body)
	return string(data), err
}

// fetchGood 은 err 확인 직후 defer Close 를 걸고, 상태 코드를 직접 검사한다.
// Go 는 404 나 500 을 err 로 바꿔 주지 않는다. 전송이 성공했으면 err 는 nil 이다.
func fetchGood(c *http.Client, rawURL string) (string, error) {
	resp, err := c.Get(rawURL)
	if err != nil {
		return "", fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// 연결 재사용을 위해 남은 본문을 조금 비워 준다. 상한을 두어 거대한 본문에 끌려가지 않게 한다.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("GET %s: 예상치 못한 상태 %s", rawURL, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("본문 읽기: %w", err)
	}
	return string(data), nil
}

// isTimeout 은 err 가 타임아웃 때문인지 판별한다.
func isTimeout(err error) bool {
	var ue *url.Error
	return errors.As(err, &ue) && ue.Timeout()
}

func demoDefaultTimeout() {
	fmt.Println("== 1. 기본 클라이언트의 타임아웃 ==")
	fmt.Println("http.DefaultClient.Timeout =", http.DefaultClient.Timeout, "(0s 는 제한 없음)")
}

func demoStatus() {
	fmt.Println("== 2. 상태 코드 확인 ==")
	client := &http.Client{Transport: newFake(), Timeout: time.Second}

	body, err := fetchBad(client, "http://fake/missing")
	fmt.Printf("실수 버전: body=%q err=%v  <- 404 인데 성공처럼 보인다\n", body, err)

	_, err = fetchGood(client, "http://fake/missing")
	fmt.Println("고친 버전:", err)
	body, err = fetchGood(client, "http://fake/ok")
	fmt.Printf("고친 버전(정상): body=%q err=%v\n", body, err)
}

func demoClose() {
	fmt.Println("== 3. Body 닫기 ==")
	bad := newFake()
	client := &http.Client{Transport: bad}
	for range 3 {
		_, _ = fetchBad(client, "http://fake/ok")
	}
	fmt.Println("실수 버전: 닫히지 않은 Body 수 =", bad.unclosed())

	good := newFake()
	client = &http.Client{Transport: good}
	for range 3 {
		_, _ = fetchGood(client, "http://fake/ok")
		_, _ = fetchGood(client, "http://fake/error")
	}
	fmt.Println("고친 버전: 닫히지 않은 Body 수 =", good.unclosed())
}

func demoTimeout() {
	fmt.Println("== 4. 타임아웃 설정 ==")
	client := &http.Client{Transport: newFake(), Timeout: 50 * time.Millisecond}
	start := time.Now()
	_, err := fetchGood(client, "http://fake/slow")
	fmt.Println("에러:", err)
	fmt.Println("타임아웃 에러인가:", isTimeout(err))
	fmt.Println("2초를 기다리지 않고 끊었나:", time.Since(start) < time.Second)
}

func main() {
	demoDefaultTimeout()
	demoStatus()
	demoClose()
	demoTimeout()
}