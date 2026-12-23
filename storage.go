package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

// Only clean up empty directories we created. Old receipts default to none.
type createdDirs struct {
	Base    bool `json:"base,omitempty"`
	Plugins bool `json:"plugins,omitempty"`
	Agents  bool `json:"agents,omitempty"`
	Skills  bool `json:"skills,omitempty"`
}

type installation struct {
	Delivery      string            `json:"delivery,omitempty"`
	HarnessConfig string            `json:"harness_config,omitempty"`
	TextBytes     int               `json:"context_bytes,omitempty"`
	Created       createdDirs       `json:"created_dirs"`
	Disabled      bool              `json:"disabled,omitempty"`
	Mode          string            `json:"mode,omitempty"`
	Contexts      windows           `json:"contexts,omitempty"`
	Packs         []string          `json:"packs,omitempty"`
	Format        int               `json:"format"`
	Version       string            `json:"version"`
	PluginOnly    bool              `json:"plugin_only"`
	Models        aliases           `json:"models"`
	Files         map[string]string `json:"files"`
}

func record(files map[string][]byte, only bool, models aliases) *installation {
	sums := map[string]string{}
	for name, b := range files {
		sums[name] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	return &installation{Format: 1, Version: version(), PluginOnly: only, Models: models, Files: sums}
}

func checkDirs(base string) error {
	for _, name := range []string{"", "plugins", "agents"} {
		p := filepath.Join(base, name)
		st, err := os.Lstat(p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("expected a real directory, refusing %s", p)
		}
	}
	return nil
}

// Only these fixed paths are moved. A receipt never supplies a destination.
func (i *installation) roots() []string {
	if i.Delivery == skillOnly {
		return []string{shortcut, receipt}
	}
	names := []string{plugin}
	if !i.PluginOnly {
		names = append(names, primary)
		// Pre-1.8 installations do not own the inspector.
		if i.Files[inspector] != "" {
			names = append(names, inspector)
		}
	}
	if i.Files[shortcutFile] != "" {
		names = append(names, shortcut)
	}
	return append(names, receipt)
}

func location(name string, disabled bool) string {
	if disabled {
		switch name {
		case plugin:
			return ".omv-slim-plugin"
		case shortcut:
			return ".omv-slim-shortcut"
		case primary:
			return ".omv-slim-agent"
		case inspector:
			return ".omv-slim-inspect"
		}
	}
	return name
}

func checkVacant(base string, names []string, disabled bool) error {
	for _, root := range names {
		if root == receipt {
			continue
		}
		if root == shortcut && !disabled {
			if err := checkSkillsDir(base); err != nil {
				return err
			}
		}
		name := location(root, disabled)
		path := filepath.Join(base, name)
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("unmanaged path already exists: %s", path)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Refuse to replace a modified installation, even when removing it.
func inspect(base string) (*installation, error) {
	path := filepath.Join(base, receipt)
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 1024*1024 {
		return nil, fmt.Errorf("invalid receipt: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var prev installation
	if json.Unmarshal(data, &prev) != nil || (prev.Format != 1 && prev.Format != 2) || (prev.Format == 2) != prev.Disabled || (prev.Mode != "" && prev.Mode != "auto" && prev.Mode != "static") || prev.Version == "" || prev.TextBytes < 0 || prev.TextBytes > maxTextBytes ||
		!prev.validLayout() {
		return nil, fmt.Errorf("invalid receipt: %s", path)
	}
	for role, n := range prev.Contexts {
		if roleFiles[role] == "" || n < 16000 || n > 100000000 {
			return nil, errors.New("invalid receipt context")
		}
	}
	for role, value := range prev.Models {
		if (role == "omv" && prev.PluginOnly) || value == "" || (aliases{}).Set(role+"="+value) != nil {
			return nil, errors.New("invalid receipt model")
		}
	}
	seen := map[string]string{}
	for _, root := range prev.roots() {
		if root == receipt {
			continue
		}
		if root == shortcut && !prev.Disabled {
			if err := checkSkillsDir(base); err != nil {
				return nil, err
			}
		}
		start := filepath.Join(base, location(root, prev.Disabled))
		err = filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(start, p)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(filepath.Join(root, rel))
			if d.IsDir() {
				for f := range prev.Files {
					if strings.HasPrefix(f, name+"/") {
						return nil
					}
				}
				return fmt.Errorf("unexpected directory: %s", p)
			}
			if !d.Type().IsRegular() || prev.Files[name] == "" {
				return fmt.Errorf("unmanaged file or link: %s", p)
			}
			sum, err := hashFile(p)
			if err != nil {
				return err
			}
			if sum != prev.Files[name] {
				return fmt.Errorf("local change in %s. Save your edits elsewhere and restore the installed file before retrying", p)
			}
			seen[name] = sum
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if !maps.Equal(seen, prev.Files) {
		return nil, errors.New("missing managed files. Restore them before retrying")
	}
	return &prev, nil
}

func (i *installation) validLayout() bool {
	if i.Delivery == "" {
		i.Delivery = pluginDelivery
	}
	switch i.Delivery {
	case skillOnly:
		return i.Files[shortcutFile] != "" && i.Files[plugin+"/plugin.json"] == "" && i.Files[primary] == ""
	case pluginDelivery:
		return i.Files[plugin+"/plugin.json"] != "" && (i.Files[primary] != "") != i.PluginOnly
	}
	return false
}

type renameFunc func(string, string) error

// Stage and back up on the same filesystem. Reverse completed moves on error.
// Keep the staging directory for manual recovery if rollback itself fails.
func transaction(base string, apply func(string, renameFunc) error, rename renameFunc) (result error) {
	stage, err := os.MkdirTemp(base, ".omv-stage-")
	if err != nil {
		return err
	}
	type move struct{ from, to string }
	var done []move
	defer func() {
		if result != nil {
			var rollback error
			for i := len(done) - 1; i >= 0; i-- {
				m := done[i]
				if err := os.Rename(m.to, m.from); err != nil {
					rollback = err
					break
				}
			}
			if rollback != nil {
				result = fmt.Errorf("%w. Recovery needed at %s: %v", result, stage, rollback)
				return
			}
		}
		if err := os.RemoveAll(stage); err != nil {
			result = errors.Join(result, fmt.Errorf("cleanup %s: %w", stage, err))
		}
	}()
	transfer := func(from, to string) error {
		if err := os.MkdirAll(filepath.Dir(to), 0700); err != nil {
			return err
		}
		if err := rename(from, to); err != nil {
			return err
		}
		done = append(done, move{from, to})
		return nil
	}
	return apply(stage, transfer)
}

func replace(base string, layout *installation, files map[string][]byte, rename renameFunc) error {
	return replaceLayout(base, layout, layout, files, rename)
}

// Back up only verified roots, retiring obsolete ones in the same transaction.
func replaceLayout(base string, old, layout *installation, files map[string][]byte, rename renameFunc) error {
	return transaction(base, func(stage string, transfer renameFunc) error {
		incoming := filepath.Join(stage, "new")
		for name, data := range files {
			path := filepath.Join(incoming, name)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return err
			}
			mode := os.FileMode(0600)
			if name == runtimePath() {
				mode = 0700
			}
			if err := os.WriteFile(path, data, mode); err != nil {
				return err
			}
			if name == runtimePath() {
				if err := checkExecutable(path); err != nil {
					return err
				}
			}
		}
		if old != nil {
			for _, name := range old.roots() {
				dest := filepath.Join(base, location(name, old.Disabled))
				if err := transfer(dest, filepath.Join(stage, "old", name)); err != nil {
					return err
				}
			}
		}
		if files != nil {
			for _, name := range layout.roots() {
				dest := filepath.Join(base, name)
				if _, err := os.Lstat(dest); !os.IsNotExist(err) {
					return fmt.Errorf("destination no longer vacant: %s", dest)
				}
				if err := transfer(filepath.Join(incoming, name), dest); err != nil {
					return err
				}
			}
		}
		return nil
	}, rename)
}

// Move the verified roots out of Vibe's search paths. Keep the bytes intact,
// including the original runtime, even when toggled by another edition.
func toggle(base string, prev *installation, rename renameFunc) error {
	next := *prev
	next.Disabled = !prev.Disabled
	// Older installers must not treat the empty active paths as managed.
	next.Format = 1
	if next.Disabled {
		next.Format = 2
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	return transaction(base, func(stage string, transfer renameFunc) error {
		incoming := filepath.Join(stage, "new")
		if err := os.WriteFile(incoming, append(data, '\n'), 0600); err != nil {
			return err
		}
		for _, name := range prev.roots() {
			if name == receipt {
				continue
			}
			from := filepath.Join(base, location(name, prev.Disabled))
			to := filepath.Join(base, location(name, next.Disabled))
			if err := transfer(from, to); err != nil {
				return err
			}
		}
		path := filepath.Join(base, receipt)
		if err := transfer(path, filepath.Join(stage, "old")); err != nil {
			return err
		}
		return transfer(incoming, path)
	}, rename)
}

// Never follow links, recursively delete, or remove populated user directories.
func (c createdDirs) cleanup(base string) error {
	var result error
	for _, item := range []struct {
		name  string
		owned bool
	}{
		{"plugins", c.Plugins}, {"agents", c.Agents}, {"skills", c.Skills}, {"", c.Base},
	} {
		if !item.owned {
			continue
		}
		path := filepath.Join(base, item.name)
		st, err := os.Lstat(path)
		if os.IsNotExist(err) || (err == nil && !st.IsDir()) {
			continue
		}
		if err != nil {
			result = errors.Join(result, err)
			continue
		}
		entries, err := os.ReadDir(path)
		if err == nil && len(entries) == 0 {
			err = os.Remove(path)
		}
		result = errors.Join(result, err)
	}
	return result
}

func ensureDir(path string, owned *bool) error {
	if err := os.Mkdir(path, 0700); err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	*owned = true
	return nil
}
