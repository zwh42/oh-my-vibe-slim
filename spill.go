package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	spillMaxEntryBytes = 4 << 20
	spillMaxScopeBytes = 32 << 20
	spillChunkLines    = 20
	spillDefaultLimit  = 12 * 1024
	spillMaxAgents     = 256
)

type spillEntry struct {
	ID              string `json:"id"`
	Seq             int    `json:"seq"`
	SessionID       string `json:"session_id"`
	ParentSessionID string `json:"parent_session_id,omitempty"`
	Agent           string `json:"agent"`
	Tool            string `json:"tool"`
	Bytes           int    `json:"bytes"`
	Lines           int    `json:"lines"`
	Redacted        bool   `json:"redacted,omitempty"`
	Truncated       bool   `json:"truncated,omitempty"`
	File            string `json:"file"`
}

type spillHit struct {
	ID        string  `json:"id"`
	Tool      string  `json:"tool"`
	Agent     string  `json:"agent"`
	SessionID string  `json:"session_id"`
	StartLine int     `json:"start_line"`
	EndLine   int     `json:"end_line"`
	Score     float64 `json:"score"`
	Snippet   string  `json:"snippet"`
}

var secretPatterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`), "[REDACTED]"},
	{regexp.MustCompile(`(?i)\b(Bearer)\s+[A-Za-z0-9._~+/=-]{16,}`), "$1 [REDACTED]"},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`), "[REDACTED]"},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}`), "[REDACTED]"},
	{regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`), "[REDACTED]"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`), "[REDACTED]"},
	{regexp.MustCompile(`(?i)\b(api_?key|secret|access_?token|auth_?token|password)\b(\s*[:=]\s*["']?)[^\s"',;]{12,}`), "$1$2[REDACTED]"},
}

func redactSecrets(text string) (string, bool) {
	redacted := false
	out := text
	for _, pat := range secretPatterns {
		if !pat.re.MatchString(out) {
			continue
		}
		redacted = true
		out = pat.re.ReplaceAllString(out, pat.repl)
	}
	return out, redacted
}

func validateMemoryDir() (string, error) {
	dir := os.Getenv("OMV_MEMORY_DIR")
	if !filepath.IsAbs(dir) {
		return "", errors.New("requires an absolute private OMV_MEMORY_DIR")
	}
	clean := filepath.Clean(dir)
	info, err := os.Lstat(clean)
	if err != nil || !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", errors.New("use an existing private OMV_MEMORY_DIR (0700, no symlink)")
	}
	return clean, nil
}

func canonicalPath(p string) string {
	clean := filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		return filepath.Clean(resolved)
	}
	return clean
}

func scopeHash(base, rootSession, worktree string) string {
	key, _ := json.Marshal([]string{canonicalPath(base), strings.TrimSpace(rootSession), canonicalPath(worktree)})
	return fmt.Sprintf("%x", sha256.Sum256(key))
}

