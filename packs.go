package main

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

var availablePacks = []string{"matt", "ponytail", "pstack"}

// The CLI accepts a complete selection, never a path. Absence of --with keeps
// the previous selection. "none" explicitly restores the core distribution.
func selection(value string) ([]string, error) {
	switch value {
	case "all":
		return slices.Clone(availablePacks), nil
	case "none":
		return nil, nil
	}
	packs := strings.Split(value, ",")
	for _, pack := range packs {
		if !slices.Contains(availablePacks, pack) {
			return nil, fmt.Errorf("unknown pack %q. Choose pstack,matt,ponytail, all or none", pack)
		}
	}
	slices.Sort(packs)
	return slices.Compact(packs), nil
}

func addPacks(files map[string][]byte, packs []string) error {
	for _, pack := range packs {
		if !slices.Contains(availablePacks, pack) {
			return fmt.Errorf("invalid pack %q in receipt", pack)
		}
		prefix := "extras/" + pack
		err := fs.WalkDir(bundle, prefix, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			name := plugin + "/" + strings.TrimPrefix(path, prefix+"/")
			if _, exists := files[name]; exists {
				return fmt.Errorf("duplicate managed file %s", name)
			}
			files[name], err = bundle.ReadFile(path)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
