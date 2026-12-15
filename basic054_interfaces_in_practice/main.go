package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// Store 는 구체 타입입니다. 인터페이스를 먼저 만들지 않고 구현부터 쓰는 것이 Go 의 순서입니다.
type Store struct {
	users map[int]string
}

// NewStore 는 인터페이스가 아니라 *Store 를 돌려줍니다.
// 왜: 호출하는 쪽이 Len 같은 부가 메서드까지 그대로 쓸 수 있고,
// 필요한 인터페이스는 받는 쪽이 알아서 정의하면 되기 때문입니다.
func NewStore() *Store {
	return &Store{users: make(map[int]string)}
}

func (s *Store) Put(id int, name string) { s.users[id] = name }

func (s *Store) GetUser(id int) (string, bool) {
	name, ok := s.users[id]
	return name, ok
}

func (s *Store) Delete(id int) { delete(s.users, id) }

// List 는 map 순회 순서가 매번 다르므로 정렬해서 돌려줍니다.
func (s *Store) List() []string {
	names := make([]string, 0, len(s.users))
	for _, n := range s.users {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (s *Store) Len() int { return len(s.users) }

// ---- 쓰는 쪽에서 정의하는 작은 인터페이스 ----

// UserGetter 는 Greet 이 실제로 필요한 것만 담았습니다. 메서드 하나.
type UserGetter interface {
	GetUser(id int) (string, bool)
}

// Greet 은 "인터페이스를 받는다" 의 예입니다.
func Greet(g UserGetter, id int) string {
	name, ok := g.GetUser(id)
	if !ok {
		return fmt.Sprintf("누구세요? (id=%d)", id)
	}
	return fmt.Sprintf("안녕하세요, %s님", name)
}

// ---- 실수 버전: 만드는 쪽이 미리 정의한 큰 인터페이스 ----

type BigRepo interface {
	Put(id int, name string)
	GetUser(id int) (string, bool)
	Delete(id int)
	List() []string
	Len() int
}

// GreetBig 은 GetUser 하나만 쓰는데도 BigRepo 전체를 요구합니다.
func GreetBig(r BigRepo, id int) string {
	name, ok := r.GetUser(id)
	if !ok {
		return fmt.Sprintf("누구세요? (id=%d)", id)
	}
	return fmt.Sprintf("안녕하세요, %s님", name)
}

// fakeGetter 는 작은 인터페이스용 가짜입니다. 메서드 하나면 끝.
type fakeGetter struct{ names map[int]string }

func (f fakeGetter) GetUser(id int) (string, bool) {
	n, ok := f.names[id]
	return n, ok
}

// fakeBig 은 BigRepo 를 만족시키려고 쓰지도 않을 메서드를 억지로 채웁니다.
type fakeBig struct{ fakeGetter }

func (fakeBig) Put(int, string) {}
func (fakeBig) Delete(int)      {}
func (fakeBig) List() []string  { return nil }
func (fakeBig) Len() int        { return 0 }

// ---- 반환 타입: 인터페이스 vs 구조체 ----

// Repository 는 만드는 쪽이 정의한 인터페이스이고, 생성자가 이것을 반환하면 구현의 부가 기능이 가려집니다.
type Repository interface {
	Put(id int, name string)
	GetUser(id int) (string, bool)
}

func NewRepoIface() Repository { return NewStore() }

// ---- nil 인터페이스 함정 ----

// lookupBad 는 nil 포인터를 인터페이스에 담아 돌려줍니다. 인터페이스는 (타입, 값) 쌍이라
// 타입이 채워져 있으면 값이 nil 이어도 인터페이스 자체는 nil 이 아닙니다.
func lookupBad(ok bool) UserGetter {
	var s *Store
	if ok {
		s = NewStore()
	}
	return s
}

// lookupGood 은 없을 때 순수한 nil 을 직접 돌려줍니다.
func lookupGood(ok bool) UserGetter {
	if !ok {
		return nil
	}
	return NewStore()
}

// ---- 시연 함수들 ----

func demoUsage() {
	fmt.Println("== 1. 기본: 받는 쪽이 정의한 작은 인터페이스 ==")
	s := NewStore()
	s.Put(1, "하늘")
	s.Put(2, "나무")
	fmt.Println("진짜 Store:", Greet(s, 1))
	fake := fakeGetter{names: map[int]string{7: "가짜"}}
	fmt.Println("가짜 구현:", Greet(fake, 7))
	fmt.Println("없는 id:", Greet(fake, 99))
	fmt.Println("목록:", strings.Join(s.List(), ", "))
}

func demoBigInterface() {
	fmt.Println("== 2. 큰 인터페이스의 비용 ==")
	big := reflect.TypeOf((*BigRepo)(nil)).Elem().NumMethod()
	small := reflect.TypeOf((*UserGetter)(nil)).Elem().NumMethod()
	fmt.Println("실수 버전: BigRepo 가짜가 구현해야 할 메서드 수 =", big)
	fmt.Println("고친 버전: UserGetter 가짜가 구현해야 할 메서드 수 =", small)
	fb := fakeBig{fakeGetter{names: map[int]string{1: "큰가짜"}}}
	fmt.Println("실수 버전 결과:", GreetBig(fb, 1))
	fmt.Println("고친 버전 결과:", Greet(fakeGetter{names: map[int]string{1: "작은가짜"}}, 1))
}

func demoReturnType() {
	fmt.Println("== 3. 구조체를 반환하면 ==")
	r := NewRepoIface()
	r.Put(1, "a")
	// 인터페이스로 받으면 Len 을 바로 못 부르고 타입 단언이 필요합니다.
	l, ok := r.(interface{ Len() int })
	fmt.Println("실수 버전: 타입 단언으로 겨우 Len 접근 =", ok, l.Len())
	s := NewStore()
	s.Put(1, "a")
	fmt.Println("고친 버전: 바로 s.Len() =", s.Len())
}

func demoNilInterface() {
	fmt.Println("== 4. nil 인터페이스 함정 ==")
	fmt.Println("실수 버전: lookupBad(false) == nil ?", lookupBad(false) == nil)
	fmt.Println("고친 버전: lookupGood(false) == nil ?", lookupGood(false) == nil)
}

func main() {
	demoUsage()
	demoBigInterface()
	demoReturnType()
	demoNilInterface()
}