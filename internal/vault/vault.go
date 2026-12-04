// Package vault discovers Obsidian vaults registered on this machine.
package vault

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// Vault is a registered Obsidian vault.
type Vault struct {
	Name string
	Path string
	Open bool
}

// ConfigPath is the platform location of obsidian.json.
func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "obsidian", "obsidian.json"), nil
}

// Scan lists vaults from the obsidian.json at cfg whose directory exists,
// sorted by name. A missing config yields no vaults and no error.
func Scan(cfg string) ([]Vault, error) {
	data, err := os.ReadFile(cfg)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var raw struct {
		Vaults map[string]struct {
			Path string `json:"path"`
			Open bool   `json:"open"`
		} `json:"vaults"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var out []Vault
	for _, v := range raw.Vaults {
		if fi, err := os.Stat(v.Path); err != nil || !fi.IsDir() {
			continue
		}
		out = append(out, Vault{Name: filepath.Base(v.Path), Path: v.Path, Open: v.Open})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Find resolves a vault by name or path.
func Find(vaults []Vault, key string) (Vault, bool) {
	for _, v := range vaults {
		if v.Name == key || v.Path == key {
			return v, true
		}
	}
	return Vault{}, false
}