func spillDirPath(base, rootSession, worktree string, create bool) (string, error) {
	if strings.TrimSpace(rootSession) == "" || strings.TrimSpace(worktree) == "" || !filepath.IsAbs(base) {
		return "", errors.New("spill requires base path, session_id and worktree")
	}
	memDir, err := validateMemoryDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(memDir, "spills")
	dir := filepath.Join(root, scopeHash(base, rootSession, worktree))
	if create {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		if runtime.GOOS != "windows" {
			_ = os.Chmod(root, 0700)
			_ = os.Chmod(dir, 0700)
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", errors.New("invalid spill directory permissions or symlink")
	}
	return dir, nil
}

func agentMapPath(base, rootSession, worktree string, create bool) (string, error) {
	if strings.TrimSpace(rootSession) == "" || strings.TrimSpace(worktree) == "" || !filepath.IsAbs(base) {
		return "", errors.New("missing scope for agent map")
	}
	memDir, err := validateMemoryDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(memDir, "agents")
	if create {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		if runtime.GOOS != "windows" {
			_ = os.Chmod(dir, 0700)
		}
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", errors.New("invalid agent map directory")
	}
	return filepath.Join(dir, scopeHash(base, rootSession, worktree)+".json"), nil
}

// Record session_id -> agent_name during pre_agent (since Vibe post_tool
// payloads omit agent_name). Only active when OMV_MEMORY_DIR and OMV_SPILL=1.
func recordAgentRole(base, rootSession, worktree, sessionID, agentName string) {
	if os.Getenv("OMV_SPILL") != "1" || os.Getenv("OMV_MEMORY_DIR") == "" || sessionID == "" || agentName == "" {
		return
	}
	path, err := agentMapPath(base, rootSession, worktree, true)
	if err != nil {
		return
	}
	m := map[string]string{}
	_ = readSmallJSON(path, &m)
	if len(m) >= spillMaxAgents && m[sessionID] == "" {
		return
	}
	if m[sessionID] == agentName {
		return
	}
	m[sessionID] = agentName
	data, err := json.Marshal(m)
	if err != nil || len(data) > 65536 {
		return
	}
	_ = writePrivateFile(path, data)
}

func lookupAgentRole(base, rootSession, worktree, sessionID, parentSession string) string {
	if path, err := agentMapPath(base, rootSession, worktree, false); err == nil {
		m := map[string]string{}
		if readSmallJSON(path, &m) {
			if name := m[sessionID]; name != "" {
				return name
			}
		}
	}
	if parentSession != "" {
		return "child"
	}
	return "main"
}

func writePrivateFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".omv-tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if runtime.GOOS != "windows" {
		if err := f.Chmod(0600); err != nil {
			f.Close()
			return err
		}
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func readSpillIndex(dir string) ([]spillEntry, error) {
	path := filepath.Join(dir, "index.jsonl")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return nil, errors.New("invalid spill index")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []spillEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var e spillEntry
		if json.Unmarshal([]byte(line), &e) == nil && e.ID != "" && e.File != "" && filepath.IsLocal(e.File) {
			entries = append(entries, e)
		}
	}
	return entries, scanner.Err()
}

