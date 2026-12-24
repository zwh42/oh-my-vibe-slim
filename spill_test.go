package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSpillStorageAndBM25(t *testing.T) {
	base := t.TempDir()
	memDir := t.TempDir()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(memDir, 0755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("OMV_MEMORY_DIR", memDir)
		if _, _, err := saveSpill(base, "r1", "/wt", "r1", "", "omv", "bash", "hello"); err == nil {
			t.Fatal("accepted world-readable OMV_MEMORY_DIR")
		}
		if err := os.Chmod(memDir, 0700); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Setenv("OMV_MEMORY_DIR", memDir)
	}

	raw := strings.Join([]string{
		"line 1 info boot completed",
		"Authorization: Bearer abcdefghijklmnopqrstuvwx",
		"api_key=\"supersecretvalue12345\"",
		"sk-1234567890abcdefghijklmnop",
		"FAIL payment timeout in chargeInvoice",
		"南桥仓库库存不足需要核对批次",
		strings.Repeat("noise line ok\n", 40),
	}, "\n")
	e1, _, err := saveSpill(base, "r1", "/wt", "c1", "r1", "explore", "file_system.bash", raw)
	if err != nil {
		t.Fatal(err)
	}
	if !e1.Redacted || e1.Agent != "explore" || e1.ID != "s1" {
		t.Fatalf("unexpected entry: %+v", e1)
	}
	text, _, err := readSpillLines(base, "r1", "/wt", "s1", 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"abcdefghijklmnopqrstuvwx", "supersecretvalue12345", "sk-1234567890abcdefghijklmnop"} {
		if strings.Contains(text, secret) {
			t.Fatalf("secret leaked in spill: %s", text)
		}
	}
	if !strings.Contains(text, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] marker: %s", text)
	}

	// Second spill adds corpus diversity for BM25 ranking.
	if _, _, err := saveSpill(base, "r1", "/wt", "r1", "", "omv", "grep", strings.Repeat("ordinary match ok\n", 25)); err != nil {
		t.Fatal(err)
	}

	hits, err := searchSpills(base, "r1", "/wt", "chargeInvoice timeout", 5)
	if err != nil || len(hits) == 0 || hits[0].ID != "s1" || !strings.Contains(hits[0].Snippet, "chargeInvoice") {
		t.Fatalf("unexpected English BM25 hits: %+v err=%v", hits, err)
	}
	cjkHits, err := searchSpills(base, "r1", "/wt", "南桥仓库", 5)
	if err != nil || len(cjkHits) == 0 || !strings.Contains(cjkHits[0].Snippet, "南桥仓库") {
		t.Fatalf("unexpected CJK BM25 hits: %+v err=%v", cjkHits, err)
	}

	// Scope isolation across session and worktree.
	for _, scope := range [][2]string{{"r2", "/wt"}, {"r1", "/other"}} {
		entries, err := listSpills(base, scope[0], scope[1])
		if err != nil || len(entries) != 0 {
			t.Fatalf("scope leak for %v: %+v err=%v", scope, entries, err)
		}
	}

	// Purge removes spills and agent map.
	t.Setenv("OMV_SPILL", "1")
	recordAgentRole(base, "r1", "/wt", "c1", "explore")
	if err := purgeSpills(base, "r1", "/wt"); err != nil {
		t.Fatal(err)
	}
	entries, err := listSpills(base, "r1", "/wt")
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected empty after purge: %+v err=%v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(memDir, "agents", scopeHash(base, "r1", "/wt")+".json")); !os.IsNotExist(err) {
		t.Fatalf("expected agent map removed on purge, err=%v", err)
	}
}

func TestSpillRedactionAndTruncation(t *testing.T) {
	pem := "-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEAtest\n-----END RSA PRIVATE KEY-----"
	redacted, ok := redactSecrets(pem + "\nghp_1234567890abcdefghij\nAKIAIOSFODNN7EXAMPLE")
	if !ok || strings.Contains(redacted, "MIIEp") || strings.Contains(redacted, "ghp_") || strings.Contains(redacted, "AKIA") {
		t.Fatalf("incomplete redaction: %s", redacted)
	}
	base, memDir := t.TempDir(), t.TempDir()
	_ = os.Chmod(memDir, 0700)
	t.Setenv("OMV_MEMORY_DIR", memDir)
	huge := strings.Repeat("abcdefghij", (spillMaxEntryBytes/10)+500)
	e, _, err := saveSpill(base, "big", "/wt", "big", "", "omv", "bash", huge)
	if err != nil || !e.Truncated || e.Bytes > spillMaxEntryBytes+128 {
		t.Fatalf("expected capped truncated entry, got %+v err=%v", e, err)
	}
}
