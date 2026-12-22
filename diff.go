package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

type diffFile struct {
	path           string
	added, removed int
	hunks          []string
}

// Summarize a unified diff from stdin within a strict UTF-8 byte budget so
// smaller models and omv-inspect can review changes without blowing context.
func diffSummary(in io.Reader, out io.Writer, limit int) error {
	const maxInput = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(in, maxInput+1))
	if err != nil {
		return err
	}
	if len(raw) > maxInput {
		return errors.New("diff exceeds 16 MiB")
	}
	if !utf8.Valid(raw) {
		return errors.New("invalid UTF-8 input")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return errors.New("empty diff input")
	}
	var files []diffFile
	cur := -1
	inHunk := false
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 64*1024), 2<<20)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "diff --git "):
			fields := strings.Fields(line)
			path := ""
			if len(fields) >= 4 {
				path = strings.TrimPrefix(fields[3], "b/")
			}
			files = append(files, diffFile{path: path})
			cur = len(files) - 1
			inHunk = false
		case strings.HasPrefix(line, "+++ "):
			p := strings.TrimSpace(strings.TrimPrefix(line, "+++ "))
			p = strings.TrimPrefix(p, "b/")
			if p == "/dev/null" {
				// Keep deleted file path from diff --git or previous --- line.
				continue
			}
			if cur < 0 {
				files = append(files, diffFile{path: p})
				cur = len(files) - 1
			} else if p != "" {
				files[cur].path = p
			}
			inHunk = false
		case strings.HasPrefix(line, "--- "):
			if cur < 0 {
				p := strings.TrimSpace(strings.TrimPrefix(line, "--- "))
				p = strings.TrimPrefix(p, "a/")
				if p != "" && p != "/dev/null" {
					files = append(files, diffFile{path: p})
					cur = len(files) - 1
				}
			}
			inHunk = false
		case strings.HasPrefix(line, "@@ "):
			if cur < 0 {
				files = append(files, diffFile{path: "(patch)"})
				cur = 0
			}
			inHunk = true
			files[cur].hunks = append(files[cur].hunks, line)
		case inHunk && cur >= 0:
			if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
				files[cur].added++
				files[cur].hunks = append(files[cur].hunks, line)
			} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
				files[cur].removed++
				files[cur].hunks = append(files[cur].hunks, line)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no unified diff hunks found")
	}
	totalAdd, totalDel := 0, 0
	for _, f := range files {
		totalAdd += f.added
		totalDel += f.removed
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Files changed: %d (+%d -%d)\n", len(files), totalAdd, totalDel)
	for _, f := range files {
		fmt.Fprintf(&buf, "  %s (+%d -%d)\n", f.path, f.added, f.removed)
	}
	buf.WriteByte('\n')
	for _, f := range files {
		if len(f.hunks) == 0 {
			continue
		}
		fmt.Fprintf(&buf, "=== %s (+%d -%d) ===\n", f.path, f.added, f.removed)
		for _, h := range f.hunks {
			buf.WriteString(h)
			buf.WriteByte('\n')
		}
	}
	if limit > 0 && buf.Len() > limit {
		return clip(bytes.NewReader(buf.Bytes()), out, limit)
	}
	_, err = out.Write(buf.Bytes())
	return err
}
