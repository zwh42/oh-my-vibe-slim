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

type installation struct {
	Mode       string            `json:"mode,omitempty"`
	Contexts   windows           `json:"contexts,omitempty"`
	Packs      []string          `json:"packs,omitempty"`
	Format     int               `json:"format"`
	Version    string            `json:"version"`
	PluginOnly bool              `json:"plugin_only"`
	Models     aliases           `json:"models"`
	Files      map[string]string `json:"files"`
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
func roots(only bool) []string {
	names := []string{plugin}
	if !only {
		names = append(names, primary)
	}
	return append(names, receipt)
}

func checkVacant(base string, only bool) error {
	for _, name := range roots(only) {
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
	if json.Unmarshal(data, &prev) != nil || prev.Format != 1 || (prev.Mode != "" && prev.Mode != "auto" && prev.Mode != "static") || prev.Version == "" ||
		prev.Files[plugin+"/plugin.json"] == "" || (prev.Files[primary] != "") == prev.PluginOnly {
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
	for _, root := range roots(prev.PluginOnly) {
		if root == receipt {
			continue
		}
		err = filepath.WalkDir(filepath.Join(base, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(rel)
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

type renameFunc func(string, string) error

// Stage and back up on the same filesystem. Reverse completed moves on error.
// Keep the staging directory for manual recovery if rollback itself fails.
func replace(base string, only bool, files map[string][]byte, rename renameFunc) (result error) {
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
	for _, name := range roots(only) {
		dest := filepath.Join(base, name)
		if _, err := os.Lstat(dest); err == nil {
			if err := transfer(dest, filepath.Join(stage, "old", name)); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		if files != nil {
			if err := transfer(filepath.Join(incoming, name), dest); err != nil {
				return err
			}
		}
	}
	return nil
}
