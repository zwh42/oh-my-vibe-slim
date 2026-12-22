package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Only retain fields relevant to the budget. Never copy raw configuration,
// provider credentials or parser diagnostics into output or the receipt.
type modelSettings struct {
	name, provider string
	window         int
	hasThreshold   bool
}

type vibeSettings struct {
	active         string
	models         map[string]modelSettings
	hasThreshold   bool
	subagentsOff   bool
	projectAliases map[string]bool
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
	if n, ok := row["max_context_length"].(int64); ok && n > 0 {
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
	}
	c.models[alias] = m
	if project {
		c.projectAliases[alias] = true
	}
}

func (c *vibeSettings) read(path string, project bool) error {
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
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
	var cfg map[string]any
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return err
	}
	if v, ok := cfg["active_model"].(string); ok {
		c.active = v
	}
	if _, ok := cfg["auto_compact_threshold"]; ok {
		c.hasThreshold = true
	}
	if enabled, ok := cfg["enable_subagents"].(bool); ok {
		c.subagentsOff = !enabled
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

// A --user install must never use settings from the working project.
func loadSettings(base string, user bool) (vibeSettings, error) {
	c := vibeSettings{models: map[string]modelSettings{}, projectAliases: map[string]bool{}}
	home := vibeHome()
	if home != "" {
		dir := filepath.Join(home, "config.d")
		list, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			return c, err
		}
		for _, entry := range list {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".toml") {
				if err := c.read(filepath.Join(dir, entry.Name()), false); err != nil {
					return c, err
				}
			}
		}
		if err := c.read(filepath.Join(home, "config.toml"), false); err != nil {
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
	if os.Getenv("VIBE_AUTO_COMPACT_THRESHOLD") != "" {
		c.hasThreshold = true
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("VIBE_ENABLE_SUBAGENTS"))) {
	case "0", "false", "no":
		c.subagentsOff = true
	case "1", "true", "yes":
		c.subagentsOff = false
	}
	return c, nil
}
