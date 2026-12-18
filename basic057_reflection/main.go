package main

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// User 는 태그를 읽는 시연용 구조체입니다.
// email 은 소문자라서 패키지 밖(reflect 포함)에서는 값을 읽거나 쓸 수 없습니다.
type User struct {
	Name  string `validate:"required" json:"name"`
	Age   int    `validate:"min=18" json:"age"`
	email string `validate:"required"`
}

// MyInt 는 Type 과 Kind 가 다르다는 것을 보여 주기 위한 타입입니다.
type MyInt int

// describe 는 값의 Type 과 Kind 를 문자열로 돌려줍니다.
// TypeOf(nil) 은 nil 을 돌려주므로 .Kind() 를 부르기 전에 반드시 걸러야 합니다.
func describe(v any) string {
	if v == nil {
		return "nil 인터페이스 (TypeOf 가 nil 을 돌려주므로 Kind 를 물을 수 없음)"
	}
	t := reflect.TypeOf(v)
	return fmt.Sprintf("Type=%s Kind=%s", t, t.Kind())
}

// jsonTags 는 json 태그를 필드 이름별로 모읍니다.
// 태그는 값이 아니라 "타입"에 붙어 있으므로 TypeOf 만으로 읽을 수 있습니다.
func jsonTags(v any) map[string]string {
	result := map[string]string{}
	t := reflect.TypeOf(v)
	if t == nil {
		return result
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return result
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		// Get 은 "없음"과 "빈 문자열"을 구분하지 못해서 Lookup 을 씁니다.
		if tag, ok := f.Tag.Lookup("json"); ok {
			result[f.Name] = tag
		}
	}
	return result
}

// validateReflect 는 validate 태그를 읽어 검증합니다. 리플렉션 버전입니다.
func validateReflect(v any) []string {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return []string{"구조체가 아닙니다"}
	}
	var problems []string
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		rule, ok := f.Tag.Lookup("validate")
		if !ok {
			continue
		}
		fv := rv.Field(i)
		switch {
		case rule == "required":
			if fv.IsZero() {
				problems = append(problems, f.Name+" 은(는) 필수")
			}
		case strings.HasPrefix(rule, "min="):
			limit, err := strconv.Atoi(strings.TrimPrefix(rule, "min="))
			if err != nil {
				problems = append(problems, f.Name+" 의 규칙이 잘못됨: "+rule)
				continue
			}
			if fv.Kind() == reflect.Int && fv.Int() < int64(limit) {
				problems = append(problems, fmt.Sprintf("%s 은(는) 최소 %d 이상", f.Name, limit))
			}
		}
	}
	return problems
}

// validateDirect 는 같은 검증을 평범한 코드로 쓴 버전입니다.
// 필드 이름을 바꾸면 컴파일러가 바로 알려 주고, 타입 변환이나 박싱도 없습니다.
func validateDirect(u User) []string {
	var problems []string
	if u.Name == "" {
		problems = append(problems, "Name 은(는) 필수")
	}
	if u.Age < 18 {
		problems = append(problems, "Age 은(는) 최소 18 이상")
	}
	return problems
}

// setNameMistake 는 실수 버전입니다. 값 복사본을 넘기면 설정할 수 없어 panic 이 납니다.
func setNameMistake(u User) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic 발생: %v", r)
		}
	}()
	reflect.ValueOf(u).FieldByName("Name").SetString("바뀐 이름")
	return nil
}

// setStringField 는 고친 버전입니다. 포인터를 받고, 설정 전에 CanSet 으로 확인합니다.
func setStringField(target any, field, value string) error {
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return errors.New("구조체 포인터가 필요합니다")
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return errors.New("구조체 포인터가 필요합니다")
	}
	f := rv.FieldByName(field)
	if !f.IsValid() {
		return fmt.Errorf("필드 %q 가 없습니다", field)
	}
	if !f.CanSet() {
		return fmt.Errorf("필드 %q 는 설정할 수 없습니다(비공개 필드)", field)
	}
	if f.Kind() != reflect.String {
		return fmt.Errorf("필드 %q 는 string 이 아니라 %s 입니다", field, f.Kind())
	}
	f.SetString(value)
	return nil
}

