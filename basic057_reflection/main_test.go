package main

import (
	"reflect"
	"testing"
)

// describe 가 Type 과 Kind 를 올바르게 구분하는지 검증합니다.
// 특히 이름 붙은 타입(MyInt)은 Type 은 main.MyInt, Kind 는 int 라는 점이 핵심입니다.
func TestDescribe(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"int", 42, "Type=int Kind=int"},
		{"slice", []string{}, "Type=[]string Kind=slice"},
		{"named", MyInt(1), "Type=main.MyInt Kind=int"},
		{"struct", User{}, "Type=main.User Kind=struct"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := describe(c.in); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	// nil 을 넘겨도 panic 없이 문자열을 돌려줘야 합니다.
	if got := describe(nil); got == "" {
		t.Error("nil 에 대한 설명이 비어 있음")
	}
}

// 구조체 태그를 읽는 함수가 값 / 포인터 모두에서 같은 결과를 내는지,
// 구조체가 아니면 빈 맵을 돌려주는지 검증합니다.
func TestJSONTags(t *testing.T) {
	want := map[string]string{"Name": "name", "Age": "age"}
	for _, in := range []any{User{}, &User{}} {
		if got := jsonTags(in); !reflect.DeepEqual(got, want) {
			t.Errorf("jsonTags(%T) = %v, want %v", in, got, want)
		}
	}
	if got := jsonTags(42); len(got) != 0 {
		t.Errorf("구조체가 아니면 빈 맵이어야 함: %v", got)
	}
}

// 리플렉션 검증과 직접 작성한 검증이 같은 결과를 내는지 테이블로 확인합니다.
// 두 구현이 같은 동작이라는 것을 보장해야 "리플렉션이 필요한가"를 비교할 수 있습니다.
func TestValidateMatchesDirect(t *testing.T) {
	cases := []struct {
		name string
		u    User
		n    int
	}{
		{"모두 정상", User{Name: "kim", Age: 20, email: "a"}, 0},
		{"이름 없음", User{Name: "", Age: 20}, 1},
		{"미성년", User{Name: "kim", Age: 10}, 1},
		{"둘 다 문제", User{}, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := validateReflect(c.u)
			want := validateDirect(c.u)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("reflect=%v direct=%v", got, want)
			}
			if len(got) != c.n {
				t.Errorf("문제 개수 %d, want %d", len(got), c.n)
			}
		})
	}
}

// setStringField 가 포인터에서는 값을 바꾸고,
// 비공개 필드·없는 필드·타입이 다른 필드에서는 panic 대신 오류를 돌려주는지 검증합니다.
func TestSetStringField(t *testing.T) {
	cases := []struct {
		name    string
		field   string
		wantErr bool
	}{
		{"공개 string", "Name", false},
		{"비공개", "email", true},
		{"없는 필드", "Nope", true},
		{"int 필드", "Age", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := User{Name: "kim", Age: 1}
			err := setStringField(&u, c.field, "새값")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, c.wantErr)
			}
			if !c.wantErr && u.Name != "새값" {
				t.Errorf("Name=%q", u.Name)
			}
		})
	}
	if err := setStringField(User{}, "Name", "x"); err == nil {
		t.Error("값 전달은 오류여야 함")
	}
}

// 공개 필드만 덤프하는 고친 버전과, 제네릭/리플렉션 합계가 같은 값을 내는지 검증합니다.
func TestDumpAndSum(t *testing.T) {
	u := User{Name: "kim", Age: 30, email: "k@x.io"}
	want := []string{"Name=kim", "Age=30"}
	if got := dumpExported(u); !reflect.DeepEqual(got, want) {
		t.Errorf("dumpExported = %v, want %v", got, want)
	}

	xs := []int{1, 2, 3}
	got, err := sumReflect(xs)
	if err != nil {
		t.Fatal(err)
	}
	if got != 6 || Sum(xs) != 6 {
		t.Errorf("sumReflect=%d Sum=%d, want 6", got, Sum(xs))
	}
	if Sum([]float64{1.5, 2.5}) != 4 {
		t.Error("float64 합계가 4 가 아님")
	}
}

// 벤치마크는 go test 기본 실행에는 포함되지 않습니다.
// go test -bench . -benchmem -run '^$' 로 직접 돌려 비교해 보세요.
func BenchmarkValidateDirect(b *testing.B) {
	u := User{Name: "kim", Age: 30}
	for i := 0; i < b.N; i++ {
		validateDirect(u)
	}
}

func BenchmarkValidateReflect(b *testing.B) {
	u := User{Name: "kim", Age: 30}
	for i := 0; i < b.N; i++ {
		validateReflect(u)
	}
}