package main

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// sink 는 컴파일러가 "결과를 안 쓰니 계산을 건너뛰자" 하고 최적화하지 못하게 붙잡아 두는 변수다.
var sink string

// concatPlus 는 실수 버전이다. 문자열은 불변이라 += 할 때마다 새 문자열을 만들고 복사한다.
func concatPlus(n int, piece string) string {
	s := ""
	for range n {
		s += piece
	}
	return s
}

// concatBuilder 는 고친 버전이다. 내부 바이트 버퍼에 쌓다가 마지막에 한 번만 문자열로 내놓는다.
// Grow 로 필요한 크기를 미리 잡아 두면 버퍼를 다시 할당하는 일도 없앨 수 있다.
func concatBuilder(n int, piece string) string {
	var sb strings.Builder
	sb.Grow(n * len(piece))
	for range n {
		sb.WriteString(piece)
	}
	return sb.String()
}

// mallocs 는 f 를 실행하는 동안 일어난 힙 할당 횟수를 센다.
// 시간은 컴퓨터마다 다르지만 할당 횟수의 차이는 눈으로 확인하기 쉽다.
func mallocs(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.Mallocs - before.Mallocs
}

// splitWords 는 공백이 여러 개 섞인 입력을 Split 으로 쪼갠다. 빈 문자열 조각이 생긴다.
func splitWords(s string) []string {
	return strings.Split(s, " ")
}

// fieldsWords 는 연속된 공백(탭·개행 포함)을 하나의 구분자로 취급한다.
func fieldsWords(s string) []string {
	return strings.Fields(s)
}

// parseCSVBad 는 실수 버전이다. 에러를 _ 로 버리면 잘못된 입력이 조용히 0 이 된다.
func parseCSVBad(line string) []int {
	var out []int
	for _, part := range strings.Split(line, ",") {
		n, _ := strconv.Atoi(part)
		out = append(out, n)
	}
	return out
}

// parseCSV 는 고친 버전이다. 공백을 걷어 내고, 실패하면 몇 번째 값인지 담아 에러를 돌려준다.
// %w 로 감싸 두면 호출한 쪽이 errors.Is 로 원인을 구분할 수 있다.
func parseCSV(line string) ([]int, error) {
	if strings.TrimSpace(line) == "" {
		return nil, nil
	}
	var out []int
	for i, part := range strings.Split(line, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("%d번째 값 %q: %w", i+1, part, err)
		}
		out = append(out, n)
	}
	return out, nil
}

// trimLeftDemo 는 TrimLeft(문자 집합 제거)와 TrimPrefix(접두사 한 번 제거)의 차이를 보여 준다.
func trimLeftDemo(s, p string) (left, prefix string) {
	return strings.TrimLeft(s, p), strings.TrimPrefix(s, p)
}

func demoConcat() {
	const n = 2000
	var a, b string
	plus := mallocs(func() { a = concatPlus(n, "x") })
	builder := mallocs(func() { b = concatBuilder(n, "x") })
	sink = a + b
	fmt.Println("두 결과가 같은가:", a == b, "/ 길이:", len(a))
	fmt.Println("실수 버전(+=) 할당 횟수가 더 많은가:", plus > builder)
	fmt.Println("Builder 할당 횟수가 10번 미만인가:", builder < 10)
}

func demoSplit() {
	in := "  go   is\tfun  "
	fmt.Printf("Split  : %q (조각 %d개)\n", splitWords(in), len(splitWords(in)))
	fmt.Printf("Fields : %q (조각 %d개)\n", fieldsWords(in), len(fieldsWords(in)))
	fmt.Printf("TrimSpace: %q\n", strings.TrimSpace(in))
}

func demoTrim() {
	left, prefix := trimLeftDemo("gogopher", "go")
	fmt.Printf("TrimLeft(\"gogopher\", \"go\")   = %q  (문자 g, o 를 계속 지움)\n", left)
	fmt.Printf("TrimPrefix(\"gogopher\", \"go\") = %q (접두사 go 를 딱 한 번)\n", prefix)
}

func demoAtoi() {
	line := "10, 20, abc, 40"
	fmt.Println("실수 버전:", parseCSVBad(line), "<- abc 가 조용히 0 이 됨")

	_, err := parseCSV(line)
	fmt.Println("고친 버전 에러:", err)
	fmt.Println("errors.Is(err, strconv.ErrSyntax):", errors.Is(err, strconv.ErrSyntax))

	_, err = parseCSV("99999999999999999999")
	fmt.Println("너무 큰 수는 ErrRange:", errors.Is(err, strconv.ErrRange))

	_, err = strconv.Atoi(" 42")
	fmt.Println("Atoi 는 공백을 걷어 주지 않는다:", err)

	nums, err := parseCSV("1, 2 ,3")
	fmt.Println("공백을 정리한 결과:", nums, err)
}

func main() {
	fmt.Println("== 이어 붙이기 ==")
	demoConcat()
	fmt.Println("== Split / Fields / TrimSpace ==")
	demoSplit()
	fmt.Println("== TrimLeft vs TrimPrefix ==")
	demoTrim()
	fmt.Println("== strconv.Atoi ==")
	demoAtoi()
}