func writeSpillIndex(dir string, entries []spillEntry) error {
	var buf strings.Builder
	for _, e := range entries {
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return writePrivateFile(filepath.Join(dir, "index.jsonl"), []byte(buf.String()))
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

func saveSpill(base, rootSession, worktree, sessionID, parentSession, agent, tool, text string) (spillEntry, string, error) {
	var zero spillEntry
	dir, err := spillDirPath(base, rootSession, worktree, true)
	if err != nil {
		return zero, "", err
	}
	lock := filepath.Join(dir, "spill.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		return zero, "", errors.New("spill store busy")
	}
	defer os.Remove(lock)

	entries, err := readSpillIndex(dir)
	if err != nil {
		return zero, "", err
	}
	cleanText, redacted := redactSecrets(text)
	truncated := false
	if len(cleanText) > spillMaxEntryBytes {
		cut := spillMaxEntryBytes
		for cut > 0 && !utf8.RuneStart(cleanText[cut]) {
			cut--
		}
		cleanText = cleanText[:cut] + "\n[... spill entry truncated at 4 MiB ...]\n"
		truncated = true
	}
	// FIFO prune oldest entries to stay within spillMaxScopeBytes.
	total := len(cleanText)
	for _, e := range entries {
		total += e.Bytes
	}
	for total > spillMaxScopeBytes && len(entries) > 0 {
		old := entries[0]
		entries = entries[1:]
		total -= old.Bytes
		_ = os.Remove(filepath.Join(dir, old.File))
	}
	seq := 1
	for _, e := range entries {
		if e.Seq >= seq {
			seq = e.Seq + 1
		}
	}
	fileName := fmt.Sprintf("%06d.log", seq)
	entry := spillEntry{
		ID:              fmt.Sprintf("s%d", seq),
		Seq:             seq,
		SessionID:       sessionID,
		ParentSessionID: parentSession,
		Agent:           agent,
		Tool:            tool,
		Bytes:           len(cleanText),
		Lines:           countLines(cleanText),
		Redacted:        redacted,
		Truncated:       truncated,
		File:            fileName,
	}
	if err := writePrivateFile(filepath.Join(dir, fileName), []byte(cleanText)); err != nil {
		return zero, "", err
	}
	entries = append(entries, entry)
	if err := writeSpillIndex(dir, entries); err != nil {
		_ = os.Remove(filepath.Join(dir, fileName))
		return zero, "", err
	}
	return entry, cleanText, nil
}

func listSpills(base, rootSession, worktree string) ([]spillEntry, error) {
	dir, err := spillDirPath(base, rootSession, worktree, false)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return readSpillIndex(dir)
}

func readSpillLines(base, rootSession, worktree, id string, startLine, endLine int) (string, spillEntry, error) {
	var zero spillEntry
	dir, err := spillDirPath(base, rootSession, worktree, false)
	if err != nil {
		return "", zero, err
	}
	entries, err := readSpillIndex(dir)
	if err != nil {
		return "", zero, err
	}
	var target *spillEntry
	for i := range entries {
		if entries[i].ID == id {
			target = &entries[i]
			break
		}
	}
	if target == nil {
		return "", zero, fmt.Errorf("spill %q not found", id)
	}
	path := filepath.Join(dir, target.File)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > spillMaxEntryBytes+1024 {
		return "", zero, errors.New("invalid spill file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", zero, err
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if startLine <= 0 {
		startLine = 1
	}
	if endLine <= 0 || endLine > len(lines) {
		endLine = min(len(lines), startLine+199)
	}
	if startLine > len(lines) {
		return "", *target, nil
	}
	if endLine < startLine {
		return "", zero, errors.New("end line must be >= start line")
	}
	var b strings.Builder
	for i := startLine; i <= endLine; i++ {
		fmt.Fprintf(&b, "%d: %s\n", i, lines[i-1])
	}
	return b.String(), *target, nil
}

// Tokenize ASCII lowercase words plus CJK character bigrams (with single-char
// fallback for single-hanzi queries) so BM25 works for English and Chinese logs.
func tokenizeBM25(text string) []string {
	var tokens []string
	var ascii strings.Builder
	var cjk []rune
	flushASCII := func() {
		if ascii.Len() > 0 {
			tokens = append(tokens, ascii.String())
			ascii.Reset()
		}
	}
	flushCJK := func() {
		if len(cjk) == 1 {
			tokens = append(tokens, string(cjk[0]))
		} else {
			for i := 0; i < len(cjk)-1; i++ {
				tokens = append(tokens, string(cjk[i:i+2]))
			}
		}
		cjk = cjk[:0]
	}
	for _, r := range text {
		switch {
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'):
			flushCJK()
			ascii.WriteRune(unicode.ToLower(r))
		case unicode.Is(unicode.Han, r):
			flushASCII()
			cjk = append(cjk, r)
		default:
			flushASCII()
			flushCJK()
		}
	}
	flushASCII()
	flushCJK()
	return tokens
}

func searchSpills(base, rootSession, worktree, query string, limit int) ([]spillHit, error) {
	qTokens := tokenizeBM25(query)
	if len(qTokens) == 0 {
		return nil, errors.New("query has no searchable tokens")
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	qSet := map[string]bool{}
	uniqueQ := make([]string, 0, len(qTokens))
	for _, tok := range qTokens {
		if !qSet[tok] {
			qSet[tok] = true
			uniqueQ = append(uniqueQ, tok)
		}
	}
	dir, err := spillDirPath(base, rootSession, worktree, false)
	if os.IsNotExist(err) {
		return []spillHit{}, nil
	}
	if err != nil {
		return nil, err
	}
	entries, err := readSpillIndex(dir)
	if err != nil {
		return nil, err
	}
	type chunk struct {
		entry     spillEntry
		startLine int
		endLine   int
		text      string
		length    int
		tf        map[string]int
	}
	var chunks []chunk
	df := map[string]int{}
	totalLen := 0
	for _, e := range entries {
		path := filepath.Join(dir, e.File)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > spillMaxEntryBytes+1024 {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
		for start := 0; start < len(lines); start += spillChunkLines {
			end := min(len(lines), start+spillChunkLines)
			body := strings.Join(lines[start:end], "\n")
			toks := tokenizeBM25(body)
			if len(toks) == 0 {
				continue
			}
			tf := map[string]int{}
			for _, tok := range toks {
				if qSet[tok] {
					tf[tok]++
				}
			}
			if len(tf) == 0 {
				// Still count toward corpus statistics.
				totalLen += len(toks)
				chunks = append(chunks, chunk{length: len(toks)})
				continue
			}
			for tok := range tf {
				df[tok]++
			}
			totalLen += len(toks)
			chunks = append(chunks, chunk{
				entry:     e,
				startLine: start + 1,
				endLine:   end,
				text:      body,
				length:    len(toks),
				tf:        tf,
			})
		}
	}
	nDocs := float64(len(chunks))
	if nDocs == 0 {
		return []spillHit{}, nil
	}
	avgDL := float64(totalLen) / nDocs
	const k1 = 1.2
	const b = 0.75
	hits := []spillHit{}
	for _, ch := range chunks {
		if len(ch.tf) == 0 {
			continue
		}
		score := 0.0
		for _, term := range uniqueQ {
			freq := float64(ch.tf[term])
			if freq == 0 {
				continue
			}
			docFreq := float64(df[term])
			idf := math.Log((nDocs-docFreq+0.5)/(docFreq+0.5) + 1.0)
			denom := freq + k1*(1.0-b+b*float64(ch.length)/avgDL)
			score += idf * (freq * (k1 + 1.0)) / denom
		}
		if score > 0 {
			snippet := ch.text
			if len(snippet) > 600 {
				cut := 600
				for cut > 0 && !utf8.RuneStart(snippet[cut]) {
					cut--
				}
				snippet = snippet[:cut] + "..."
			}
			hits = append(hits, spillHit{
				ID:        ch.entry.ID,
				Tool:      ch.entry.Tool,
				Agent:     ch.entry.Agent,
				SessionID: ch.entry.SessionID,
				StartLine: ch.startLine,
				EndLine:   ch.endLine,
				Score:     math.Round(score*1000) / 1000,
				Snippet:   snippet,
			})
		}
	}
	slices.SortFunc(hits, func(a, b spillHit) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		case a.ID != b.ID:
			return strings.Compare(b.ID, a.ID)
		default:
			return a.StartLine - b.StartLine
		}
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

func purgeSpills(base, rootSession, worktree string) error {
	dir, err := spillDirPath(base, rootSession, worktree, false)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if path, err := agentMapPath(base, rootSession, worktree, false); err == nil {
		_ = os.Remove(path)
	}
	return nil
}

func spillCommand(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: omv spill list|read|search|purge (--project DIR | --user) --session ID [options]")
	}
	sub := args[0]
	switch sub {
	case "list", "read", "search", "purge":
	default:
		return fmt.Errorf("unknown spill action %q (expected list, read, search or purge)", sub)
	}
	fs := flag.NewFlagSet("spill "+sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	project := fs.String("project", "", "project root")
	user := fs.Bool("user", false, "user installation")
	session := fs.String("session", "", "root session ID")
	worktree := fs.String("worktree", "", "worktree directory")
	id := fs.String("id", "", "spill ID")
	query := fs.String("query", "", "search query")
	start := fs.Int("start", 1, "start line (1-indexed)")
	end := fs.Int("end", 0, "end line (inclusive)")
	limit := fs.Int("limit", 10, "max search hits")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || (*project != "" && *user) || (*project == "" && !*user) || strings.TrimSpace(*session) == "" {
		return errors.New("spill requires (--project DIR | --user) and --session ID")
	}
	dir := filepath.Join(*project, ".vibe")
	if *user {
		dir = vibeHome()
		if dir == "" {
			return errors.New("cannot determine Vibe home")
		}
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	wt := *worktree
	if wt == "" {
		if !*user {
			wt = *project
		} else if cwd, err := os.Getwd(); err == nil {
			wt = cwd
		}
	}
	if abs, err := filepath.Abs(wt); err == nil {
		wt = filepath.Clean(abs)
	}
	switch sub {
	case "list":
		entries, err := listSpills(base, *session, wt)
		if err != nil {
			return err
		}
		if entries == nil {
			entries = []spillEntry{}
		}
		return json.NewEncoder(out).Encode(entries)
	case "read":
		if strings.TrimSpace(*id) == "" {
			return errors.New("spill read requires --id ID")
		}
		text, entry, err := readSpillLines(base, *session, wt, *id, *start, *end)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "# spill %s (%s, agent=%s, lines=%d)\n%s", entry.ID, entry.Tool, entry.Agent, entry.Lines, text)
		return err
	case "search":
		if strings.TrimSpace(*query) == "" {
			return errors.New("spill search requires --query TEXT")
		}
		hits, err := searchSpills(base, *session, wt, *query, *limit)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(hits)
	case "purge":
		if err := purgeSpills(base, *session, wt); err != nil {
			return err
		}
		fmt.Fprintln(out, "Purged scoped spills.")
		return nil
	}
	return nil
}
