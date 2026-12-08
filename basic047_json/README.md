## 한 줄 요약

`encoding/json` 은 **대문자로 시작하는 공개 필드만** 다루고, 키 이름과 생략 규칙은 struct 태그로 정하며, 구조를 모르는 JSON 은 `map[string]any` 로 읽되 숫자는 전부 `float64` 로 온다.

## 왜 필요한가

JSON 은 서비스 사이에서 데이터를 주고받는 가장 흔한 형식입니다. Python 은 `json.loads` 가 곧바로 dict 를 돌려주고, JavaScript 는 `JSON.parse` 가 객체를 돌려주며, 필드 이름과 키 이름이 같다는 전제로 움직입니다. Java 는 보통 Jackson 이나 Gson 같은 외부 라이브러리에 어노테이션(`@JsonProperty`)을 붙여 씁니다. 셋 다 "타입이 없는 덩어리" 로 먼저 읽는 길이 기본이거나, 외부 라이브러리가 필요합니다.

Go 는 표준 라이브러리에 `encoding/json` 을 넣고, 기본 경로를 **struct 로 읽고 쓰기** 로 잡았습니다. 이유는 두 가지입니다. 첫째, 컴파일 시점에 필드 타입이 정해지므로 "age 가 문자열로 왔다" 같은 문제가 `Unmarshal` 에서 에러로 드러납니다. 둘째, 키 이름을 바꾸는 방법으로 어노테이션 대신 struct 태그라는 문자열 메타데이터를 쓰고, 리플렉션으로 읽습니다. 대신 Go 는 "대문자로 시작해야 패키지 밖에서 보인다" 는 규칙이 있어서, 리플렉션을 쓰는 json 패키지는 **소문자 필드를 건드릴 수 없습니다.** 이것이 가장 먼저 만나는 함정입니다.

구조를 모를 때는 `map[string]any` 로 읽습니다. 이때 JSON 숫자는 정수든 실수든 전부 `float64` 가 됩니다. JSON 명세 자체가 정수와 실수를 구분하지 않고, `any` 에 담을 때 기본 타입을 하나로 정해야 하기 때문입니다. 아주 큰 정수 ID 를 이렇게 읽으면 값이 깨질 수 있어서, `json.Number` 라는 탈출구가 있습니다.

## 기본 사용

태그는 백틱 안에 `json:"키,옵션"` 형태로 씁니다.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Item struct {
	Name  string `json:"name"`
	Note  string `json:"note,omitempty"` // 빈 문자열이면 키 자체를 생략
	Token string `json:"-"`              // 절대 내보내지 않음
}

func main() {
	b, err := json.Marshal(Item{Name: "pen", Token: "secret"})
	fmt.Println(string(b), err)

	var it Item
	err = json.Unmarshal([]byte(`{"name":"book","note":"new"}`), &it)
	fmt.Println(it, err)
}
```

핵심은 세 가지입니다.

- `Marshal` 은 값을 받고, `Unmarshal` 은 **포인터** 를 받습니다. 채워 넣을 대상이어야 하기 때문입니다.
- `omitempty` 는 false, 0, nil 포인터, 빈 문자열, 길이 0 인 슬라이스와 맵을 "비었다" 고 봅니다.
- 구조를 모르면 `map[string]any` 로 읽고, 객체는 `map[string]any`, 배열은 `[]any` 로 타입 단언하며 내려갑니다.

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var m map[string]any
	if err := json.Unmarshal([]byte(`{"age":30,"tags":["a"]}`), &m); err != nil {
		fmt.Println(err)
		return
	}
	age, ok := m["age"].(float64) // int 가 아니라 float64
	fmt.Println(age, ok)
	fmt.Printf("%T\n", m["tags"])
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없어야 정상입니다. 비포인터를 `Unmarshal` 에 직접 넘기면 여기서 걸립니다.
- `go run .`: "실수 버전" 줄에서 소문자 필드가 `{}` 로 나오고 0점이 사라지는 것, "고친 버전" 줄에서 `"score":0` 이 남는 것을 보세요. `age 의 타입` 줄은 `float64` 여야 하고, 큰 ID 는 float64 경유 쪽만 끝자리가 달라집니다(`...993` 이 `...992` 로).
- `go test -v ./...`: `TestEncodeUser` 아래에 `t.Run` 하위 테스트 세 개가 PASS 로 나오는지 보세요.

## 실전에서는 이렇게 쓴다

**1. HTTP 핸들러에서 요청 본문 읽기.** 서버 코드에서는 `Unmarshal` 보다 `json.NewDecoder(r.Body).Decode(&req)` 가 더 흔합니다. 스트림을 바로 읽을 수 있고, 오타를 잡고 싶으면 `DisallowUnknownFields()` 를 붙입니다.

```go
package main

