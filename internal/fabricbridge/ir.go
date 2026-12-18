package fabricbridge

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const TargetGame = "1.26.60.5"
const TargetLeviLamina = "26.60.14"

func Supports(gameVersion, packageType string) bool {
	return strings.TrimSpace(gameVersion) == TargetGame && strings.EqualFold(strings.TrimSpace(packageType), "gdk")
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type Feature struct {
	Kind  string `json:"kind"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Scale int    `json:"scale"`
	Color string `json:"color"`
}
type Declaration struct {
	Schema   int       `json:"schema"`
	ModID    string    `json:"modId"`
	Features []Feature `json:"features"`
}
type IR struct {
	SourceID          string    `json:"sourceId"`
	SourceVersion     string    `json:"sourceVersion"`
	GameVersion       string    `json:"gameVersion"`
	LeviLaminaVersion string    `json:"leviLaminaVersion"`
	Features          []Feature `json:"features"`
	License           []string  `json:"license"`
}

func (d Declaration) Validate(id string) error {
	if d.Schema != 1 || d.ModID != id {
		return errors.New("kabe.bridge.json の schema または modId が不正です")
	}
	if len(d.Features) == 0 || len(d.Features) > 4 {
		return errors.New("機能数は 1～4 個にしてください")
	}
	seen := map[string]bool{}
	for _, f := range d.Features {
		switch f.Kind {
		case "coordinates", "fps", "keystrokes", "cps":
		default:
			return fmt.Errorf("未対応機能: %q", f.Kind)
		}
		if seen[f.Kind] {
			return fmt.Errorf("機能が重複しています: %q", f.Kind)
		}
		seen[f.Kind] = true
		if f.X < 0 || f.X > 4096 || f.Y < 0 || f.Y > 4096 || f.Scale < 1 || f.Scale > 4 || !hexColor.MatchString(f.Color) {
			return fmt.Errorf("%s の HUD 設定が不正です", f.Kind)
		}
	}
	return nil
}

func MakeIR(r Report) (IR, error) {
	if r.Declaration == nil || r.Status == "非対応" || r.Status == "判定不能" {
		return IR{}, errors.New("宣言とライセンスを確認できる Mod のみ生成できます")
	}
	return IR{SourceID: r.Manifest.ID, SourceVersion: r.Manifest.Version, GameVersion: TargetGame, LeviLaminaVersion: TargetLeviLamina, Features: append([]Feature(nil), r.Features...), License: append([]string(nil), r.License...)}, nil
}
