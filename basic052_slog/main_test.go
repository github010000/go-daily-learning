package main

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

// 고친 버전이 user, age 를 독립된 key=value 필드로 남기는지 검증합니다.
// 필드로 남아야 나중에 검색·집계가 가능하기 때문입니다.
func TestStructuredFixed(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []string
	}{
		{"키-값 쌍", structuredFixed(), []string{"level=INFO", "msg=login", "user=kim", "age=30"}},
		{"slog.Attr", typedAttrs(), []string{"msg=login", "user=kim", "age=30"}},
		{"With 공통 속성", withDemo(), []string{"request_id=abc-1", "msg=start", "msg=done"}},
		{"그룹", groupText(), []string{"req.method=GET", "req.status=200"}},
		{"브리지", legacyBridge(), []string{"level=INFO", "msg=legacy"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, w := range tc.want {
				if !strings.Contains(tc.out, w) {
					t.Errorf("출력 %q 에 %q 가 없음", tc.out, w)
				}
			}
		})
	}
}

// 레벨 임계값 이상의 로그만 남는지 검증합니다. 기본(Info)에서 Debug 가 사라지는 것이 초심자가 가장 자주 놀라는 점입니다.
func TestLevels(t *testing.T) {
	tests := []struct {
		name  string
		level slog.Level
		lines int
	}{
		{"Debug", slog.LevelDebug, 4},
		{"Info", slog.LevelInfo, 3},
		{"Warn", slog.LevelWarn, 2},
		{"Error", slog.LevelError, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countLines(levelDemo(tc.level)); got != tc.lines {
				t.Errorf("줄 수 = %d, 기대 %d", got, tc.lines)
			}
		})
	}
}

// LevelVar 로 레벨을 바꾸면 이후 로그부터 반영되는지 검증합니다.
func TestDynamicLevel(t *testing.T) {
	before, after := dynamicLevel()
	if before != 0 || after != 1 {
		t.Errorf("before=%d after=%d, 기대 0, 1", before, after)
	}
}

// JSON 핸들러 출력이 실제로 유효한 JSON 이고 그룹이 중첩 객체가 되는지 검증합니다.
func TestJSONHandler(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(jsonLog()), &m); err != nil {
		t.Fatalf("JSON 파싱 실패: %v", err)
	}
	if m["level"] != "INFO" || m["msg"] != "login" || m["user"] != "kim" || m["age"] != float64(30) {
		t.Errorf("예상과 다른 내용: %v", m)
	}
	if _, ok := m["time"]; ok {
		t.Error("time 이 제거되어야 함")
	}

	var g map[string]any
	if err := json.Unmarshal([]byte(groupJSON()), &g); err != nil {
		t.Fatalf("JSON 파싱 실패: %v", err)
	}
	req, ok := g["req"].(map[string]any)
	if !ok || req["method"] != "GET" || req["status"] != float64(200) {
		t.Errorf("req 그룹이 중첩 객체가 아님: %v", g)
	}
}