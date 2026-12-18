// Package kabehud manages the UI files owned by the KabeJavaUI client mod.
package kabehud

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const packID = "72bc0bdf-8514-4d02-9c37-37d4eb617d91"

var (
	ErrInvalid = errors.New("invalid HUD settings")
	ErrPack = errors.New("KabeJavaUI resource pack missing or invalid")
	mu sync.Mutex
)

type Settings struct {
	ShowHotbarNumbers bool   `json:"show_hotbar_numbers"`
	SelectionStyle    string `json:"selection_style"`
	InventoryLayout   string `json:"inventory_layout"`
}

func Default() Settings { return Settings{true, "classic", "java"} }

func Parse(data []byte) (Settings, error) {
	s := Default()
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || fields == nil { return s, ErrInvalid }
	for key, value := range fields {
		if key != "show_hotbar_numbers" && key != "selection_style" && key != "inventory_layout" { return s, ErrInvalid }
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) { return s, ErrInvalid }
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if len(bytes.TrimSpace(data)) == 0 || bytes.TrimSpace(data)[0] != '{' {
		return s, ErrInvalid
	}
	if err := d.Decode(&s); err != nil { return s, ErrInvalid }
	if err := d.Decode(new(any)); err != io.EOF { return s, ErrInvalid }
	if (s.SelectionStyle != "classic" && s.SelectionStyle != "vanilla") ||
		(s.InventoryLayout != "java" && s.InventoryLayout != "bedrock") {
		return s, ErrInvalid
	}
	return s, nil
}

// safePath rejects symlinks in every existing component beneath the mod root.
func safePath(root, rel string) (string, error) {
	p := root
	for _, part := range splitPath(rel) {
		p = filepath.Join(p, part)
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) { continue }
		if err != nil { return "", err }
		if info.Mode()&os.ModeSymlink != 0 { return "", fmt.Errorf("symlink: %s", p) }
	}
	return p, nil
}

func splitPath(rel string) []string {
	var parts []string
	for rel != "." && rel != "" {
		dir, file := filepath.Split(rel)
		if file != "" { parts = append([]string{file}, parts...) }
		rel = filepath.Clean(dir)
	}
	return parts
}

func readOptional(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) { return nil, false, nil }
	if err != nil { return nil, false, err }
	if !info.Mode().IsRegular() { return nil, false, fmt.Errorf("not a regular file: %s", path) }
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) { return nil, false, nil }
	if err != nil { return nil, false, err }
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil || len(b) > 1<<20 { return nil, false, fmt.Errorf("cannot read %s", path) }
	return b, true, nil
}

func checkPack(root string) error {
	rootInfo, err := os.Lstat(root)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 { return ErrPack }
	p, err := safePath(root, filepath.Join("resource_packs", "KabeJavaUI", "manifest.json"))
	if err != nil { return ErrPack }
	b, ok, err := readOptional(p)
	if err != nil || !ok { return ErrPack }
	var manifest struct { Header struct { UUID string `json:"uuid"` } `json:"header"` }
	if json.Unmarshal(b, &manifest) != nil || manifest.Header.UUID != packID { return ErrPack }
	return nil
}

func Load(root string) (Settings, error) {
	mu.Lock()
	defer mu.Unlock()
	if err := checkPack(root); err != nil { return Default(), err }
	p, err := safePath(root, filepath.Join("config", "kabe-java-ui.json"))
	if err != nil { return Default(), err }
	b, ok, err := readOptional(p)
	if err != nil { return Default(), err }
	if ok { return Parse(b) }
	// Older packages did not store settings. Read their generated UI patches.
	s := Default()
	p, err = safePath(root, filepath.Join("resource_packs","KabeJavaUI","ui","hud_screen.json"))
	if err != nil { return s, err }
	b, ok, err = readOptional(p)
	if err != nil { return s, err }
	s.ShowHotbarNumbers, s.SelectionStyle = false, "vanilla"
	if ok {
		var patch map[string]json.RawMessage
		if json.Unmarshal(b,&patch) != nil { return s, ErrPack }
		if _, found := patch["hotbar_grid_frame"]; found { s.ShowHotbarNumbers = true }
		if _, found := patch["hotbar_slot_selected_image"]; found { s.SelectionStyle = "classic" }
	}
	p, err = safePath(root, filepath.Join("resource_packs","KabeJavaUI","ui","inventory_screen.json"))
	if err != nil { return s, err }
	b, ok, err = readOptional(p)
	if err != nil { return s, err }
	s.InventoryLayout = "bedrock"
	if ok {
		var patch map[string]json.RawMessage
		if json.Unmarshal(b,&patch) != nil { return s, ErrPack }
		if _, found := patch["crafting_panel_2x2"]; found { s.InventoryLayout = "java" }
	}
	return s, nil
}

