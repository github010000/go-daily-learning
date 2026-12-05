package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Item 은 표 형태 출력 시연에 쓰는 단순한 값이다.
type Item struct {
	Name  string
	Price float64
	Qty   int
}

// ErrNotFound 는 %w 로 감쌌을 때 errors.Is 로 되찾을 수 있는지 보려는 센티널 에러다.
var ErrNotFound = errors.New("not found")

// formatRow 는 폭과 정밀도로 열을 맞춘다.
// %-8s: 왼쪽 정렬 폭 8, %8.2f: 폭 8 소수점 2자리, %4d: 폭 4.
func formatRow(it Item) string {
	return fmt.Sprintf("%-8s|%8.2f|%4d", it.Name, it.Price, it.Qty)
}

// writeReport 는 io.Writer 에 쓴다. Printf 대신 Fprintf 를 쓰면
// 같은 코드를 파일·네트워크·테스트용 버퍼에 그대로 재사용할 수 있다.
func writeReport(w io.Writer, items []Item) error {
	for _, it := range items {
		if _, err := fmt.Fprintf(w, "%s\n", formatRow(it)); err != nil {
			return err
		}
	}
	return nil
}

// flagsDemo 는 자주 쓰는 동사와 플래그를 한 번에 보여 준다.
func flagsDemo() []string {
	return []string{
		fmt.Sprintf("%6.2f", 3.14159),
		fmt.Sprintf("%08.3f", 3.14159),
		fmt.Sprintf("%+d", 5),
		fmt.Sprintf("%x", 255),
		fmt.Sprintf("%q", "hi"),
		fmt.Sprintf("%.3s", "golang"),
		// * 는 폭/정밀도를 인자로 받는다. 런타임에 열 너비를 정할 때 유용하다.
		fmt.Sprintf("%*d", 5, 42),
		fmt.Sprintf("%.*f", 2, 3.14159),
	}
}

// structDemo 는 %v, %+v, %#v 의 차이를 문자열로 돌려 준다.
func structDemo(it Item) [3]string {
	return [3]string{
		fmt.Sprintf("%v", it),
		fmt.Sprintf("%+v", it),
		fmt.Sprintf("%#v", it),
	}
}

// padKorean 은 폭이 바이트가 아니라 rune(문자) 개수 기준임을 보여 준다.
// 한글은 화면에서 영문보다 넓게 그려지는 경우가 많아 열이 어긋날 수 있다.
func padKorean(s string) string {
	return fmt.Sprintf("[%-6s]", s)
}

// badVerb 는 동사와 인자 타입이 맞지 않을 때를 보여 준다.
// 포맷을 인자로 받아서 go vet 의 정적 검사를 피하고 런타임 동작만 관찰한다.
func badVerb(format string, arg any) string {
	return fmt.Sprintf(format, arg)
}

// findLost 는 %v 로 에러를 문자열화해서 원인 체인을 끊어 버린다(실수 버전).
func findLost(id int) error {
	return fmt.Errorf("find %d: %v", id, ErrNotFound)
}

// findWrapped 는 %w 로 감싸 errors.Is 가 통하게 한다(고친 버전).
func findWrapped(id int) error {
	return fmt.Errorf("find %d: %w", id, ErrNotFound)
}

// parseLoose 는 Sscanf 로 정수를 읽는다(실수 버전).
// 포맷을 다 소비하면 뒤에 남은 글자는 신경 쓰지 않고 성공을 돌려 준다.
func parseLoose(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// parseStrict 는 문자열 전체가 정수여야 성공한다(고친 버전).
func parseStrict(s string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(s))
}

// scanTwo 는 Sscan 으로 정수 두 개를 읽는다. 개행도 공백처럼 취급한다.
func scanTwo(s string) (a, b, n int, err error) {
	n, err = fmt.Sscan(s, &a, &b)
	return
}

// scanlnTwo 는 Sscanln 으로 읽는다. 개행을 만나면 멈춘다.
func scanlnTwo(s string) (a, b, n int, err error) {
	n, err = fmt.Sscanln(s, &a, &b)
	return
}

func showFormat() {
	fmt.Println("== 폭과 정밀도 ==")
	items := []Item{{"apple", 1.5, 3}, {"melon", 12.345, 10}}
	if err := writeReport(os.Stdout, items); err != nil {
		fmt.Println("쓰기 실패:", err)
	}
	for _, s := range flagsDemo() {
		fmt.Printf("  [%s]\n", s)
	}
	for _, s := range structDemo(items[0]) {
		fmt.Println("  구조체:", s)
	}
	fmt.Println("  한글 패딩:", padKorean("한글"), padKorean("abc"))
}

func showBadVerb() {
	fmt.Println("== 실수: 동사와 타입 불일치 ==")
	// Println 의 첫 인수에 % 동사를 넣으면 vet 이 잡는다. 설명은 앞쪽 문자열로,
	// 결과는 뒤쪽 인수로 분리해서 찍는다.
	fmt.Println("실수 버전 (숫자 동사에 문자열):", badVerb("%d", "hi"))
	fmt.Println("고친 버전 (범용 동사):", badVerb("%v", "hi"))
	fmt.Println("인자 부족:", badVerb("%d %d", 1))
}

func showErrorf() {
	fmt.Println("== Errorf: v 동사와 w 동사 ==")
	lost := findLost(7)
	wrapped := findWrapped(7)
	fmt.Println("실수 버전 메시지:", lost, "/ Is:", errors.Is(lost, ErrNotFound))
	fmt.Println("고친 버전 메시지:", wrapped, "/ Is:", errors.Is(wrapped, ErrNotFound))
}

func showScan() {
	fmt.Println("== Scan 계열의 함정 ==")
	n, err := parseLoose("12abc")
	fmt.Println("실수 버전 Sscanf(\"12abc\"):", n, "에러 있음:", err != nil)
	n, err = parseStrict("12abc")
	fmt.Println("고친 버전 Atoi(\"12abc\"):", n, "에러 있음:", err != nil)

	a, b, c, err := scanTwo("1\n2")
	fmt.Println("Sscan 개행 포함:", a, b, "읽은 개수:", c, "에러 있음:", err != nil)
	a, b, c, err = scanlnTwo("1\n2")
	fmt.Println("Sscanln 개행 포함:", a, b, "읽은 개수:", c, "에러:", err)
}

func main() {
	showFormat()
	showBadVerb()
	showErrorf()
	showScan()
}