package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"log/slog"
	"strings"
)

// noTime 은 time 속성을 지웁니다.
// 왜: 시각이 찍히면 실행할 때마다 출력이 달라져서 비교·테스트가 불가능해집니다.
// 실제 서비스에서는 지우지 마세요. 시연용입니다.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

// newText 는 key=value 형태의 Text 핸들러 로거를 만듭니다.
func newText(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: noTime}))
}

// newJSON 은 한 줄에 JSON 객체 하나를 쓰는 핸들러 로거를 만듭니다.
func newJSON(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: noTime}))
}

// countLines 는 로그 줄 수를 셉니다. 로그 한 건은 항상 줄바꿈으로 끝납니다.
func countLines(s string) int {
	return strings.Count(s, "\n")
}

// classicLog 는 옛 log 패키지: 값을 문자열 안에 섞어 넣을 수밖에 없습니다.
func classicLog() string {
	var buf bytes.Buffer
	l := log.New(&buf, "", 0)
	l.Printf("login user=%s age=%d", "kim", 30)
	return buf.String()
}

// sprintfMistake 는 실수 버전: 값을 메시지 문자열에 Sprintf 로 구겨 넣습니다.
// 출력에서 user, age 가 독립된 필드가 아니라 msg 한 덩어리가 됩니다.
func sprintfMistake() string {
	var buf bytes.Buffer
	l := newText(&buf, slog.LevelInfo)
	l.Info(fmt.Sprintf("login user=%s age=%d", "kim", 30))
	return buf.String()
}

// structuredFixed 는 고친 버전: 메시지는 고정 문자열, 값은 키-값 쌍으로 넘깁니다.
func structuredFixed() string {
	var buf bytes.Buffer
	l := newText(&buf, slog.LevelInfo)
	l.Info("login", "user", "kim", "age", 30)
	return buf.String()
}

// oddArgsMistake 는 실수 버전: 키-값 인자 개수가 홀수입니다.
// 리터럴로 쓰면 go vet 이 잡아 주므로, 슬라이스로 넘겨 vet 을 피해 런타임 결과를 보여 줍니다.
func oddArgsMistake() string {
	var buf bytes.Buffer
	l := newText(&buf, slog.LevelInfo)
	args := []any{"user", "kim", "age"} // 마지막 "age" 에 짝이 되는 값이 없음
	l.Info("login", args...)
	return buf.String()
}

// typedAttrs 는 고친 버전: slog.Attr 로 타입을 명시하면 짝이 어긋날 수 없습니다.
func typedAttrs() string {
	var buf bytes.Buffer
	l := newText(&buf, slog.LevelInfo)
	l.LogAttrs(nil, slog.LevelInfo, "login", slog.String("user", "kim"), slog.Int("age", 30))
	return buf.String()
}

// levelDemo 는 네 레벨을 모두 한 번씩 찍고, 임계값 이상만 남는 것을 보여 줍니다.
func levelDemo(level slog.Leveler) string {
	var buf bytes.Buffer
	l := newText(&buf, level)
	l.Debug("debug msg")
	l.Info("info msg")
	l.Warn("warn msg")
	l.Error("error msg")
	return buf.String()
}

// dynamicLevel 은 LevelVar 로 실행 중에 레벨을 바꿉니다.
// 반환값: 레벨 변경 전·후에 Debug 로그가 몇 줄 남았는지.
func dynamicLevel() (before, after int) {
	var buf bytes.Buffer
	var lv slog.LevelVar // 기본값은 Info
	l := newText(&buf, &lv)
	l.Debug("a")
	before = countLines(buf.String())
	lv.Set(slog.LevelDebug)
	l.Debug("b")
	after = countLines(buf.String())
	return before, after
}

// jsonLog 는 JSON 핸들러 출력입니다. 로그 수집기가 그대로 파싱할 수 있습니다.
func jsonLog() string {
	var buf bytes.Buffer
	newJSON(&buf, slog.LevelInfo).Info("login", "user", "kim", "age", 30)
	return buf.String()
}

// withDemo 는 With 로 공통 속성을 붙인 로거를 만들어 두 번 씁니다.
func withDemo() string {
	var buf bytes.Buffer
	base := newText(&buf, slog.LevelInfo)
	l := base.With("request_id", "abc-1")
	l.Info("start")
	l.Info("done")
	return buf.String()
}

// withMistake 는 실수 버전: With 의 반환값을 버렸습니다. 원본 로거는 바뀌지 않습니다.
func withMistake() string {
	var buf bytes.Buffer
	l := newText(&buf, slog.LevelInfo)
	l.With("request_id", "abc-1") // 새 로거를 돌려줄 뿐, l 은 그대로
	l.Info("start")
	return buf.String()
}

// groupJSON 은 WithGroup 이 JSON 에서 중첩 객체가 되는 것을 보여 줍니다.
func groupJSON() string {
	var buf bytes.Buffer
	newJSON(&buf, slog.LevelInfo).WithGroup("req").Info("handled", "method", "GET", "status", 200)
	return buf.String()
}

// groupText 는 같은 그룹이 Text 에서 req.method 처럼 점으로 이어지는 것을 보여 줍니다.
func groupText() string {
	var buf bytes.Buffer
	newText(&buf, slog.LevelInfo).WithGroup("req").Info("handled", "method", "GET", "status", 200)
	return buf.String()
}

// legacyBridge 는 log.Logger 형태만 받는 옛 코드에 slog 핸들러를 연결합니다.
func legacyBridge() string {
	var buf bytes.Buffer
	h := slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: noTime})
	old := slog.NewLogLogger(h, slog.LevelInfo)
	old.Print("legacy")
	return buf.String()
}

func show(title, out string) {
	fmt.Printf("[%s]\n%s", title, out)
}

func main() {
	show("옛 log 패키지", classicLog())
	show("실수 버전: Sprintf 로 메시지에 값 섞기", sprintfMistake())
	show("고친 버전: 키-값 쌍", structuredFixed())
	show("실수 버전: 인자 개수가 홀수", oddArgsMistake())
	show("고친 버전: slog.Attr 로 타입 명시", typedAttrs())
	show("레벨 Info (기본)", levelDemo(slog.LevelInfo))
	show("레벨 Debug", levelDemo(slog.LevelDebug))
	b, a := dynamicLevel()
	fmt.Println("LevelVar 변경 전 Debug 줄 수:", b, "/ 변경 후:", a)
	show("JSON 핸들러", jsonLog())
	show("With 로 공통 속성", withDemo())
	show("실수 버전: With 반환값 버림", withMistake())
	show("WithGroup (Text)", groupText())
	show("WithGroup (JSON)", groupJSON())
	show("log.Logger 브리지", legacyBridge())
}