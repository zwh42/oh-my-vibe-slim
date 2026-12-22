package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// The caller selects the relevant inputs (including tests and config). Bind the
// fingerprint to the worktree and file names as well as their current contents.
func stamp(names []string, out io.Writer) error {
	if len(names) == 0 {
		return errors.New("usage: omv stamp FILE [FILE ...]")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", cwd)
	paths := make([]string, len(names))
	for i, name := range names {
		if !filepath.IsLocal(name) {
			return errors.New("stamp expects project-relative file names")
		}
		paths[i] = filepath.Clean(name)
	}
	slices.Sort(paths)
	for _, name := range slices.Compact(paths) {
		info, err := os.Lstat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected a regular file: %s", name)
		}
		f, err := os.OpenInRoot(".", name)
		if err != nil {
			return err
		}
		content := sha256.New()
		_, err = io.Copy(content, f)
		f.Close()
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%x\x00", name, content.Sum(nil))
	}
	_, err = fmt.Fprintf(out, "%x\n", h.Sum(nil))
	return err
}

// Evidence is supplied explicitly by a caller or test runner. Never execute
// fields from the record, access its paths, or retain input and tool output.
type diagnostic struct {
	Path  string `json:"path"`
	Rule  string `json:"rule"`
	Cause string `json:"cause"`
	Line  int    `json:"line,omitempty"`
}
type observation struct {
	Check       string       `json:"check"`
	Stamp       string       `json:"stamp"`
	Status      string       `json:"status"`
	Exit        *int         `json:"exit,omitempty"`
	Cases       int          `json:"cases,omitempty"`
	Match       *bool        `json:"match,omitempty"`
	Truncated   bool         `json:"truncated,omitempty"`
	Cause       string       `json:"cause,omitempty"`
	Diagnostics []diagnostic `json:"diagnostics,omitempty"`
}
type requirement struct {
	ID      string        `json:"id"`
	Current string        `json:"current"`
	Pending bool          `json:"pending,omitempty"`
	Runs    []observation `json:"runs"`
}
type delta struct {
	Added    []diagnostic `json:"added,omitempty"`
	Existing []diagnostic `json:"existing,omitempty"`
	Resolved []diagnostic `json:"resolved,omitempty"`
}
type assessment struct {
	ID      string `json:"id"`
	Check   string `json:"check,omitempty"`
	Status  string `json:"status"`
	Verdict string `json:"verdict"`
	Next    string `json:"next"`
	Delta   *delta `json:"delta,omitempty"`
}

func (o observation) complete() bool {
	return o.Status == "completed" && o.Exit != nil && !o.Truncated
}

func (o observation) verdict() string {
	if o.Status == "inspected" {
		return "inspected"
	}
	if o.Status != "completed" || o.Exit == nil {
		return "unverified"
	}
	if *o.Exit != 0 || (o.Match != nil && !*o.Match) {
		return "failed"
	}
	if o.Truncated || o.Cases == 0 || o.Match == nil {
		return "unverified"
	}
	return "verified"
}

// Preserve repeated diagnostics, ignoring moved line numbers only.
func compareDiagnostics(before, after []diagnostic) *delta {
	d := &delta{}
	remaining := map[diagnostic]int{}
	key := func(diag diagnostic) diagnostic { diag.Line = 0; return diag }
	for _, diag := range before {
		remaining[key(diag)]++
	}
	for _, diag := range after {
		k := key(diag)
		if remaining[k] > 0 {
			remaining[k]--
			d.Existing = append(d.Existing, diag)
		} else {
			d.Added = append(d.Added, diag)
		}
	}
	for _, diag := range before {
		k := key(diag)
		if remaining[k] > 0 {
			remaining[k]--
			d.Resolved = append(d.Resolved, diag)
		}
	}
	return d
}

