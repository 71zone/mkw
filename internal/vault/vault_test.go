package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestScan(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "Zeta"), filepath.Join(root, "Alpha")
	os.Mkdir(a, 0o755)
	os.Mkdir(b, 0o755)
	cfg := filepath.Join(root, "obsidian.json")
	json := fmt.Sprintf(`{"vaults":{"1":{"path":%q},"2":{"path":%q,"open":true},"3":{"path":%q}}}`,
		a, b, filepath.Join(root, "gone"))
	os.WriteFile(cfg, []byte(json), 0o644)

	got, err := Scan(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "Alpha" || !got[0].Open || got[1].Name != "Zeta" {
		t.Errorf("got %+v", got)
	}
	if v, ok := Find(got, "Zeta"); !ok || v.Path != a {
		t.Error("Find by name failed")
	}
}

func TestScanMissingConfig(t *testing.T) {
	got, err := Scan(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || got != nil {
		t.Errorf("got %v, %v", got, err)
	}
}
