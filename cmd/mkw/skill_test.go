package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillInstallToDirIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	for range 2 {
		if err := run([]string{"skill", "install", "--to", dir}, strings.NewReader(""), &out); err != nil {
			t.Fatal(err)
		}
	}
	p := filepath.Join(dir, "mkw", "SKILL.md")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "---\nname: mkw\ndescription: ") {
		t.Errorf("frontmatter: %.80q", b)
	}
	if !strings.Contains(out.String(), "installed "+p) {
		t.Errorf("output %q", out.String())
	}
	// A stale copy is overwritten.
	os.WriteFile(p, []byte("old"), 0o644)
	if err := run([]string{"skill", "install", "--to", dir}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if b2, _ := os.ReadFile(p); string(b2) != string(b) {
		t.Error("install did not refresh SKILL.md")
	}
}

func TestSkillInstallShortcutsUseHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for to, rel := range map[string]string{"omp": ".omp/agent/skills", "claude": ".claude/skills"} {
		if err := run([]string{"skill", "install", "--to", to}, strings.NewReader(""), &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(home, rel, "mkw", "SKILL.md")); err != nil {
			t.Errorf("--to %s: %v", to, err)
		}
	}
}

func TestSkillPrintAndUsage(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"skill", "print"}, strings.NewReader(""), &out); err != nil || !strings.Contains(out.String(), "name: mkw") {
		t.Fatalf("print: %v %.60q", err, out.String())
	}
	for _, args := range [][]string{{"skill"}, {"skill", "bogus"}, {"skill", "install", "extra"}} {
		if err := run(args, strings.NewReader(""), &bytes.Buffer{}); err == nil {
			t.Errorf("%v should fail", args)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, strings.NewReader(""), &out); err != nil || strings.TrimSpace(out.String()) != "mkw "+version {
		t.Fatalf("%v %q", err, out.String())
	}
}