import (
	"encoding/json"
	"net/http"
)

type CreateReq struct {
	Title string `json:"title"`
}

func create(w http.ResponseWriter, r *http.Request) {
	var req CreateReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req)
}

func main() {
	http.HandleFunc("/create", create)
}
```

**2. 응답 구조체에서 선택 필드를 포인터로.** "없음" 과 "0" 을 구분해야 하는 PATCH 요청이나 설정 파일에서는 `*int`, `*bool` 에 `omitempty` 를 겹쳐 씁니다. 이 패턴은 쿠버네티스 API 타입 정의 등 많은 오픈소스에서 볼 수 있습니다.

**3. 일부만 해석하기.** 어떤 필드는 종류에 따라 모양이 다를 때 `json.RawMessage` 로 일단 원본 바이트를 붙잡아 두고, 종류를 확인한 뒤 다시 `Unmarshal` 합니다.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Envelope struct {
	Kind string          `json:"kind"`
	Data json.RawMessage `json:"data"`
}

func main() {
	var e Envelope
	err := json.Unmarshal([]byte(`{"kind":"point","data":{"x":1}}`), &e)
	fmt.Println(e.Kind, string(e.Data), err)
}
```

## 흔한 실수

### 소문자 필드로 구조체를 만든다

```go
// 틀린 코드
type LowerUser struct {
	name string
	age  int
}

b, _ := json.Marshal(LowerUser{name: "kim", age: 20})
fmt.Println(string(b))
```

출력은 `{}` 입니다. 에러도 경고도 없습니다. Go 에서 소문자로 시작하는 필드는 패키지 밖에서 보이지 않고, `encoding/json` 은 다른 패키지이기 때문에 조용히 건너뜁니다. 디코딩할 때도 같아서, 값이 채워지지 않은 채 에러 없이 지나갑니다.

```go
// 고친 코드
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}
```

필드는 대문자로 쓰고 JSON 키 이름은 태그로 소문자로 맞춥니다.

### Unmarshal 에 포인터가 아닌 값을 넘긴다

```go
// 틀린 코드
var u User
err := json.Unmarshal(data, u)
```

`go vet` 이 `call of Unmarshal passes non-pointer as second argument` 라고 알려 줍니다. vet 을 건너뛰면 실행 시 `json: Unmarshal(non-pointer main.User)` 라는 에러가 돌아옵니다. Go 는 값을 복사해서 넘기므로 복사본을 채워 봐야 원본에는 영향이 없기 때문에, 패키지가 아예 거부합니다. main.go 는 vet 을 통과시키려고 인터페이스 변수에 담아 넘기는데, 이렇게 하면 vet 이 못 잡고 실행 때만 드러난다는 점도 같이 보여 줍니다. 에러를 `_` 로 버리면 이 문제를 영영 놓칩니다.

```go
// 고친 코드
var u User
err := json.Unmarshal(data, &u)
if err != nil {
	// 에러는 반드시 확인
}
```

### omitempty 가 진짜 0 까지 지운다

