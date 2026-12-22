package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestByteUnitsAndClipping(t *testing.T) {
	for input, want := range map[string]int{"1": 1, "200000": 200000, "200kB": 200000, "200KiB": 204800, "1m": 1000000, "1MiB": 1048576, "1073741824": 1 << 30, "auto": 0} {
		n, err := parseBytes(input)
		if err != nil || n != want {
			t.Fatal(input, n, err)
		}
	}
	for _, s := range []string{"", "0", "-1", "200.0KB", "1073741825", "2048MiB", "50000GB", "oracle=1k", "k", "10 k", "9999999999999999999999999"} {
		if _, err := parseBytes(s); err == nil {
			t.Error(s)
		}
	}
	for _, tt := range []struct {
		limit int
		want  string
		short bool
	}{{1, "", true}, {3, "你", true}, {5, "你", true}, {7, "你🌍", true}, {8, "你🌍!", false}} {
		var out bytes.Buffer
		err := clip(strings.NewReader("你🌍!"), &out, tt.limit)
		if (err != nil) != tt.short || out.String() != tt.want {
			t.Fatal(tt, out.String(), err)
		}
	}
	if clip(bytes.NewReader([]byte{0xff}), io.Discard, 8) == nil {
		t.Fatal("accepted invalid UTF-8")
	}
	// Head-tail mode keeps both head and tail (where errors live) within strict UTF-8 byte budget.
	var okBuf bytes.Buffer
	if err := clipHeadTail(strings.NewReader("short log\n"), &okBuf, 128); err != nil || okBuf.String() != "short log\n" {
		t.Fatal(okBuf.String(), err)
	}
	longLog := "HEADER_START\n" + strings.Repeat("噪声line-padding-0123456789\n", 40) + "FATAL: ERR_TAIL_99\n"
	var ht bytes.Buffer
	err := clipHeadTail(strings.NewReader(longLog), &ht, 200)
	if err == nil || len(ht.Bytes()) > 200 || !strings.HasPrefix(ht.String(), "HEADER") ||
		!strings.Contains(ht.String(), "omitted ") || !strings.Contains(ht.String(), "ERR_TAIL_99") {
		t.Fatalf("bad head-tail clip (len=%d err=%v): %q", len(ht.Bytes()), err, ht.String())
	}
	if clipHeadTail(bytes.NewReader([]byte{0xff}), io.Discard, 128) == nil {
		t.Fatal("head-tail accepted invalid UTF-8")
	}
	var tiny bytes.Buffer
	if err := clipHeadTail(strings.NewReader("你🌍!"), &tiny, 5); err == nil || tiny.String() != "你" {
		t.Fatalf("tiny head-tail fallback: %q %v", tiny.String(), err)
	}
}

func TestCombinedBudgets(t *testing.T) {
	for _, mode := range []string{"auto", "static"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, ".vibe")
			opts := []string{"--mode", mode, "--context", "200k", "--context-bytes", "200KiB"}
			var p installPlan
			raw := execute(t, root, "install", append(opts, "--dry-run", "--json")...)
			if err := json.Unmarshal([]byte(raw), &p); err != nil {
				t.Fatal(err)
			}
			if p.TextBytes != 204800 || p.Roles["omv"].Readers != 1 || p.Roles["oracle"].Tokens != 200000 || p.Roles["omv"].Tokens != 200000 || p.Roles["omv"].Brief != 1024 {
				t.Fatal(raw)
			}
			missing(t, base)
			refuse(t, root, "install", "--context-bytes", "0")
			execute(t, root, "install", opts...)
			for _, file := range []string{primary, inspector, roleFiles["fixer"], plugin + "/skills/swarm/SKILL.md"} {
				if !strings.Contains(read(t, filepath.Join(base, file)), "204800 UTF-8 bytes") {
					t.Error(file)
				}
			}
			execute(t, root, "disable")
			refuse(t, root, "clip")
			execute(t, root, "enable")
			if !strings.Contains(execute(t, root, "install"), "Already installed") {
				t.Error("lost limits")
			}
			if got := execute(t, root, "doctor"); !strings.Contains(got, "204800 bytes") {
				t.Fatal(got)
			}
			execute(t, root, "install", "--context-bytes", "auto")
			state, err := inspect(base)
			if err != nil || state.TextBytes != 0 || state.Contexts["omv"] != 200000 {
				t.Fatal(state, err)
			}
			refuse(t, root, "clip")
			execute(t, root, "uninstall")
			missing(t, base)
		})
	}
}

