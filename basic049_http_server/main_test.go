package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// GET /items/{id} 의 상태 코드를 표로 검증합니다.
// 정상·없는 id·숫자가 아닌 id·등록되지 않은 경로를 한 번에 확인합니다.
func TestGetItem(t *testing.T) {
	mux := NewMux(NewStore())
	tests := []struct {
		name   string
		target string
		want   int
	}{
		{"존재하는 항목", "/items/1", http.StatusOK},
		{"없는 항목", "/items/99", http.StatusNotFound},
		{"숫자가 아닌 id", "/items/abc", http.StatusBadRequest},
		{"등록 안 된 경로", "/nope", http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(mux, "GET", tc.target, "")
			if rec.Code != tc.want {
				t.Fatalf("상태 코드 = %d, 기대 %d (본문 %q)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

// 경로 와일드카드 {id} 가 PathValue 로 핸들러에 전달되는지,
// JSON 본문이 올바른지 확인합니다.
func TestGetItemBody(t *testing.T) {
	rec := do(NewMux(NewStore()), "GET", "/items/2", "")
	var it Item
	if err := json.Unmarshal(rec.Body.Bytes(), &it); err != nil {
		t.Fatalf("JSON 해석 실패: %v", err)
	}
	if it.ID != 2 || it.Name != "배" {
		t.Fatalf("항목 = %+v", it)
	}
}

// POST 로 만든 항목이 201 로 응답하고, 이어서 GET 으로 조회되며,
// /items/latest 가 {id} 패턴보다 우선하는지 확인합니다.
func TestCreateAndLatest(t *testing.T) {
	mux := NewMux(NewStore())
	rec := do(mux, "POST", "/items", `{"name":"포도"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST 상태 = %d", rec.Code)
	}
	var created Item
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	got := do(mux, "GET", "/items/latest", "")
	var latest Item
	if err := json.Unmarshal(got.Body.Bytes(), &latest); err != nil {
		t.Fatal(err)
	}
	if latest != created || latest.Name != "포도" {
		t.Fatalf("latest = %+v, created = %+v", latest, created)
	}
}

// 잘못된 본문은 400 이어야 하고, 허용되지 않는 메서드는 405 여야 합니다.
func TestBadRequestAndMethod(t *testing.T) {
	mux := NewMux(NewStore())
	tests := []struct {
		name, method, target, body string
		want                       int
	}{
		{"빈 name", "POST", "/items", `{"name":""}`, http.StatusBadRequest},
		{"깨진 JSON", "POST", "/items", `{`, http.StatusBadRequest},
		{"GET 전용 경로에 POST", "POST", "/items/1", "", http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(mux, tc.method, tc.target, tc.body)
			if rec.Code != tc.want {
				t.Fatalf("상태 코드 = %d, 기대 %d", rec.Code, tc.want)
			}
		})
	}
}