func assess(item requirement) assessment {
	result := assessment{ID: item.ID, Status: "not_run", Verdict: "unverified", Next: "check"}
	if item.Pending {
		result.Next = "confirm_status"
	}
	if len(item.Runs) == 0 {
		return result
	}
	first, last := item.Runs[0], item.Runs[len(item.Runs)-1]
	result.Check, result.Status = last.Check, last.Status
	// An input change never authorizes a retry of an uncertain effect.
	if item.Pending {
		return result
	}
	switch last.Status {
	case "running", "unknown", "timeout", "interrupted":
		result.Next = "confirm_status"
		return result
	case "denied", "quota":
		result.Next = "pause"
		return result
	case "limited":
		result.Next = "reduce_concurrency"
		return result
	}
	if item.Current == "" || last.Stamp == "" {
		result.Next = "identify_inputs"
		return result
	}
	if last.Stamp != item.Current {
		result.Verdict = "stale"
		result.Next = "recheck"
		return result
	}
	if len(item.Runs) > 1 && first.Check == last.Check && first.Stamp != "" && first.complete() && last.complete() && first.Diagnostics != nil && last.Diagnostics != nil {
		result.Delta = compareDiagnostics(first.Diagnostics, last.Diagnostics)
	}
	result.Verdict = last.verdict()
	switch {
	case result.Verdict == "verified":
		result.Next = "retain"
	case result.Verdict == "failed" || result.Verdict == "unverified":
		result.Next = "investigate"
		if strings.TrimSpace(last.Cause) != "" {
			for i := len(item.Runs) - 2; i >= 0; i-- {
				prev := item.Runs[i]
				if prev.Stamp != last.Stamp || prev.verdict() == "verified" || prev.Status != "completed" {
					break
				}
				if prev.Cause == last.Cause && prev.verdict() == result.Verdict {
					result.Next = "stop_approach"
					break
				}
			}
		}
	}
	return result
}

// encoding/json accepts duplicate keys and maps case variants to the same
// field. Refuse ambiguous observations before decoding into the typed schema.
func uniqueFields(dec *json.Decoder, depth int) bool {
	if depth > 8 {
		return false
	}
	token, err := dec.Token()
	if err != nil {
		return false
	}
	switch token {
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			key, err := dec.Token()
			name, ok := key.(string)
			if err != nil || !ok || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz_") != "" || seen[name] {
				return false
			}
			seen[name] = true
			if !uniqueFields(dec, depth+1) {
				return false
			}
		}
	case json.Delim('['):
		for dec.More() {
			if !uniqueFields(dec, depth+1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = dec.Token()
	return err == nil
}

func evidence(in io.Reader, out io.Writer) error {
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("evidence exceeds 1 MiB")
	}
	var items []requirement
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if !utf8.Valid(data) || !json.Valid(data) || !uniqueFields(json.NewDecoder(bytes.NewReader(data)), 0) || dec.Decode(&items) != nil || len(items) == 0 {
		return errors.New("expected a nonempty JSON array of evidence items")
	}
	seen := map[string]bool{}
	results := make([]assessment, 0, len(items))
	for _, item := range items {
		if item.ID == "" || strings.TrimSpace(item.ID) != item.ID || seen[item.ID] {
			return errors.New("each ID must be nonempty and unique")
		}
		seen[item.ID] = true
		if item.Current != strings.TrimSpace(item.Current) {
			return errors.New("invalid current stamp")
		}
		for _, run := range item.Runs {
			switch run.Status {
			case "completed", "inspected", "running", "unknown", "interrupted", "timeout", "denied", "quota", "limited":
			default:
				return errors.New("unknown execution status")
			}
			if run.Stamp != strings.TrimSpace(run.Stamp) || strings.TrimSpace(run.Check) == "" || run.Cases < 0 || run.Exit != nil && (*run.Exit < 0 || run.Status != "completed") {
				return errors.New("invalid check, case count or exit status")
			}
			for _, d := range run.Diagnostics {
				if d.Path == "" || d.Rule == "" || d.Cause == "" || d.Line < 0 {
					return errors.New("each diagnostic requires path, rule and cause")
				}
			}
		}
		results = append(results, assess(item))
	}
	return json.NewEncoder(out).Encode(results)
}
