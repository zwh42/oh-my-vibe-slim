//go:build !packs

package main

import "errors"

const edition = "core"
const packHelp = "Use none to remove previously installed optional packs."

var errPacks = errors.New("this is the standalone core. Use the with-packs installer to keep or add optional packs, or install --with none to keep only core skills")

func selection(value string) ([]string, error) {
	if value != "none" {
		return nil, errPacks
	}
	return nil, nil
}

// Protect a previous installation from losing its optional packs on upgrade.
func addPacks(_ map[string][]byte, packs []string) error {
	if len(packs) > 0 {
		return errPacks
	}
	return nil
}
