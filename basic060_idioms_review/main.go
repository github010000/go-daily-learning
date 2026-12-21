package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// ErrNotFound 는 호출자가 errors.Is 로 판별할 수 있게 패키지 수준에 둔 sentinel 에러다.
var ErrNotFound = errors.New("찾을 수 없음")

// ---- 1. 에러는 버리지 말고 감싸서 올린다 ----

// ageIgnored 는 에러를 _ 로 버린다. "abc" 가 들어와도 조용히 0 을 돌려준다.
func ageIgnored(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// ageChecked 는 %w 로 원인을 감싼다. 호출자는 errors.Is 로 원인을 되짚을 수 있다.
func ageChecked(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("나이 %q 해석: %w", s, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("나이 %d: 음수는 불가", n)
	}
	return n, nil
}

func findUser(users map[string]int, name string) (int, error) {
	id, ok := users[name]
	if !ok {
		return 0, fmt.Errorf("사용자 %q: %w", name, ErrNotFound)
	}
	return id, nil
}

// ---- 2. 정상 흐름은 왼쪽에 붙인다 (early return) ----

func gradeNested(score int) string {
	if score >= 0 && score <= 100 {
		if score >= 60 {
			return "합격"
		} else {
			return "불합격"
		}
	} else {
		return "범위 오류"
	}
}

// gradeEarly 는 예외 상황을 먼저 걸러내서 본문 들여쓰기가 늘지 않는다.
func gradeEarly(score int) string {
	if score < 0 || score > 100 {
		return "범위 오류"
	}
	if score < 60 {
		return "불합격"
	}
	return "합격"
}

// ---- 3. nil map 에는 쓸 수 없다 ----

func countBad(words []string) (m map[string]int, panicMsg string) {
	// panic 을 시연용으로 붙잡는다. 실제 코드에서는 이렇게 숨기지 않는다.
	defer func() {
		if r := recover(); r != nil {
			panicMsg = fmt.Sprint(r)
		}
	}()
	var counts map[string]int // 선언만 하면 nil map
	for _, w := range words {
		counts[w]++
	}
	return counts, ""
}

func countFixed(words []string) map[string]int {
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	return counts
}

// ---- 4. defer 는 "함수가 끝날 때" 실행된다 (루프 한 바퀴가 아니라) ----

type pool struct{ open, maxOpen int }

func (p *pool) acquire() {
	p.open++
	if p.open > p.maxOpen {
		p.maxOpen = p.open
	}
}

func (p *pool) release() { p.open-- }

func useAllBad(p *pool, n int) {
	for range n {
		p.acquire()
		defer p.release() // 함수가 끝나야 풀린다 → n 개가 동시에 열려 있다
	}
}

func useOne(p *pool) {
	p.acquire()
	defer p.release()
}

// useAllFixed 는 한 바퀴를 함수로 분리해 바퀴마다 release 되게 한다.
func useAllFixed(p *pool, n int) {
	for range n {
		useOne(p)
	}
}

// ---- 5. append 는 용량이 남으면 같은 배열을 공유한다 ----

func appendShared(base []int, x int) []int { return append(base, x) }

// appendSafe 는 slices.Clip 으로 cap 을 len 에 맞춰 항상 새 배열에 복사되게 한다.
func appendSafe(base []int, x int) []int { return append(slices.Clip(base), x) }

// aliasDemo 는 같은 base 에 두 번 append 한 뒤 첫 결과의 마지막 원소를 돌려준다.
func aliasDemo(f func([]int, int) []int) (first, second int) {
	base := make([]int, 3, 10)
	a := f(base, 1)
	b := f(base, 2)
	return a[3], b[3]
}

// ---- 6. 값 receiver 는 복사본을 고친다 ----

type Counter struct{ n int }

func (c Counter) IncBad() { c.n++ }
func (c *Counter) Inc()   { c.n++ }

// ---- 7. 인터페이스는 받고, 구체 타입은 돌려준다 ----

// countLines 는 파일이든 문자열이든 네트워크든 io.Reader 면 다 받는다.
func countLines(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

// ---- 8. 제로값을 쓸모 있게 ----

func zeroValueBuffer() string {
	var buf bytes.Buffer // 초기화 함수 없이 바로 쓸 수 있다
	buf.WriteString("안녕")
	fmt.Fprintf(&buf, ", 길이=%d", buf.Len())
	return buf.String()
}

func main() {
	fmt.Println("== 1. 에러 처리 ==")
	fmt.Println("실수 버전 ageIgnored(\"abc\"):", ageIgnored("abc"))
	_, err := ageChecked("abc")
	fmt.Println("고친 버전 에러:", err)
	fmt.Println("원인 판별 errors.Is(ErrSyntax):", errors.Is(err, strconv.ErrSyntax))
	_, err = findUser(map[string]int{"kim": 1}, "lee")
	fmt.Println("sentinel 판별 errors.Is(ErrNotFound):", errors.Is(err, ErrNotFound))

	fmt.Println("== 2. early return ==")
	fmt.Println("중첩 버전:", gradeNested(75), "/ early return 버전:", gradeEarly(75))

	fmt.Println("== 3. nil map ==")
	_, msg := countBad([]string{"a", "b"})
	fmt.Println("실수 버전 panic 발생:", msg)
	fmt.Println("고친 버전:", countFixed([]string{"a", "b", "a"}))

	fmt.Println("== 4. 루프 안 defer ==")
	bad, good := &pool{}, &pool{}
	useAllBad(bad, 5)
	useAllFixed(good, 5)
	fmt.Println("실수 버전 동시에 열린 최대 개수:", bad.maxOpen)
	fmt.Println("고친 버전 동시에 열린 최대 개수:", good.maxOpen)

	fmt.Println("== 5. append 공유 ==")
	f1, s1 := aliasDemo(appendShared)
	fmt.Println("실수 버전 (a[3], b[3]):", f1, s1)
	f2, s2 := aliasDemo(appendSafe)
	fmt.Println("고친 버전 (a[3], b[3]):", f2, s2)

	fmt.Println("== 6. receiver ==")
	var c Counter
	c.IncBad()
	fmt.Println("실수 버전 IncBad 후:", c.n)
	c.Inc()
	fmt.Println("고친 버전 Inc 후:", c.n)

	fmt.Println("== 7. io.Reader ==")
	lines, _ := countLines(strings.NewReader("가\n나\n다\n"))
	fmt.Println("줄 수:", lines)

	fmt.Println("== 8. 제로값 ==")
	fmt.Println(zeroValueBuffer())
}