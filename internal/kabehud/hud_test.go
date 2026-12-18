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
	p := filepath.Join(root,"resource_packs","KabeJavaUI","manifest.json")
	if err := os.MkdirAll(filepath.Dir(p),0755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(p,[]byte("{\"header\":{\"uuid\":\""+packID+"\"}}"),0644); err != nil { t.Fatal(err) }
	return root
}

func TestParse(t *testing.T) {
	for _, raw := range []string{"null", "{\"show_hotbar_numbers\":null}", "{\"selection_style\":\"bad\"}", "{\"unknown\":true}", "{} {}"} {
		if _, err := Parse([]byte(raw)); !errors.Is(err,ErrInvalid) { t.Errorf("%s: %v",raw,err) }
	}
	s, err := Parse([]byte("{\"show_hotbar_numbers\":false,\"selection_style\":\"vanilla\",\"inventory_layout\":\"bedrock\"}"))
	if err != nil || s.ShowHotbarNumbers || s.SelectionStyle != "vanilla" || s.InventoryLayout != "bedrock" { t.Fatal(s,err) }
}

func TestApplyAndBackup(t *testing.T) {
	root := fixture(t)
	first := Default()
	if err := Apply(root,first); err != nil { t.Fatal(err) }
	hudPath := filepath.Join(root,"resource_packs","KabeJavaUI","ui","hud_screen.json")
	original, err := os.ReadFile(hudPath)
	if err != nil { t.Fatal(err) }
	var patch map[string]any
	if err = json.Unmarshal(original,&patch); err != nil || patch["hotbar_grid_frame"] == nil || patch["hotbar_slot_selected_image"] == nil { t.Fatal(patch,err) }
	got, err := Load(root)
	if err != nil || got != first { t.Fatal(got,err) }
	vanilla := Settings{false,"vanilla","bedrock"}
	if err = Apply(root,vanilla); err != nil { t.Fatal(err) }
	if _, err = os.Stat(hudPath); !errors.Is(err,os.ErrNotExist) { t.Fatal(err) }
	got, err = Load(root)
	if err != nil || got != vanilla { t.Fatal(got,err) }
	backups, err := filepath.Glob(filepath.Join(root,"config","kabe-hud-backups","save-*","resource_packs","KabeJavaUI","ui","hud_screen.json"))
	if err != nil || len(backups) != 1 { t.Fatal(backups,err) }
	b, err := os.ReadFile(backups[0])
	if err != nil || string(b) != string(original) { t.Fatal("backup mismatch",err) }
	if err = Apply(root,first); err != nil { t.Fatal(err) }
}

func TestLegacySettingsAndInvalidPack(t *testing.T) {
	root := fixture(t)
	got, err := Load(root)
	if err != nil || got != (Settings{false,"vanilla","bedrock"}) { t.Fatal(got,err) }
	if err = os.WriteFile(filepath.Join(root,"resource_packs","KabeJavaUI","manifest.json"),[]byte("{\"header\":{\"uuid\":\"other\"}}"),0644); err != nil { t.Fatal(err) }
	if err = Apply(root,Default()); !errors.Is(err,ErrPack) { t.Fatal(err) }
}

func TestRejectSymlink(t *testing.T) {
	root := fixture(t)
	outside := t.TempDir()
	link := filepath.Join(root,"resource_packs","KabeJavaUI","ui")
	if err := os.Symlink(outside,link); err != nil { t.Skip(err) }
	if err := Apply(root,Default()); err == nil { t.Fatal("expected symlink rejection") }
	if files, err := os.ReadDir(outside); err != nil || len(files) != 0 { t.Fatal(files,err) }
}
