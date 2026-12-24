package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// Only retain fields relevant to the budget. Never copy raw configuration,
// provider credentials or parser diagnostics into output or the receipt.
type modelSettings struct {
	name, provider   string
	window           int
	hasThreshold     bool
	compactThreshold int
	maxOutputTokens  int
}

type vibeSettings struct {
	harness                bool
	window                 int
	active                 string
	models                 map[string]modelSettings
	hasThreshold           bool
	compactThreshold       int
	agentMaxOutputTokens   int
	subagentsOff           bool
	maxSubagents           int
	maxConcurrentSubagents int
	projectAliases         map[string]bool
}

func configInt(v any) int {
	var n int64
	switch x := v.(type) {
	case int64:
		n = x
	case json.Number:
		n, _ = x.Int64()
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err == nil {
			n = parsed
		}
	}
	if n > 0 && n <= 100000000 {
		return int(n)
	}
	return 0
}

func (c *vibeSettings) merge(alias string, row map[string]any, project bool) {
	if alias == "" {
		alias, _ = row["alias"].(string)
		if alias == "" {
			alias, _ = row["name"].(string)
		}
	}
	if alias == "" {
		return
	}
	m := c.models[alias]
	if name, ok := row["name"].(string); ok {
		m.name = name
	}
	if provider, ok := row["provider"].(string); ok {
		m.provider = provider
	}
	if c.harness {
		if n := rowWindow(row); n > 0 {
			m.window = n
		}
	} else if n, ok := row["max_context_length"].(int64); ok && n > 0 {
		m.window = int(n)
	} else if m.window == 0 {
		for _, alt := range []string{"context_window", "context_length"} {
			if n, ok := row[alt].(int64); ok && n > 0 {
				m.window = int(n)
				break
			}
		}
	}
	if _, ok := row["auto_compact_threshold"]; ok {
		m.hasThreshold = true
		if n := configInt(row["auto_compact_threshold"]); n > 0 {
			m.compactThreshold = n
		}
	}
	if n := configInt(row["max_output_tokens"]); n > 0 {
		m.maxOutputTokens = n
	}
	c.models[alias] = m
	if project {
		c.projectAliases[alias] = true
	}
}

// Take the narrowest positive window if a fork exports both advertised and
// effective lengths. Never infer a token limit from byte or output limits.
func rowWindow(row map[string]any) int {
	var window int
	for _, key := range []string{"max_context_length", "context_window", "context_length", "context_window_tokens", "contextWindow", "maxContextLength"} {
		var n int64
		switch v := row[key].(type) {
		case int64:
			n = v
		case json.Number:
			n, _ = v.Int64()
		case string:
			n = int64(parseWindow(strings.ToLower(strings.TrimSpace(v))))
		}
		if n > 0 && n <= 100000000 && (window == 0 || n < int64(window)) {
			window = int(n)
		}
	}
	return window
}

func readConfig(path string, target any, harness bool) error {
	st, err := os.Lstat(path)
	if !harness && os.IsNotExist(err) {
		return nil
	}
	const limit = 4 << 20
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return errors.New("cannot read local settings")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit {
		return errors.New("cannot load local settings")
	}
	if harness && (strings.EqualFold(filepath.Ext(path), ".json") || bytes.HasPrefix(bytes.TrimSpace(data), []byte("{"))) {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		if decoder.Decode(target) != nil || decoder.Decode(new(any)) != io.EOF {
			return errors.New("cannot parse harness JSON")
		}
		return nil
	}
	if _, err := toml.Decode(string(data), target); err != nil {
		return errors.New("cannot parse local settings")
	}
	return nil
}

func readLocalTOML(path string, target any) error { return readConfig(path, target, false) }

func (c *vibeSettings) read(path string, project bool) error {
	var cfg map[string]any
	if err := readConfig(path, &cfg, c.harness); err != nil {
		return err
	}
	if v, ok := cfg["active_model"].(string); ok {
		c.active = v
	}
	if c.harness {
		if c.active == "" {
			c.active, _ = cfg["model"].(string)
		}
		c.window = rowWindow(cfg)
	}
	if _, ok := cfg["auto_compact_threshold"]; ok {
		c.hasThreshold = true
		if n := configInt(cfg["auto_compact_threshold"]); n > 0 {
			c.compactThreshold = n
		}
	}
	if n := configInt(cfg["agent_max_output_tokens"]); n > 0 {
		c.agentMaxOutputTokens = n
	}
	if enabled, ok := cfg["enable_subagents"].(bool); ok {
		c.subagentsOff = !enabled
	}
	if n := configInt(cfg["max_subagents"]); n > 0 {
		c.maxSubagents = n
	}
	if n := configInt(cfg["max_concurrent_subagents"]); n > 0 {
		c.maxConcurrentSubagents = n
	}
	switch rows := cfg["models"].(type) {
	case []map[string]any:
		for _, row := range rows {
			c.merge("", row, project)
		}
	case []any:
		for _, value := range rows {
			if row, ok := value.(map[string]any); ok {
				c.merge("", row, project)
			}
		}
	case map[string]any:
		for alias, value := range rows {
			if row, ok := value.(map[string]any); ok {
				c.merge(alias, row, project)
			}
		}
	}
	return nil
}

func vibeHome() string {
	if dir := os.Getenv("VIBE_HOME"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".vibe")
}

func userConfigPaths(home string) ([]string, error) {
	if home == "" {
		return nil, nil
	}
	dir := filepath.Join(home, "config.d")
	list, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		err = nil
	}
	var paths []string
	for _, entry := range list {
		if !entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") && strings.HasSuffix(entry.Name(), ".toml") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return append(paths, filepath.Join(home, "config.toml")), err
}

// A --user install must never use settings from the working project.
func loadSettings(base string, user bool, harness string) (vibeSettings, error) {
	c := vibeSettings{models: map[string]modelSettings{}, projectAliases: map[string]bool{}}
	if harness != "" {
		c.harness = true
		if harness == "manual" {
			return c, nil
		}
		if !filepath.IsAbs(harness) {
			return c, errors.New("invalid harness config path")
		}
		err := c.read(harness, false)
		return c, err
	}
	paths, err := userConfigPaths(vibeHome())
	if err != nil {
		return c, err
	}
	for _, path := range paths {
		if err := c.read(path, false); err != nil {
			return c, err
		}
	}
	if !user {
		if err := c.read(filepath.Join(base, "config.toml"), true); err != nil {
			return c, err
		}
	}
	if active := os.Getenv("VIBE_ACTIVE_MODEL"); active != "" {
		c.active = active
	}
	if raw := os.Getenv("VIBE_AUTO_COMPACT_THRESHOLD"); raw != "" {
		c.hasThreshold = true
		if n := configInt(raw); n > 0 {
			c.compactThreshold = n
		}
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VIBE_ENABLE_SUBAGENTS"))) {
	case "0", "false", "no":
		c.subagentsOff = true
	case "1", "true", "yes":
		c.subagentsOff = false
	}
	if n := configInt(os.Getenv("VIBE_MAX_CONCURRENT_SUBAGENTS")); n > 0 {
		c.maxConcurrentSubagents = n
	}
	return c, nil
}