```go
// 틀린 코드
type Score struct {
	Name  string `json:"name"`
	Score int    `json:"score,omitempty"`
}
// Score{Name: "lee", Score: 0} 은 {"name":"lee"} 로 나온다
```

0점을 받은 학생과 시험을 안 본 학생이 구분되지 않습니다. `omitempty` 는 "타입의 제로 값" 이면 생략하기 때문입니다. 받는 쪽에서는 키가 없으니 "점수 없음" 으로 읽습니다.

```go
// 고친 코드
type Score struct {
	Name  string `json:"name"`
	Score *int   `json:"score,omitempty"`
}
```

포인터는 `nil` 일 때만 생략되고, 0 을 가리키면 `"score":0` 으로 나옵니다.

### float64 로 온 숫자를 int 로 단언한다

```go
// 틀린 코드
var m map[string]any
json.Unmarshal([]byte(`{"age":30}`), &m)
age := m["age"].(int)
```

`panic: interface conversion: interface {} is float64, not int` 가 납니다. `any` 로 읽은 JSON 숫자는 항상 `float64` 입니다. 더 위험한 것은 단언은 성공하지만 값이 틀어지는 경우입니다. 2의 53제곱을 넘는 정수 ID 는 float64 에 정확히 담기지 않아서, main.go 의 "실수 버전" 줄처럼 끝자리가 바뀝니다.

```go
// 고친 코드
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func main() {
	dec := json.NewDecoder(strings.NewReader(`{"id":9007199254740993}`))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		fmt.Println(err)
		return
	}
	n, ok := m["id"].(json.Number)
	if !ok {
		return
	}
	id, err := n.Int64()
	fmt.Println(id, err)
}
```

구조를 알면 처음부터 `int64` 필드가 있는 struct 로 읽는 것이 가장 낫습니다.

### 태그 문법을 틀린다

```go
// 틀린 코드
type T struct {
	Name string `json: "name"`   // 콜론 뒤에 공백
	Age  int    `json:"age, omitempty"` // 쉼표 뒤에 공백
}
```

콜론 뒤에 공백이 있으면 태그 전체가 규칙에 맞지 않아 `go vet` 이 경고하고, 실제로도 태그가 무시되어 필드 이름(`Name`)이 그대로 키로 나옵니다. 쉼표 뒤 공백은 옵션 이름이 `" omitempty"` 가 되어 의도한 옵션으로 인식되지 않습니다. 컴파일은 되기 때문에 눈으로는 놓치기 쉽습니다.

```go
// 고친 코드
type T struct {
	Name string `json:"name"`
	Age  int    `json:"age,omitempty"`
}
```

공백 없이 쓰고, `go vet` 을 습관처럼 돌리세요.

### 오타 난 키를 조용히 넘긴다

```go
// 틀린 코드
var u User
json.Unmarshal([]byte(`{"nmae":"kim"}`), &u)
// u.Name 은 빈 문자열, 에러는 nil
```

`Unmarshal` 은 struct 에 없는 키를 기본적으로 무시합니다. 클라이언트가 `nmae` 로 보내도 서버는 에러 없이 빈 이름을 받습니다. `Decoder` 에 `DisallowUnknownFields()` 를 켜면 `json: unknown field "nmae"` 에러를 받을 수 있습니다.

## 주의할 점

