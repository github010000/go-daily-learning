# 리플렉션 — 언제 쓰지 말아야 하나

## 한 줄 요약

`reflect` 는 "컴파일 시점에 타입을 모르는 값"을 다루는 마지막 수단입니다. 타입을 알 수 있다면 타입 스위치, 인터페이스, 제네릭이 거의 항상 더 빠르고 안전합니다.

## 왜 필요한가

`encoding/json` 은 여러분이 만든 `User` 구조체를 본 적이 없는데도 JSON 으로 바꿔 줍니다. `database/sql` 의 `Scan`, `fmt` 의 `%v`, `text/template`, `reflect.DeepEqual` 도 마찬가지입니다. "어떤 타입이 들어올지 라이브러리 작성자가 모르는 상황"이 리플렉션이 푸는 문제입니다.

다른 언어에서는 이 기능이 훨씬 가볍게 노출됩니다. Python 은 `getattr`, `setattr`, `dir` 이 일상적이고 모든 값이 이미 런타임 객체입니다. JavaScript 는 `obj[key]` 가 곧 리플렉션입니다. Java 는 `Class.forName`, `getDeclaredFields`, 어노테이션으로 Spring 이나 Jackson 같은 프레임워크를 만듭니다. 그래서 이 언어들에서 온 사람은 Go 에서도 "일단 reflect 로 일반화하자"는 습관이 나오기 쉽습니다.

Go 는 일부러 그 길을 불편하게 만들었습니다. 리플렉션 API 는 장황하고, 잘못 쓰면 컴파일 오류가 아니라 panic 이 납니다. 필드 접근 제어(대문자 공개)는 리플렉션으로도 우회할 수 없습니다. Java 의 `setAccessible(true)` 같은 문이 없습니다. Go 는 "명시적인 코드가 마법보다 낫다"는 쪽을 택했고, 일반화가 필요한 곳에는 먼저 인터페이스를, 1.18 부터는 제네릭을 쓰도록 유도합니다. 리플렉션은 라이브러리 경계에서만 쓰고, 애플리케이션 코드에서는 가능한 한 피하는 것이 관용입니다.

참고 글인 Laws of Reflection 의 세 법칙을 한 줄씩 요약하면 이렇습니다.

1. 인터페이스 값에서 리플렉션 객체(`Type`, `Value`)를 얻는다. (`TypeOf`, `ValueOf`)
2. 리플렉션 객체에서 다시 인터페이스 값을 얻는다. (`Value.Interface()`)
3. 리플렉션 객체의 값을 바꾸려면 그 값이 "설정 가능(settable)"해야 한다. 즉 포인터를 거쳐야 한다.

## 기본 사용

`TypeOf` 는 타입 정보, `ValueOf` 는 값을 다룹니다. 이름 붙은 타입에서는 `Type` 과 `Kind` 가 다릅니다.

```go
package main

import (
	"fmt"
	"reflect"
)

type Celsius float64

func main() {
	var c Celsius = 36.5
	t := reflect.TypeOf(c)
	v := reflect.ValueOf(c)
	fmt.Println(t, t.Kind(), v.Float())
}
```

`t` 는 `main.Celsius`, `Kind` 는 `float64` 로 찍힙니다. 분기에는 보통 `Kind` 를 씁니다.

구조체 태그는 값이 아니라 타입에 붙어 있으므로 `TypeOf` 로 읽습니다.

```go
package main

import (
	"fmt"
	"reflect"
)

type Item struct {
	Name string `json:"name" db:"item_name"`
}

func main() {
	f, ok := reflect.TypeOf(Item{}).FieldByName("Name")
	fmt.Println(ok, f.Tag.Get("db"))
}
```

값을 바꾸려면 포인터를 넘기고 `Elem()` 으로 한 번 벗겨야 합니다.

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	x := 1
	v := reflect.ValueOf(&x).Elem()
	fmt.Println(v.CanSet())
	v.SetInt(2)
	fmt.Println(x)
}
```

## 돌려보기

```bash
go vet ./...      # 정적 검사
go run .          # 시연 실행
go test -v ./...  # 테스트
```

- `go vet ./...`: 아무 출력이 없으면 정상입니다. 나중에 태그를 `json: "name"` 처럼 틀리게 써 보면 여기서 경고가 나옵니다.
- `go run .`: 「실수 버전」 줄에 `panic 발생:` 이 찍히는지, 그런데도 프로그램이 끝까지 돌고 끝나는지 보세요. 또 `sumReflect(42)` 는 오류가 나지만 `Sum` 은 같은 실수가 컴파일 단계에서 막힌다는 점을 주석과 비교해 보세요.
- `go test -v ./...`: `TestValidateMatchesDirect` 아래에 `t.Run` 하위 테스트 이름이 줄줄이 PASS 로 나오는지 확인하세요.

느린 정도는 숫자를 외우지 말고 직접 재 보세요.

```bash
go test -bench . -benchmem -run '^$'   # 직접 작성 vs 리플렉션 비교
```

`BenchmarkValidateReflect` 와 `BenchmarkValidateDirect` 의 ns/op 와 allocs/op 열을 비교하면 됩니다. 기계마다 값이 다릅니다.

## 실전에서는 이렇게 쓴다

**1. 표준 라이브러리 안쪽에 숨어 있다.** `json.Marshal` 이 대표적입니다. 여러분은 reflect 를 한 줄도 쓰지 않고 태그만 붙입니다.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	b, err := json.Marshal(Person{Name: "kim", Age: 30})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))
}
```