// dumpAllMistake 는 실수 버전입니다. 비공개 필드에서 Interface() 를 부르면 panic 이 납니다.
func dumpAllMistake(v any) (out []string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic 발생: %v", r)
		}
	}()
	rv := reflect.ValueOf(v)
	for i := 0; i < rv.NumField(); i++ {
		out = append(out, fmt.Sprintf("%s=%v", rv.Type().Field(i).Name, rv.Field(i).Interface()))
	}
	return out, nil
}

// dumpExported 는 고친 버전입니다. 공개 필드만 읽습니다.
func dumpExported(v any) []string {
	var out []string
	rv := reflect.ValueOf(v)
	for i := 0; i < rv.NumField(); i++ {
		f := rv.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		out = append(out, fmt.Sprintf("%s=%v", f.Name, rv.Field(i).Interface()))
	}
	return out
}

// sumReflect 는 "아무 슬라이스나 받는" 리플렉션 버전입니다.
// 잘못된 인자는 컴파일이 아니라 실행 중에 panic 으로 드러납니다.
func sumReflect(v any) (total int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic 발생: %v", r)
		}
	}()
	rv := reflect.ValueOf(v)
	for i := 0; i < rv.Len(); i++ {
		total += rv.Index(i).Int()
	}
	return total, nil
}

// Number 는 Sum 이 받을 수 있는 숫자 타입 집합입니다.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum 은 제네릭 버전입니다. Sum(42) 같은 호출은 컴파일 단계에서 막힙니다.
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func demoBasics() {
	fmt.Println("== TypeOf / Kind ==")
	for _, v := range []any{42, "hi", []int{1}, MyInt(3), User{}, &User{}, nil} {
		fmt.Println(describe(v))
	}
}

func demoTags() {
	fmt.Println("== 구조체 태그 읽기 ==")
	fmt.Println("json 태그:", jsonTags(User{}))
}

func demoValidate() {
	fmt.Println("== 검증: 리플렉션 vs 직접 작성 ==")
	u := User{Name: "", Age: 10, email: "a@b.c"}
	fmt.Println("리플렉션:", validateReflect(u))
	fmt.Println("직접 작성:", validateDirect(u))
}

func demoSet() {
	fmt.Println("== 값 바꾸기 ==")
	u := User{Name: "kim", Age: 30, email: "k@x.io"}
	fmt.Println("실수 버전(값 전달):", setNameMistake(u))
	fmt.Println("실수 버전 이후 Name:", u.Name)
	err := setStringField(&u, "Name", "lee")
	fmt.Println("고친 버전(포인터 전달) 오류:", err, "/ Name:", u.Name)
	fmt.Println("비공개 필드 시도:", setStringField(&u, "email", "z"))
}

func demoDump() {
	fmt.Println("== 필드 덤프 ==")
	u := User{Name: "kim", Age: 30, email: "k@x.io"}
	out, err := dumpAllMistake(u)
	fmt.Println("실수 버전 결과:", out, "오류:", err)
	fmt.Println("고친 버전 결과:", dumpExported(u))
}

func demoSum() {
	fmt.Println("== 리플렉션을 쓰지 말아야 하는 경우 ==")
	total, err := sumReflect([]int{1, 2, 3})
	fmt.Println("sumReflect([]int):", total, err)
	_, err = sumReflect(42)
	fmt.Println("sumReflect(42):", err)
	_, err = sumReflect([]string{"a"})
	fmt.Println("sumReflect([]string):", err)
	fmt.Println("Sum([]int):", Sum([]int{1, 2, 3}), "/ Sum([]float64):", Sum([]float64{1.5, 2.5}))
}

func main() {
	demoBasics()
	demoTags()
	demoValidate()
	demoSet()
	demoDump()
	demoSum()
}