package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	watchdogMaxReadBytes   = 32 * 1024
	watchdogDefaultExcerpt = 1536
	watchdogWarnSizeBytes  = 8192
	watchdogContractTag    = "[OMV watchdog"
)

var watchdogCandidates = []string{
	filepath.Join(".vibe", "omv-watchdog.md"),
	"WATCHDOG.md",
}

// findWatchdog checks project-local review-only priority files without
// following symlinks or walking outside the given root directory.
func findWatchdog(root string) (relPath string, absPath string, size int64, ok bool) {
	if root == "" || !filepath.IsAbs(root) {
		return "", "", 0, false
	}
	cleanRoot := filepath.Clean(root)
	for _, rel := range watchdogCandidates {
		candidate := filepath.Join(cleanRoot, rel)
		info, err := os.Lstat(candidate)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
			continue
		}
		return filepath.ToSlash(rel), candidate, info.Size(), true
	}
	return "", "", 0, false
}

// readWatchdogExcerpt reads, secret-redacts and head-tail clips a project-local
// watchdog file for on-demand injection into oracle review briefs only.
func readWatchdogExcerpt(root string, maxBytes int) (relPath string, excerpt string, ok bool) {
	rel, abs, _, found := findWatchdog(root)
	if !found {
		return "", "", false
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", "", false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, watchdogMaxReadBytes))
	if err != nil {
		return "", "", false
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return "", "", false
	}
	clean, _ := redactSecrets(text)
	if maxBytes <= 0 {
		maxBytes = watchdogDefaultExcerpt
	}
	if len(clean) > maxBytes {
		var buf bytes.Buffer
		_ = clipHeadTail(strings.NewReader(clean), &buf, maxBytes)
		if buf.Len() > 0 {
			clean = strings.TrimSpace(buf.String())
		}
	}
	return rel, clean, clean != ""
}