리플렉션은 라이브러리 작성자가 쓰고, 사용자는 태그만 씁니다. 이것이 Go 에서 건강한 분업입니다.

**2. 타입 스위치로 빠른 길을 먼저 만들고, 마지막에만 reflect 로 떨어진다.** `fmt` 나 `encoding/json` 같은 표준 라이브러리도 흔한 타입은 직접 처리하고 나머지만 리플렉션으로 넘깁니다. 같은 구조를 여러분 코드에도 쓸 수 있습니다.

```go
package main

import (
	"fmt"
	"reflect"
)

func size(v any) int {
	switch x := v.(type) {
	case string:
		return len(x)
	case []byte:
		return len(x)
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.String:
		return rv.Len()
	}
	return -1
}

func main() {
	fmt.Println(size("abc"), size([]int{1, 2}), size(3.14))
}
```

**3. 테스트 도우미.** `reflect.DeepEqual` 이나 이를 감싼 비교 라이브러리는 테스트 코드에서 쓰기 좋습니다. 이 자료의 `main_test.go` 도 결과 슬라이스 비교에 `DeepEqual` 을 씁니다. 테스트는 속도보다 편의가 중요하므로 리플렉션이 적절한 자리입니다.

**4. 태그 기반 설정 로더나 검증 라이브러리.** 환경 변수를 구조체에 채우거나 `validate:"required"` 태그를 읽는 라이브러리가 이 방식입니다. 직접 만들기 전에 이미 검증된 라이브러리가 있는지 먼저 찾아보세요.

## 흔한 실수

### 1. 값을 넘겨 놓고 Set 을 부른다

```go
// 틀린 코드
func rename(u User) {
	reflect.ValueOf(u).FieldByName("Name").SetString("lee")
}
```

실행하면 컴파일은 되지만 panic 이 납니다. 메시지에 `unaddressable value` 비슷한 문구가 들어 있으니 `go run .` 의 「실수 버전(값 전달)」 줄에서 정확한 문구를 확인하세요.

이유는 `ValueOf(u)` 가 `u` 의 복사본을 인터페이스에 담아 만든 값이기 때문입니다. 복사본을 고쳐 봐야 원본에 영향이 없으니 Go 는 아예 못 하게 막습니다. 세 번째 법칙입니다.

```go
// 고친 코드: 포인터를 받고 Elem() 으로 벗기고, 쓰기 전에 CanSet 으로 확인
func rename(u *User, name string) bool {
	f := reflect.ValueOf(u).Elem().FieldByName("Name")
	if !f.CanSet() {
		return false
	}
	f.SetString(name)
	return true
}
```

### 2. 비공개 필드에서 Interface() 를 부른다

```go
// 틀린 코드
rv := reflect.ValueOf(user)
for i := 0; i < rv.NumField(); i++ {
	fmt.Println(rv.Field(i).Interface())
}
```

`email` 같은 소문자 필드를 만나는 순간 `cannot return value obtained from unexported field or method` 라는 취지의 panic 이 납니다. 앞의 공개 필드는 잘 찍히다가 중간에 터지므로 테스트 데이터에 비공개 필드가 없으면 놓치기 쉽습니다.

Go 의 공개 규칙은 리플렉션도 막기 때문입니다. 읽기용으로는 `rv.Field(i).String()`, `Int()` 같은 메서드가 일부 허용되지만, 인터페이스로 꺼내는 것은 안 됩니다.

```go
// 고친 코드: IsExported 로 먼저 거른다 (Go 1.17 이상)
for i := 0; i < rv.NumField(); i++ {
	f := rv.Type().Field(i)
	if !f.IsExported() {
		continue
	}
	fmt.Println(f.Name, rv.Field(i).Interface())
}
```

### 3. 타입을 알 수 있는데 any 와 reflect 로 일반화한다

