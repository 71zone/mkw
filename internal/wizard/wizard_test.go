package wizard

import (
	"io"
	"strings"
	"testing"

	"github.com/71zone/mkw/internal/scaffold"
	"github.com/71zone/mkw/internal/vault"
)

func TestFill(t *testing.T) {
	vaults := []vault.Vault{{Name: "A", Path: "/a"}, {Name: "B", Path: "/b", Open: true}}
	in := "acme\n\nmy purpose\napi backend,go\nbad/name\nweb\n\n1\n"
	s := scaffold.Spec{Org: "71zone"}
	if err := New(strings.NewReader(in), io.Discard).Fill(&s, Provided{}, vaults); err != nil {
		t.Fatal(err)
	}
	if s.Name != "acme" || s.Org != "71zone" || s.Purpose != "my purpose" {
		t.Errorf("basic fields: %+v", s)
	}
	if len(s.Repos) != 2 || s.Repos[0].Name != "api" || s.Repos[0].Tags[1] != "go" || s.Repos[1].Name != "web" {
		t.Errorf("repos: %+v", s.Repos)
	}
	if s.VaultName != "A" || s.VaultPath != "/a" {
		t.Errorf("vault: %+v", s)
	}
}

func TestFillDefaultsToOpenVaultAndSkipsProvided(t *testing.T) {
	vaults := []vault.Vault{{Name: "A", Path: "/a"}, {Name: "B", Path: "/b", Open: true}}
	s := scaffold.Spec{Name: "w", Org: "o", Purpose: "p"}
	p := Provided{Name: true, Org: true, Purpose: true, Repos: true}
	if err := New(strings.NewReader("\n"), io.Discard).Fill(&s, p, vaults); err != nil {
		t.Fatal(err)
	}
	if s.VaultName != "B" {
		t.Errorf("want open vault B, got %+v", s)
	}
}

func TestFillVaultNone(t *testing.T) {
	s := scaffold.Spec{}
	p := Provided{Name: true, Org: true, Purpose: true, Repos: true}
	New(strings.NewReader("0\n"), io.Discard).Fill(&s, p, []vault.Vault{{Name: "A", Path: "/a"}})
	if s.VaultPath != "" {
		t.Errorf("0 should select none: %+v", s)
	}
}
