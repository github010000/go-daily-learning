package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

// Item 은 이 예제가 다루는 자원입니다.
type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Store 는 메모리 저장소입니다. 서버에서는 요청마다 고루틴이 따로 돌기 때문에
// 공유 map 은 반드시 뮤텍스로 보호해야 합니다.
type Store struct {
	mu     sync.Mutex
	items  map[int]Item
	nextID int
}

func NewStore() *Store {
	return &Store{
		items:  map[int]Item{1: {1, "사과"}, 2: {2, "배"}},
		nextID: 3,
	}
}

func (s *Store) get(id int) (Item, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	return it, ok
}

func (s *Store) add(name string) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	it := Item{ID: s.nextID, Name: name}
	s.items[it.ID] = it
	s.nextID++
	return it
}

func (s *Store) latest() Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items[s.nextID-1]
}

// writeJSON 은 헤더 -> 상태 코드 -> 본문 순서를 지킵니다.
// WriteHeader 나 Write 를 한 번 부르면 이후의 헤더 변경은 무시되기 때문입니다.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (s *Store) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id 는 숫자여야 합니다", http.StatusBadRequest)
		return // http.Error 는 함수를 끝내 주지 않으므로 return 이 필수입니다
	}
	it, ok := s.get(id)
	if !ok {
		http.Error(w, "없는 항목입니다", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *Store) handleLatest(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.latest())
}

func (s *Store) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		http.Error(w, "name 이 필요합니다", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, s.add(in.Name))
}

// NewMux 는 라우팅 표를 만듭니다. 테스트가 같은 표를 쓰도록 함수로 분리했습니다.
func NewMux(s *Store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", s.handleGet)
	mux.HandleFunc("GET /items/latest", s.handleLatest) // 더 구체적인 패턴이 이깁니다
	mux.HandleFunc("POST /items", s.handleCreate)
	return mux
}

// do 는 포트를 열지 않고 핸들러에 요청을 직접 넣습니다.
func do(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func show(label string, rec *httptest.ResponseRecorder) {
	fmt.Printf("%s -> %d %q\n", label, rec.Code, strings.TrimSpace(rec.Body.String()))
}

func demoBasic() {
	fmt.Println("== 기본 사용 ==")
	mux := NewMux(NewStore())
	show("GET /items/1", do(mux, "GET", "/items/1", ""))
	show("GET /items/99", do(mux, "GET", "/items/99", ""))
	show("GET /items/abc", do(mux, "GET", "/items/abc", ""))
	show("POST /items", do(mux, "POST", "/items", `{"name":"포도"}`))
	show("GET /items/latest", do(mux, "GET", "/items/latest", ""))
	show("GET /nope", do(mux, "GET", "/nope", ""))
}

// 실수 1: http.Error 뒤에 return 을 빼먹은 핸들러
func buggyGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id 는 숫자여야 합니다", http.StatusBadRequest)
	}
	fmt.Fprintf(w, "id=%d 처리 계속\n", id)
}

func demoMissingReturn() {
	fmt.Println("== 실수 1: return 누락 ==")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", buggyGet)
	show("실수 버전", do(mux, "GET", "/items/abc", ""))
	show("고친 버전", do(NewMux(NewStore()), "GET", "/items/abc", ""))
}

// 실수 2: 메서드 없는 옛 방식 패턴은 모든 메서드를 받아 버립니다
func demoMethodless() {
	fmt.Println("== 실수 2: 메서드 없는 패턴 ==")
	old := http.NewServeMux()
	old.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "삭제 처리됨?")
	})
	show("실수 버전 POST /items/1", do(old, "POST", "/items/1", ""))
	fixed := do(NewMux(NewStore()), "POST", "/items/1", "")
	show("고친 버전 POST /items/1", fixed)
	fmt.Println("고친 버전 Allow 헤더:", fixed.Header().Get("Allow"))
}

// 실수 3: Write 이후에 WriteHeader 를 부르면 상태 코드는 이미 200 으로 굳었습니다
func buggyStatus(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "없는 항목입니다")
	w.WriteHeader(http.StatusNotFound)
}

func fixedStatus(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, "없는 항목입니다")
}

func demoLateStatus() {
	fmt.Println("== 실수 3: 상태 코드는 본문보다 먼저 ==")
	show("실수 버전", do(http.HandlerFunc(buggyStatus), "GET", "/", ""))
	show("고친 버전", do(http.HandlerFunc(fixedStatus), "GET", "/", ""))
}

func main() {
	demoBasic()
	demoMissingReturn()
	demoMethodless()
	demoLateStatus()
}