```go
// 틀린 코드
func sumReflect(v any) int64 {
	rv := reflect.ValueOf(v)
	var total int64
	for i := 0; i < rv.Len(); i++ {
		total += rv.Index(i).Int()
	}
	return total
}
// sumReflect(42) 와 sumReflect([]string{"a"}) 둘 다 컴파일 성공
```

두 호출 모두 컴파일은 통과하고 실행 중에 panic 입니다. 인자 타입이 `any` 이니 컴파일러는 아무것도 검사할 수 없습니다. 오류가 코드를 쓰는 시점이 아니라 운영 중에 터집니다. 게다가 매 원소마다 `Index`, `Int` 를 거치므로 직접 순회보다 느립니다.

```go
package main

import "fmt"

type Number interface {
	~int | ~int64 | ~float64
}

// 고친 코드: 제네릭이면 잘못된 호출이 컴파일 오류가 된다
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sum([]int{1, 2, 3}))
}
```

### 4. 태그 문법을 틀리고, 조용히 무시된다

```go
// 틀린 코드
type Bad struct {
	Name string `json: "name"`
}
```

콜론 뒤에 공백이 있으면 `Tag.Get("json")` 은 빈 문자열을 돌려줍니다. 오류도 panic 도 없이 `json.Marshal` 이 필드 이름 `Name` 을 그대로 씁니다. 문자열이라 컴파일러가 모르기 때문입니다. 다행히 `go vet` 의 structtag 검사가 이런 문법 오류를 잡아 주므로, CI 에 `go vet ./...` 를 꼭 넣으세요.

```go
// 고친 코드
type Good struct {
	Name string `json:"name"`
}
```

### 5. TypeOf 로 같은지 비교하고, nil 을 걸러내지 않는다

```go
// 틀린 코드
func isInt(v any) bool {
	return reflect.TypeOf(v) == reflect.TypeOf(0)
}

func kindOf(v any) string {
	return reflect.TypeOf(v).Kind().String()
}
```

`isInt(MyInt(3))` 은 `false` 입니다. `MyInt` 와 `int` 는 서로 다른 `Type` 이기 때문입니다. 그리고 `kindOf(nil)` 은 `TypeOf(nil)` 이 nil 을 돌려주므로 nil 인터페이스에 메서드를 호출하는 꼴이 되어 nil pointer dereference panic 이 납니다.

```go
// 고친 코드: 분기는 Kind 로, nil 은 먼저 거른다
func isInteger(v any) bool {
	if v == nil {
		return false
	}
	return reflect.TypeOf(v).Kind() == reflect.Int
}
```

### 6. 필드 이름을 문자열로 믿는다

```go
// 틀린 코드
reflect.ValueOf(&u).Elem().FieldByName("Nmae").SetString("kim")
```

오타가 있는 이름은 컴파일러가 모릅니다. `FieldByName` 은 "없음"을 나타내는 zero Value 를 돌려주고, 그 위에서 `SetString` 을 부르면 panic 이 납니다. 필드 이름을 바꾸는 리팩터링도 문자열 안까지는 따라오지 않습니다. 고치는 방법은 `IsValid()` 로 확인하고, 가능하면 리플렉션 대신 `u.Name = "kim"` 을 쓰는 것입니다. 이 자료의 `setStringField` 가 `IsValid`, `CanSet`, `Kind` 를 차례로 확인하는 이유입니다.

## 주의할 점

- **성능.** 리플렉션은 값을 `any` 에 박싱하고, 타입 정보를 런타임에 조회하고, 컴파일러의 인라이닝과 최적화를 받지 못합니다. 대체로 직접 코드보다 훨씬 느리고 할당도 늘 수 있습니다. 얼마나인지는 위의 벤치마크로 직접 재세요. 반복 호출되는 핫 패스(요청마다 도는 코드)에서는 특히 조심하세요. 정말 필요하면 `reflect.Type` 을 한 번 분석해 캐시하는 방식이 흔합니다.
- **컴파일러가 도와주지 못한다.** 타입 오류, 필드 이름 오류, 포인터 여부 오류가 전부 런타임 panic 입니다. 리플렉션을 쓰는 함수는 반드시 테스트를 만들고, 입력 종류(값, 포인터, nil, 비공개 필드)를 테이블로 나열해 확인하세요.
- **바이너리와 링커.** `Method`, `MethodByName` 처럼 이름으로 메서드를 찾는 코드가 있으면 링커가 안 쓰는 메서드를 제거하는 최적화를 하지 못해 바이너리가 커질 수 있습니다.
- **DeepEqual 의 함정.** `reflect.DeepEqual` 은 nil 슬라이스와 빈 슬라이스를 다르다고 봅니다. `[]int(nil)` 과 `[]int{}` 의 결과를 직접 찍어 보세요. 시간 값이나 함수가 들어 있는 구조체도 기대와 다르게 비교될 수 있습니다.
- **다른 언어 습관.** Java 처럼 비공개 필드를 열어 주입하거나 Python 처럼 `setattr` 로 객체를 마음대로 바꾸는 방식은 Go 에서 통하지 않습니다. 필요하면 생성자 함수, 함수형 옵션, 인터페이스로 설계를 바꾸세요.
- **이름 변화.** 예전 코드에는 `reflect.Ptr` 가 나오고 새 코드는 `reflect.Pointer` 를 씁니다. 같은 Kind 입니다. `IsExported` 는 Go 1.17 이상이 필요합니다. 그 전에는 `PkgPath` 를 확인하던 방식입니다.
- **반드시 리플렉션이 필요한지 순서대로 물어보라.** (1) 인터페이스로 되는가 (2) 제네릭으로 되는가 (3) 타입 스위치로 되는가 (4) 코드 생성(`go generate`)으로 되는가. 이 네 가지가 모두 아니면 그때 reflect 를 쓰세요.

