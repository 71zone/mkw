// Package scaffold renders and writes a mani-based meta workspace.
package scaffold

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var tmpl = template.Must(template.New("").
	Funcs(template.FuncMap{"join": strings.Join}).
	ParseFS(templateFS, "templates/*.tmpl"))

var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Repo is one child repository.
type Repo struct {
	Name string
	Tags []string
}

// URL is the SSH remote of the repo under org.
func (r Repo) URL(org string) string {
	return "git@github.com:" + org + "/" + r.Name + ".git"
}

// ParseRepo parses "name", "name:tag,tag" or "name tag,tag".
func ParseRepo(s string) (Repo, error) {
	s = strings.TrimSpace(s)
	name, rest := s, ""
	if i := strings.IndexAny(s, " \t:"); i >= 0 {
		name, rest = s[:i], s[i+1:]
	}
	if !nameRe.MatchString(name) {
		return Repo{}, fmt.Errorf("invalid repo name %q", name)
	}
	var tags []string
	for _, t := range strings.Split(rest, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return Repo{Name: name, Tags: tags}, nil
}

// Spec describes the workspace to create.
type Spec struct {
	Name      string
	Org       string
	Purpose   string
	Repos     []Repo
	VaultName string // empty: no Obsidian vault
	VaultPath string
}

// Validate checks the fields that end up in paths and URLs.
func (s Spec) Validate() error {
	if !nameRe.MatchString(s.Name) {
		return fmt.Errorf("invalid workspace name %q (use letters, digits, . _ -)", s.Name)
	}
	if !nameRe.MatchString(s.Org) {
		return fmt.Errorf("invalid org %q", s.Org)
	}
	return nil
}

var outputs = []struct{ path, tmpl string }{
	{"mani.yaml", "mani.yaml.tmpl"},
	{".gitignore", "gitignore.tmpl"},
	{"README.md", "README.md.tmpl"},
	{"AGENTS.md", "AGENTS.md.tmpl"},
	{"docs/index.md", "docs_index.md.tmpl"},
}

// Render returns the workspace files keyed by relative path.
func Render(s Spec) (map[string]string, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	files := make(map[string]string, len(outputs))
	for _, o := range outputs {
		var b strings.Builder
		if err := tmpl.ExecuteTemplate(&b, o.tmpl, s); err != nil {
			return nil, fmt.Errorf("render %s: %w", o.path, err)
		}
		files[o.path] = b.String()
	}
	return files, nil
}

// Create writes the workspace to parent/<name>, creates the vault folder, and
// optionally runs git init with origin set. It refuses to touch an existing path.
func Create(parent string, s Spec, initGit bool) (string, error) {
	files, err := Render(s)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(parent, s.Name)
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("%s already exists", dir)
	}
	for path, content := range files {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	if s.VaultPath != "" {
		if err := os.MkdirAll(filepath.Join(s.VaultPath, s.Name), 0o755); err != nil {
			return "", err
		}
	}
	if initGit {
		remote := "git@github.com:" + s.Org + "/" + s.Name + ".git"
		for _, args := range [][]string{
			{"init", "-q", "-b", "main"},
			{"remote", "add", "origin", remote},
		} {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				return "", fmt.Errorf("git %s: %w: %s", args[0], err, out)
			}
		}
	}
	return dir, nil
}