func hud(s Settings) any {
	p := map[string]any{"namespace": "hud"}
	if s.SelectionStyle == "classic" {
		p["hotbar_slot_selected_image"] = map[string]any{"texture": "textures/kabe_java_ui/selected"}
	}
	if s.ShowHotbarNumbers {
		labels := make([]any, 0, 9)
		for i := 0; i < 9; i++ {
			labels = append(labels, map[string]any{fmt.Sprintf("kabe_slot_%d", i+1): map[string]any{
				"type": "label", "text": fmt.Sprint(i+1), "localize": false,
				"font_size": "small", "shadow": true, "color": []float64{0.9, 0.9, 0.9},
				"size": []int{8,8}, "anchor_from": "top_left", "anchor_to": "top_left",
				"offset": []int{1+i*20,0}, "layer": 12,
			}})
		}
		p["hotbar_grid_frame"] = map[string]any{"modifications": []any{map[string]any{
			"array_name": "controls", "operation": "insert_back",
			"value": []any{map[string]any{"kabe_slot_numbers": map[string]any{
				"type": "panel", "size": []string{"100%", "100%"}, "layer": 12,
				"bindings": []any{map[string]any{"binding_name": "#hotbar_visible", "binding_name_override": "#visible"}},
				"controls": labels,
			}}},
		}}}
	}
	if len(p) == 1 { return nil }
	return p
}

func inventory(s Settings) any {
	if s.InventoryLayout == "bedrock" { return nil }
	return map[string]any{"namespace": "crafting", "crafting_panel_2x2": map[string]any{
		"size": []int{80,83}, "anchor_from": "top_right", "anchor_to": "top_right", "offset": []int{0,0},
	}}
}

func encode(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}

func selectedPNG() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			edge := min(x, y, 23-x, 23-y)
			c := color.RGBA{}
			if edge == 0 { c = color.RGBA{36,36,36,255} }
			if edge == 1 {
				c = color.RGBA{174,174,174,255}
				if x < 12 || y < 12 { c = color.RGBA{245,245,245,255} }
			}
			img.SetRGBA(x,y,c)
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf,img)
	return buf.Bytes(), err
}

func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil { return err }
	f, err := os.CreateTemp(filepath.Dir(path), ".kabe-hud-*")
	if err != nil { return err }
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(data); err != nil { f.Close(); return err }
	if err = f.Chmod(0644); err != nil { f.Close(); return err }
	if err = f.Close(); err != nil { return err }
	return os.Rename(tmp, path)
}

type change struct {
	path, backup string
	before, after []byte
	existed bool
	remove bool
}

// Apply backs up the owned UI files before replacing them. On a write failure
// it attempts to restore every file already changed.
func Apply(root string, settings Settings) error {
	b, err := encode(settings)
	if err != nil { return err }
	if _, err = Parse(b); err != nil { return err }
	mu.Lock()
	defer mu.Unlock()
	if err = checkPack(root); err != nil { return err }
	type target struct { rel string; value any; data []byte }
	var targets []target
	if settings.SelectionStyle == "classic" {
		rel := filepath.Join("resource_packs","KabeJavaUI","textures","kabe_java_ui","selected.png")
		p, e := safePath(root, rel)
		if e != nil { return e }
		_, exists, e := readOptional(p)
		if e != nil { return e }
		if !exists {
			data, e := selectedPNG()
			if e != nil { return e }
			targets = append(targets, target{rel: rel, data: data})
		}
	}
	targets = append(targets, []target{
		{rel: filepath.Join("resource_packs","KabeJavaUI","ui","hud_screen.json"), value: hud(settings)},
		{rel: filepath.Join("resource_packs","KabeJavaUI","ui","inventory_screen.json"), value: inventory(settings)},
		{rel: filepath.Join("config","kabe-java-ui.json"), value: settings},
	}...)
	changes := make([]change, 0, len(targets))
	for _, t := range targets {
		p, e := safePath(root, t.rel)
		if e != nil { return e }
		old, exists, e := readOptional(p)
		if e != nil { return e }
		c := change{path: p, before: old, existed: exists, remove: t.value == nil && t.data == nil}
		if t.data != nil {
			c.after = t.data
		} else if !c.remove {
			c.after, e = encode(t.value)
			if e != nil { return e }
		}
		if exists == !c.remove && (c.remove || bytes.Equal(old,c.after)) { continue }
		c.backup = t.rel
		changes = append(changes,c)
	}
	if len(changes) == 0 { return nil }
	backupParent, err := safePath(root, filepath.Join("config","kabe-hud-backups"))
	if err != nil { return err }
	if err = os.MkdirAll(backupParent,0755); err != nil { return err }
	backupDir, err := os.MkdirTemp(backupParent,"save-")
	if err != nil { return err }
	for _, c := range changes {
		if c.existed {
			if err = atomicWrite(filepath.Join(backupDir,c.backup),c.before); err != nil { return err }
		}
	}
	for i, c := range changes {
		if c.remove {
			err = os.Remove(c.path)
			if errors.Is(err,os.ErrNotExist) { err = nil }
		} else { err = atomicWrite(c.path,c.after) }
		if err != nil {
			for j := i-1; j >= 0; j-- {
				prev := changes[j]
				if prev.existed { _ = atomicWrite(prev.path,prev.before) } else { _ = os.Remove(prev.path) }
			}
			return err
		}
	}
	return nil
}
