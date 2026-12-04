package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNonInteractive(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out bytes.Buffer
	err := run([]string{"--yes", "--no-git", "--vault", "none", "--repo", "api:go", "--org", "acme", "ws"}, strings.NewReader(""), &out)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "ws", "mani.yaml"))
	if err != nil || !strings.Contains(string(b), "git@github.com:acme/api.git") {
		t.Errorf("mani.yaml: %v\n%s", err, b)
	}
	if err := run([]string{"--yes", "--no-git", "--vault", "none", "ws"}, strings.NewReader(""), &out); err == nil {
		t.Error("existing workspace should be refused")
	}
	if err := run([]string{"--yes"}, strings.NewReader(""), &out); err == nil {
		t.Error("--yes without name should fail")
	}
}

func TestRunUnknownVault(t *testing.T) {
	t.Chdir(t.TempDir())
	err := run([]string{"--yes", "--no-git", "--vault", "does-not-exist-xyz", "ws"}, strings.NewReader(""), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("got %v", err)
	}
}