- **필드 순서와 맵 키 순서.** struct 는 선언 순서대로, `map` 은 키를 정렬해서 인코딩합니다. 그래서 같은 맵은 항상 같은 문자열이 나옵니다. 반대로 JSON 에서 읽을 때는 키 순서 정보가 사라집니다.
- **nil 슬라이스는 `null`, 빈 슬라이스는 `[]`.** `omitempty` 를 붙이지 않은 `[]string` 필드는 nil 이면 `null` 로 나옵니다. 받는 쪽이 `[]` 를 기대한다면 `[]string{}` 로 초기화하세요.
- **`time.Time` 은 RFC 3339 문자열로 나옵니다.** 다른 형식이 필요하면 `MarshalJSON` 을 직접 구현하거나 문자열 필드를 따로 두어야 합니다. `omitempty` 는 struct 타입인 `time.Time` 을 "비었다" 고 판단하지 못합니다. 생략하려면 `*time.Time` 을 쓰세요.
- **큰 응답은 `Marshal` 보다 `Encoder`.** `Marshal` 은 전체 바이트를 메모리에 만든 뒤 돌려줍니다. HTTP 응답이나 파일로 바로 쓸 때는 `json.NewEncoder(w).Encode(v)` 가 중간 복사를 줄입니다. 단 `Encode` 는 끝에 개행을 붙입니다.
- **`[]byte` 는 base64 문자열이 됩니다.** 바이트 슬라이스 필드는 숫자 배열이 아니라 base64 로 인코딩됩니다. 다른 언어에서 읽을 때 놀라는 지점입니다.
- **HTML 문자 이스케이프.** `<`, `>`, `&` 는 기본으로 `\u003c` 같은 형태로 바뀝니다. 의도하지 않았다면 `Encoder.SetEscapeHTML(false)` 를 고려하세요.
- **대소문자 무시 매칭.** `Unmarshal` 은 키가 정확히 같지 않아도 대소문자만 다르면 필드에 매칭합니다. Python 이나 JavaScript 의 엄격한 키 비교 습관과 다릅니다.

## 코드로 확인하기

`go run .` 은 네 구간으로 출력됩니다.

1. **인코딩**: `Password` 는 `json:"-"` 라서 결과에 없고, 빈 `Email` 과 `Tags` 는 `omitempty` 로 사라집니다. 소문자 필드 구조체는 `{}` 가 나옵니다. 에러가 없다는 점이 요점입니다.
2. **omitempty 와 0**: 실수 버전은 점수 0 이 사라지고, 고친 버전은 포인터 덕분에 `"score":0` 이 남으며 `nil` 이면 키가 빠집니다.
3. **디코딩**: `age` 의 타입이 `float64` 로 찍히고, 배열은 `[]interface {}` 로 찍힙니다. 큰 ID 는 float64 경유 쪽만 값이 틀어지고 `json.Number` 쪽은 원래 값을 유지합니다.
4. **에러**: 값을 넘긴 `Unmarshal` 은 `non-pointer` 에러를, 포인터 버전은 `<nil>` 을, 엄격 디코더는 `unknown field "nmae"` 를 냅니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestEncodeUser` 는 테이블 주도 테스트로 태그 규칙을, `TestScoreFixed` 는 `nil` 과 0 의 구분을, `TestDecodeAny` 는 `float64` 와 중첩 읽기를, `TestIDViaNumber` 는 `json.Number` 의 정확성을, `TestDecodeStrict` 와 `TestDecodeIntoPointer` 는 엄격 모드와 포인터 규칙을 확인합니다.

## 연습 문제

1. `Product` 구조체(이름, 가격, 설명)를 만들어 설명이 비어 있으면 JSON 에서 빠지게 해 보세요. 힌트: 설명 필드의 태그에 `omitempty`.
2. `{"items":[{"id":1},{"id":2}]}` 를 `map[string]any` 로 읽어 모든 `id` 의 합을 구해 보세요. 힌트: `items` 는 `[]any`, 각 원소는 `map[string]any`, 숫자는 `float64`.
3. `time.Duration` 을 `"1.5s"` 같은 문자열로 주고받는 타입을 만들어 보세요. 힌트: `MarshalJSON` 과 `UnmarshalJSON` 메서드 구현, 안에서 `time.ParseDuration` 사용.

## 더 읽기

- [JSON and Go (공식 블로그)](https://go.dev/blog/json)
- [encoding/json 패키지 문서](https://pkg.go.dev/encoding/json)
- [Go 1.22 이후의 JSON 관련 변경과 논의: encoding/json/v2 제안](https://github.com/golang/go/discussions/63397)