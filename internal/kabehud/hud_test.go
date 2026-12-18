package kabehud

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	p := filepath.Join(root, "resource_packs", "KabeJavaUI", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{\"header\":{\"uuid\":\""+packID+"\"}}"), 0644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestParse(t *testing.T) {
	for _, raw := range []string{"null", "{\"show_hotbar_numbers\":null}", "{\"selection_style\":\"bad\"}", "{\"unknown\":true}", "{} {}"} {
		if _, err := Parse([]byte(raw)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", raw, err)
		}
	}
	s, err := Parse([]byte("{\"show_hotbar_numbers\":false,\"selection_style\":\"vanilla\",\"inventory_layout\":\"bedrock\"}"))
	if err != nil || s.ShowHotbarNumbers || s.SelectionStyle != "vanilla" || s.InventoryLayout != "bedrock" {
		t.Fatal(s, err)
	}
}

func TestApplyAndBackup(t *testing.T) {
	root := fixture(t)
	first := Default()
	if err := Apply(root, first); err != nil {
		t.Fatal(err)
	}
	hudPath := filepath.Join(root, "resource_packs", "KabeJavaUI", "ui", "hud_screen.json")
	original, err := os.ReadFile(hudPath)
	if err != nil {
		t.Fatal(err)
	}
	var patch map[string]any
	if err = json.Unmarshal(original, &patch); err != nil || patch["hotbar_grid_frame"] == nil || patch["hotbar_slot_selected_image"] == nil {
		t.Fatal(patch, err)
	}
	got, err := Load(root)
	if err != nil || got != first {
		t.Fatal(got, err)
	}
	vanilla := Settings{false, "vanilla", "bedrock"}
	if err = Apply(root, vanilla); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(hudPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	got, err = Load(root)
	if err != nil || got != vanilla {
		t.Fatal(got, err)
	}
	backups, err := filepath.Glob(filepath.Join(root, "config", "kabe-hud-backups", "save-*", "resource_packs", "KabeJavaUI", "ui", "hud_screen.json"))
	if err != nil || len(backups) != 1 {
		t.Fatal(backups, err)
	}
	b, err := os.ReadFile(backups[0])
	if err != nil || string(b) != string(original) {
		t.Fatal("backup mismatch", err)
	}
	if err = Apply(root, first); err != nil {
		t.Fatal(err)
	}
}

func TestLegacySettingsAndInvalidPack(t *testing.T) {
	root := fixture(t)
	got, err := Load(root)
	if err != nil || got != (Settings{false, "vanilla", "bedrock"}) {
		t.Fatal(got, err)
	}
	if err = os.WriteFile(filepath.Join(root, "resource_packs", "KabeJavaUI", "manifest.json"), []byte("{\"header\":{\"uuid\":\"other\"}}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = Apply(root, Default()); !errors.Is(err, ErrPack) {
		t.Fatal(err)
	}
}

func TestRejectSymlink(t *testing.T) {
	root := fixture(t)
	outside := t.TempDir()
	link := filepath.Join(root, "resource_packs", "KabeJavaUI", "ui")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip(err)
	}
	if err := Apply(root, Default()); err == nil {
		t.Fatal("expected symlink rejection")
	}
	if files, err := os.ReadDir(outside); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
}

func TestSupports(t *testing.T) {
	for _, tc := range []struct {
		game, packageType string
		want              bool
	}{
		{"1.26.60.5", "gdk", true},
		{"1.26.60.5", "uwp", false},
		{"1.26.60.30", "gdk", false},
		{"1.26.70.3", "gdk", false},
		{"", "gdk", false},
	} {
		if got := Supports(tc.game, tc.packageType); got != tc.want {
			t.Errorf("Supports(%q, %q) = %t", tc.game, tc.packageType, got)
		}
	}
}

func TestPrepareUpdatePreservesSettingsAndBackups(t *testing.T) {
	installed := fixture(t)
	staged := fixture(t)
	want := Settings{false, "vanilla", "bedrock"}
	if err := Apply(installed, Default()); err != nil {
		t.Fatal(err)
	}
	if err := Apply(installed, want); err != nil {
		t.Fatal(err)
	}
	if err := PrepareUpdate(installed, staged); err != nil {
		t.Fatal(err)
	}
	got, err := Load(staged)
	if err != nil || got != want {
		t.Fatalf("updated settings = %+v, %v", got, err)
	}
	pattern := filepath.Join(staged, "config", "kabe-hud-backups", "save-*", "resource_packs", "KabeJavaUI", "ui", "hud_screen.json")
	if matches, err := filepath.Glob(pattern); err != nil || len(matches) == 0 {
		t.Fatalf("backups = %v, %v", matches, err)
	}
	if _, err := os.Stat(filepath.Join(staged, "resource_packs", "KabeJavaUI", "ui", "hud_screen.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("disabled HUD patch still present: %v", err)
	}
}
