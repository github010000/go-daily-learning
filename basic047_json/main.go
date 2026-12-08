package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// User 는 API 로 내보내는 사용자입니다.
// 태그로 JSON 키 이름과 동작을 정하는 이유: Go 필드는 대문자로 시작해야 하지만
// 외부 API 의 키는 보통 소문자 snake_case 이기 때문입니다.
type User struct {
	Name     string   `json:"name"`
	Email    string   `json:"email,omitempty"`
	Password string   `json:"-"` // 공개 필드지만 절대 내보내지 않음
	Tags     []string `json:"tags,omitempty"`
}

// LowerUser 는 초심자가 흔히 만드는 구조체입니다. 필드가 전부 소문자라서
// encoding/json 이 (패키지 밖에서는) 접근할 수 없어 아무것도 인코딩하지 못합니다.
type LowerUser struct {
	name string
	age  int
}

// ScoreBad 는 0 이 "값 없음" 이 아니라 "진짜 0점" 인데도 omitempty 가 지워 버립니다.
type ScoreBad struct {
	Name  string `json:"name"`
	Score int    `json:"score,omitempty"`
}

// ScoreFixed 는 포인터로 "없음(nil)" 과 "0" 을 구분합니다.
type ScoreFixed struct {
	Name  string `json:"name"`
	Score *int   `json:"score,omitempty"`
}

// encodeUser 는 User 를 JSON 문자열로 바꿉니다.
func encodeUser(u User) (string, error) {
	b, err := json.Marshal(u)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// encodeLowerUser 는 실수 버전: 비공개 필드는 조용히 무시되어 "{}" 가 나옵니다.
func encodeLowerUser() string {
	b, _ := json.Marshal(LowerUser{name: "kim", age: 20})
	return string(b)
}

// encodeScoreBad 는 실수 버전: 0 점이 사라집니다.
func encodeScoreBad(score int) string {
	b, _ := json.Marshal(ScoreBad{Name: "lee", Score: score})
	return string(b)
}

// encodeScoreFixed 는 고친 버전: nil 이면 생략, 0 을 가리키면 "score":0 으로 나옵니다.
func encodeScoreFixed(score *int) string {
	b, _ := json.Marshal(ScoreFixed{Name: "lee", Score: score})
	return string(b)
}

// decodeAny 는 구조를 모를 때 map[string]any 로 읽습니다.
// 이때 JSON 숫자는 전부 float64 가 됩니다.
func decodeAny(s string) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, err
	}
	return m, nil
}

// decodeWithNumber 는 고친 버전: UseNumber 로 숫자를 json.Number(문자열 기반)로 받습니다.
// float64 로 바뀌지 않으므로 큰 정수도 정확합니다.
func decodeWithNumber(s string) (map[string]any, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

// idViaFloat 는 실수 버전: float64 를 거쳐 int64 로 바꾸면 2의 53제곱 넘는 정수가 깨집니다.
func idViaFloat(s string) (int64, error) {
	m, err := decodeAny(s)
	if err != nil {
		return 0, err
	}
	f, ok := m["id"].(float64)
	if !ok {
		return 0, fmt.Errorf("id 가 float64 가 아님: %T", m["id"])
	}
	return int64(f), nil
}

// idViaNumber 는 고친 버전입니다.
func idViaNumber(s string) (int64, error) {
	m, err := decodeWithNumber(s)
	if err != nil {
		return 0, err
	}
	n, ok := m["id"].(json.Number)
	if !ok {
		return 0, fmt.Errorf("id 가 json.Number 가 아님: %T", m["id"])
	}
	return n.Int64()
}

// cityOf 는 중첩 JSON 을 타입 단언으로 따라 내려갑니다.
// 객체는 map[string]any, 배열은 []any 로 온다는 점을 기억하세요.
func cityOf(m map[string]any) (string, bool) {
	addr, ok := m["address"].(map[string]any)
	if !ok {
		return "", false
	}
	city, ok := addr["city"].(string)
	return city, ok
}

// decodeIntoValue 는 실수 버전: 포인터가 아닌 값을 넘기면 에러가 납니다.
// 같은 실수를 리터럴로 쓰면 go vet 이 먼저 잡아 주지만, 인터페이스 변수에
// 담아 넘기면 vet 이 못 잡고 실행 시점에야 에러가 드러납니다. 그 차이를 보여 주려는 시연입니다.
func decodeIntoValue(s string) error {
	var u User
	var target any = u // 값 복사본이 담김 (&u 여야 함)
	return json.Unmarshal([]byte(s), target)
}

// decodeIntoPointer 는 고친 버전: 포인터를 넘겨야 값을 채울 수 있습니다.
func decodeIntoPointer(s string) (User, error) {
	var u User
	err := json.Unmarshal([]byte(s), &u)
	return u, err
}

// decodeStrict 는 모르는 필드가 있으면 에러를 내는 디코더입니다(오타 탐지용).
func decodeStrict(s string) (User, error) {
	var u User
	dec := json.NewDecoder(bytes.NewReader([]byte(s)))
	dec.DisallowUnknownFields()
	err := dec.Decode(&u)
	return u, err
}

func demoEncode() {
	fmt.Println("== 인코딩 ==")
	s, _ := encodeUser(User{Name: "kim", Email: "kim@example.com", Password: "secret"})
	fmt.Println("Password 는 json:\"-\" 라서 빠짐:", s)
	s, _ = encodeUser(User{Name: "park"})
	fmt.Println("빈 값은 omitempty 로 생략:", s)
	fmt.Println("실수 버전(소문자 필드):", encodeLowerUser())
}

func demoOmitempty() {
	fmt.Println("== omitempty 와 0 ==")
	zero := 0
	fmt.Println("실수 버전(0점):", encodeScoreBad(0))
	fmt.Println("고친 버전(0점):", encodeScoreFixed(&zero))
	fmt.Println("고친 버전(미응시 nil):", encodeScoreFixed(nil))
}

func demoDecode() {
	fmt.Println("== 디코딩 ==")
	src := `{"name":"kim","age":30,"address":{"city":"Seoul"},"tags":["a","b"]}`
	m, _ := decodeAny(src)
	fmt.Printf("age 의 타입: %T, tags 의 타입: %T\n", m["age"], m["tags"])
	city, ok := cityOf(m)
	fmt.Println("중첩 값 읽기:", city, ok)

	big := `{"id":9007199254740993}`
	f, _ := idViaFloat(big)
	n, _ := idViaNumber(big)
	fmt.Println("실수 버전(float64 경유):", f)
	fmt.Println("고친 버전(json.Number):", n)
}

func demoErrors() {
	fmt.Println("== 에러 ==")
	fmt.Println("실수 버전(값을 넘긴 Unmarshal):", decodeIntoValue(`{"name":"x"}`))
	u, err := decodeIntoPointer(`{"name":"x"}`)
	fmt.Println("고친 버전(포인터):", u.Name, err)
	_, err = decodeStrict(`{"name":"x","nmae":"오타"}`)
	fmt.Println("DisallowUnknownFields:", err)
}

func main() {
	demoEncode()
	demoOmitempty()
	demoDecode()
	demoErrors()
}