## 코드로 확인하기

`go run .` 의 출력은 여섯 묶음입니다.

- `== TypeOf / Kind ==` : `MyInt(3)` 줄에서 Type 은 `main.MyInt`, Kind 는 `int` 입니다. 포인터 줄은 `*main.User` 이고, nil 줄은 panic 대신 안내 문장이 나옵니다.
- `== 구조체 태그 읽기 ==` : 공개 필드 두 개의 json 태그만 맵으로 나옵니다.
- `== 검증 ==` : 리플렉션 버전과 직접 작성 버전의 결과가 같습니다. 같은 일을 하는데 하나는 타입 안전하고 하나는 아닙니다.
- `== 값 바꾸기 ==` : 「실수 버전(값 전달)」은 `panic 발생:` 이 찍히고 Name 이 그대로입니다. 「고친 버전」은 포인터로 넘겨서 Name 이 바뀝니다. 비공개 필드 `email` 은 panic 대신 오류 문자열로 거절합니다.
- `== 필드 덤프 ==` : 「실수 버전」은 앞의 공개 필드 두 개는 읽고 비공개 필드에서 panic 이 나서 부분 결과와 오류가 같이 나옵니다. 「고친 버전」은 공개 필드만 깔끔하게 나옵니다.
- `== 리플렉션을 쓰지 말아야 하는 경우 ==` : `sumReflect(42)` 와 `sumReflect([]string)` 은 실행 중에 오류가 나고, `Sum` 은 같은 일을 컴파일 단계에서 막습니다.

`main_test.go` 는 고친 버전과 기본 동작만 검증합니다. `TestDescribe` 는 Type 과 Kind 를 테이블로 확인하고, `TestJSONTags` 는 값과 포인터 입력을 비교합니다. `TestValidateMatchesDirect` 는 리플렉션 검증과 직접 작성 검증이 같은 결과를 내는지 확인하고, `TestSetStringField` 는 비공개·없는 필드·타입이 다른 필드가 panic 이 아니라 오류가 되는지 확인합니다. `TestDumpAndSum` 은 공개 필드 덤프와 합계를 확인합니다. 실수 버전의 panic 문구는 테스트에서 단정하지 않습니다.

## 연습 문제

1. (쉬움) `describe` 에 `map[string]int{}` 와 `func(){}` 를 넣어 Type 과 Kind 를 확인해 보세요. 힌트: 먼저 직접 예상해 본 뒤 돌려서 맞춰 보세요.
2. (보통) `validate` 태그에 `max=N` 규칙을 추가하고 테스트 케이스를 테이블에 넣어 보세요. 힌트: `min=` 분기를 복사하되 비교 방향만 바꾸면 됩니다.
3. (어려움) `validateReflect` 를 첫 호출 때 구조체의 규칙 목록을 만들어 `sync.Map` 에 캐시하도록 바꾸고, 벤치마크로 `-benchmem` 의 allocs/op 가 줄어드는지 확인해 보세요. 힌트: 캐시 키는 `reflect.Type` 이고 값은 필드 인덱스와 규칙 문자열 슬라이스입니다.

## 더 읽기

- [The Laws of Reflection](https://go.dev/blog/laws-of-reflection) — 세 법칙의 원문
- [reflect 패키지 문서](https://pkg.go.dev/reflect)
- [encoding/json 패키지 문서](https://pkg.go.dev/encoding/json) — 태그 규칙과 실전 사용 예
- [Go 제네릭 튜토리얼](https://go.dev/doc/tutorial/generics) — 리플렉션 대신 쓸 수 있는 대안