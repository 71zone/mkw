package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseRepo(t *testing.T) {
	cases := []struct {
		in      string
		want    Repo
		wantErr bool
	}{
		{"api", Repo{Name: "api"}, false},
		{"api:backend,go", Repo{Name: "api", Tags: []string{"backend", "go"}}, false},
		{"api backend, go ", Repo{Name: "api", Tags: []string{"backend", "go"}}, false},
		{"bad/name", Repo{}, true},
		{"", Repo{}, true},
	}
	for _, c := range cases {
		got, err := ParseRepo(c.in)
		if (err != nil) != c.wantErr || !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseRepo(%q) = %+v, %v", c.in, got, err)
		}
	}
}

func TestRenderEmptyWorkspace(t *testing.T) {
	files, err := Render(Spec{Name: "w", Org: "o", Purpose: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files["mani.yaml"], "projects:\n  {}\n") {
		t.Errorf("empty projects block missing:\n%s", files["mani.yaml"])
	}
	if !strings.Contains(files["AGENTS.md"], "_No child repositories yet._") ||
		!strings.Contains(files["AGENTS.md"], "_None configured._") {
		t.Error("AGENTS.md lacks empty-state text")
	}
}

func TestRenderWithReposAndVault(t *testing.T) {
	files, err := Render(Spec{
		Name: "w", Org: "o", Purpose: "p",
		Repos:     []Repo{{Name: "api", Tags: []string{"go", "core"}}, {Name: "web"}},
		VaultName: "NoteBook", VaultPath: "/v/NoteBook",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"  api:\n    path: api\n    url: git@github.com:o/api.git\n    tags: [go, core]\n",
		"  web:\n    path: web\n    url: git@github.com:o/web.git\n",
	} {
		if !strings.Contains(files["mani.yaml"], want) {
			t.Errorf("mani.yaml missing %q:\n%s", want, files["mani.yaml"])
		}
	}
	if strings.Contains(files["mani.yaml"], "web:\n    path: web\n    url: git@github.com:o/web.git\n    tags") {
		t.Error("tagless repo got a tags line")
	}
	if !strings.Contains(files["AGENTS.md"], "`NoteBook` vault, folder `w/` (`/v/NoteBook/w/`)") {
		t.Error("vault location missing from AGENTS.md")
	}
	if !strings.Contains(files[".gitignore"], "/api/\n/web/\n") {
		t.Errorf(".gitignore:\n%s", files[".gitignore"])
	}
}

func TestCreate(t *testing.T) {
	parent, vaultDir := t.TempDir(), t.TempDir()
	s := Spec{Name: "w", Org: "o", Purpose: "p", VaultName: "V", VaultPath: vaultDir}
	dir, err := Create(parent, s, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"mani.yaml", ".gitignore", "README.md", "AGENTS.md", "docs/index.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if fi, err := os.Stat(filepath.Join(vaultDir, "w")); err != nil || !fi.IsDir() {
		t.Error("vault folder not created")
	}
	if _, err := Create(parent, s, false); err == nil {
		t.Error("second Create over existing dir should fail")
	}
}

func TestValidateRejectsPathTraversal(t *testing.T) {
	if _, err := Create(t.TempDir(), Spec{Name: "../x", Org: "o"}, false); err == nil {
		t.Error("expected error for ../x")
	}
}
