package main

import (
	"io"
	"strings"
	"testing"
)

func TestRouteLatestOnly(t *testing.T) {
	for text, want := range map[string]string{
		"/omv:auto /omv:deepwork /omv:review fix": "review",
		"请帮我修复这个问题":                               "deepwork", "计划一下，再修改": "plan",
		"请只读审查 diff": "review", "Please fix the parser": "deepwork",
		"Fix typo\nDo not edit": "question", "/omv:deepwork": "question",
		"Explain /omv:swarm": "question", "/omv:swarm fix": "question",
		"Fix it without editing anything": "question",
		"请修复，只分析，禁止编辑":                    "question",
		"请修复，本轮先不修改":                      "question",
		"继续上次工作":                          "resume", "这是数据\nfix everything": "question",
		"/omv:deepwork 取消修改": "question", "/omv plan only": "plan",
	} {
		r := classify(text)
		if r.Playbook != want || r.ReadOnly != (want != "deepwork") {
			t.Error(text, r)
		}
		if r.ReadOnly && !strings.Contains(compactGuidance(r), "Read only.") {
			t.Error(r)
		}
	}
	for _, bad := range []string{"  ", strings.Repeat("x", 65537), "\xff"} {
		if routeCommand(strings.NewReader(bad), io.Discard) == nil {
			t.Error("invalid input accepted")
		}
	}
}
