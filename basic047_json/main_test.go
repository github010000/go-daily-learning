package main

import (
	"encoding/json"
	"testing"
)

// 태그(키 이름, omitempty, "-")가 의도대로 적용되는지 테이블로 검증합니다.
func TestEncodeUser(t *testing.T) {
	tests := []struct {
		name string
		in   User
		want string
	}{
		{"이름만", User{Name: "kim"}, `{"name":"kim"}`},
		{"비밀번호 제외", User{Name: "kim", Email: "a@b.c", Password: "pw"}, `{"name":"kim","email":"a@b.c"}`},
		{"태그 포함", User{Name: "kim", Tags: []string{"go"}}, `{"name":"kim","tags":["go"]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := encodeUser(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

// 포인터를 쓰면 0 과 "없음" 을 구분할 수 있음을 검증합니다.
func TestScoreFixed(t *testing.T) {
	zero := 0
	if got, want := encodeScoreFixed(&zero), `{"name":"lee","score":0}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, want := encodeScoreFixed(nil), `{"name":"lee"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// map[string]any 로 읽으면 숫자가 float64 인지, 중첩 값을 읽을 수 있는지 검증합니다.
func TestDecodeAny(t *testing.T) {
	m, err := decodeAny(`{"age":30,"address":{"city":"Seoul"}}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m["age"].(float64); !ok {
		t.Errorf("age 타입 = %T, float64 기대", m["age"])
	}
	if city, ok := cityOf(m); !ok || city != "Seoul" {
		t.Errorf("cityOf = %q, %v", city, ok)
	}
	if _, ok := cityOf(map[string]any{}); ok {
		t.Error("address 가 없으면 ok 는 false 여야 함")
	}
}

// json.Number 를 쓰면 float64 로 표현 못 하는 큰 정수도 정확히 읽는지 검증합니다.
func TestIDViaNumber(t *testing.T) {
	got, err := idViaNumber(`{"id":9007199254740993}`)
	if err != nil {
		t.Fatal(err)
	}
	if got != 9007199254740993 {
		t.Errorf("got %d", got)
	}
	m, _ := decodeWithNumber(`{"id":5}`)
	if _, ok := m["id"].(json.Number); !ok {
		t.Errorf("id 타입 = %T", m["id"])
	}
}

// 오타 필드는 엄격 모드에서 에러, 정상 입력은 통과하는지 검증합니다.
func TestDecodeStrict(t *testing.T) {
	if _, err := decodeStrict(`{"name":"x","nmae":"y"}`); err == nil {
		t.Error("모르는 필드는 에러여야 함")
	}
	u, err := decodeStrict(`{"name":"x","email":"e"}`)
	if err != nil || u.Name != "x" || u.Email != "e" {
		t.Errorf("u=%+v err=%v", u, err)
	}
}

// 포인터를 넘기면 값이 채워지고, 값을 넘기면 에러가 나는지 검증합니다.
func TestDecodeIntoPointer(t *testing.T) {
	u, err := decodeIntoPointer(`{"name":"kim","email":"k@e.c"}`)
	if err != nil || u.Name != "kim" || u.Email != "k@e.c" {
		t.Errorf("u=%+v err=%v", u, err)
	}
	if decodeIntoValue(`{"name":"x"}`) == nil {
		t.Error("비포인터 Unmarshal 은 에러여야 함")
	}
}