func TestSetupByteWindow(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	err := setup([]string{"--lang", "zh-CN", "--project", dir}, strings.NewReader("bytes=9zz\n200k bytes=200KB\n是\n"), &out)
	if err != nil || !strings.Contains(out.String(), "字节格式无效") || !strings.Contains(out.String(), "200000 个 UTF-8 字节") {
		t.Fatal(out.String(), err)
	}
	p, err := preview([]string{"--project", dir})
	if err != nil || p.TextBytes != 200000 || p.Roles["omv"].Tokens != 200000 {
		t.Fatal(p, err)
	}
}

func TestCompactTurnAndCombination(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(t.TempDir(), "session")
	event := turn{Event: "pre_agent", InputKind: "user", Agent: "omv", Session: "session", Dir: dir, CWD: root, Prompt: "/omv:auto /omv:review /omv:deepwork /omv:swarm data"}
	p := policy{Contexts: windows{"omv": 200000}, TextBytes: 16, Project: filepath.Join(root, ".vibe")}
	write(t, filepath.Join(p.Project, "config.toml"), "[models.shared]\nmax_context_length=512000\n")
	for _, used := range []int{99999, 100000, 149999, 150000} {
		fakeSummary(t, dir, "shared", 200000, used)
		got := turnBudget(event, p)
		if !strings.Contains(got, "at most 1.") || !strings.Contains(got, "Stay read-only") || !strings.Contains(got, "input exceeds") ||
			strings.Contains(got, "verified the leading") || strings.Contains(got, "cancellations") != (used >= 100000) ||
			strings.Contains(got, "Start no optional work") != (used >= 150000) {
			t.Fatal(used, got)
		}
	}
	fakeSummary(t, dir, "shared", 64000, 32000)
	event.Prompt = "你你你你你你"
	got := turnBudget(event, p)
	if !strings.Contains(got, "cancellations") || !strings.Contains(got, "input exceeds") || strings.Contains(got, "你") {
		t.Fatal(got)
	}
	event.Prompt = "Explain /omv:auto /omv:plan"
	if event.coordinationHint() != "" {
		t.Fatal("prose is not a command list")
	}
}

func TestManualCeilingSurvivesMissingHook(t *testing.T) {
	dir := t.TempDir()
	execute(t, dir, "install", "--context", "64k", "--context-bytes", "4KiB")
	for _, name := range []string{primary, inspector, roleFiles["fixer"], plugin + "/skills/auto/SKILL.md"} {
		s := read(t, filepath.Join(dir, ".vibe", name))
		if !strings.Contains(s, "<128K tier") || !strings.Contains(s, "4096 UTF-8 bytes") {
			t.Fatal(s)
		}
	}
}

func TestFixedPromptSizes(t *testing.T) {
	// Keep fixed prompt overhead tight for 200K / mid-size models.
	for path, limit := range map[string]int{
		primary:                              2000,
		inspector:                            1350,
		roleFiles["fixer"]:                   1450,
		roleFiles["oracle"]:                  1400,
		plugin + "/skills/auto/SKILL.md":     1700,
		plugin + "/skills/plan/SKILL.md":     1850,
		plugin + "/skills/review/SKILL.md":   2750,
		plugin + "/skills/deepwork/SKILL.md": 4000,
		plugin + "/skills/swarm/SKILL.md":    3650,
	} {
		data, err := bundle.ReadFile("payload/" + path)
		if err != nil || len(data) > limit {
			t.Errorf("%s: %v, %d bytes (limit %d)", path, err, len(data), limit)
		}
	}
}
