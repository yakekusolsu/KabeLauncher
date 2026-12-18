package fabricbridge

import (
	"archive/zip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed templates/**
var templateFiles embed.FS

type Plan struct {
	Report      Report `json:"report"`
	IR          IR     `json:"ir"`
	SHA256      string `json:"sha256"`
	ModName     string `json:"modName"`
	Preview     string `json:"preview"`
	LicenseText string `json:"-"`
}

func Prepare(jar string) (Plan, error) {
	r, e := Analyze(jar)
	if e != nil {
		return Plan{}, e
	}
	ir, e := MakeIR(r)
	if e != nil {
		return Plan{Report: r}, e
	}
	f, e := os.Open(jar)
	if e != nil {
		return Plan{}, e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return Plan{}, e
	}
	p := Plan{Report: r, IR: ir, SHA256: hex.EncodeToString(h.Sum(nil)), ModName: "KabeBridge_" + ir.SourceID}
	p.LicenseText = readLicense(jar)
	p.Preview = fmt.Sprintf("%s (%s) → LeviLamina %s / Minecraft %s\n機能: ", ir.SourceID, ir.SourceVersion, TargetLeviLamina, TargetGame)
	for i, x := range ir.Features {
		if i > 0 {
			p.Preview += ", "
		}
		p.Preview += x.Kind
	}
	p.Preview += "\n導入先: 選択したインスタンスの mods/" + p.ModName + "\nJava クラスと元のリソースは含めません。"
	return p, nil
}

// PrepareManual creates a separate, explicit HUD declaration for a JAR whose
// bytecode cannot establish its behavior. It never copies or translates code.
func PrepareManual(jar string, features []Feature) (Plan, error) {
	r, err := Analyze(jar)
	if err != nil {
		return Plan{}, err
	}
	if r.Declaration != nil {
		return Prepare(jar)
	}
	if r.Status == "非対応" {
		return Plan{Report: r}, errors.New("ライセンスを確認できない JAR は生成できません")
	}
	d := Declaration{Schema: 1, ModID: r.Manifest.ID, Features: features}
	if err = d.Validate(r.Manifest.ID); err != nil {
		return Plan{Report: r}, err
	}
	r.Declaration = &d
	r.Features = features
	r.Status = "一部移植対応"
	r.Reasons = append(r.Reasons, "ユーザーが選択した HUD を新規実装します。元の Java 動作を推定・移植したものではありません")
	ir, err := MakeIR(r)
	if err != nil {
		return Plan{Report: r}, err
	}
	f, err := os.Open(jar)
	if err != nil {
		return Plan{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return Plan{}, err
	}
	p := Plan{Report: r, IR: ir, SHA256: hex.EncodeToString(h.Sum(nil)), ModName: "KabeBridge_" + ir.SourceID}
	p.LicenseText = readLicense(jar)
	p.Preview = fmt.Sprintf("%s → 手動選択した HUD を新規生成\n導入先: 選択したインスタンスの mods/%s\n元の Java コード、Mixin、リソースは含めません。", ir.SourceID, p.ModName)
	return p, nil
}

func Generate(p Plan, dir string) error {
	if !safeID.MatchString(p.IR.SourceID) || p.ModName != "KabeBridge_"+p.IR.SourceID || len(p.IR.Features) == 0 {
		return errors.New("不正な変換計画")
	}
	if _, e := os.Stat(dir); e == nil {
		return errors.New("出力先は既に存在します")
	}
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(dir)
		}
	}()
	files := []string{"Bridge.cpp", "BridgeAPI.h", "xmake.lua", "xmake-repo/packages/l/levilamina/xmake.lua", "xmake-repo/packages/l/levilamina/versions/versions.txt", "COPYING"}
	for _, name := range files {
		b, e := templateFiles.ReadFile("templates/" + name)
		if e != nil {
			return e
		}
		dest := filepath.Join(dir, filepath.FromSlash(name))
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			return e
		}
		if e = os.WriteFile(dest, b, 0644); e != nil {
			return e
		}
	}
	header := `#pragma once
#include <cstddef>
namespace kabe::bridge {
enum class Kind { Coordinates, FPS, Keystrokes, CPS };
struct FeatureSpec { Kind kind; const char* name; };
inline constexpr const char* kSourceID = ` + fmt.Sprintf("%q", p.IR.SourceID) + `;
inline constexpr FeatureSpec kFeatures[] = {
`
	for _, f := range p.IR.Features {
		kind := map[string]string{"coordinates": "Coordinates", "fps": "FPS", "keystrokes": "Keystrokes", "cps": "CPS"}[f.Kind]
		if kind == "" {
			return fmt.Errorf("unknown feature: %s", f.Kind)
		}
		header += "    {Kind::" + kind + ", " + fmt.Sprintf("%q", f.Kind) + "},\n"
	}
	header += `};
inline constexpr std::size_t kFeatureCount = sizeof(kFeatures) / sizeof(kFeatures[0]);
}
`
	if e := os.WriteFile(filepath.Join(dir, "Generated.h"), []byte(header), 0644); e != nil {
		return e
	}
	config := map[string]any{"schema": 1, "sourceId": p.IR.SourceID, "sourceVersion": p.IR.SourceVersion, "features": p.IR.Features, "license": p.IR.License}
	b, e := json.MarshalIndent(config, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Join(dir, "config"), 0755); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "config", "bridge.json"), append(b, '\n'), 0644); e != nil {
		return e
	}
	manifest := map[string]string{"name": p.ModName, "entry": "KabeFabricBridge.dll", "version": "0.1.0", "type": "native", "platform": "client", "author": "KabeLauncher", "description": "Generated HUD bridge for " + p.IR.SourceID}
	b, e = json.MarshalIndent(manifest, "", "  ")
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "manifest.json"), append(b, '\n'), 0644); e != nil {
		return e
	}
	notice := "Generated from the explicit HUD declaration of " + p.IR.SourceID + " " + p.IR.SourceVersion + ".\nOriginal Java classes and assets are not included.\nSource license: " + strings.Join(p.IR.License, ", ") + "\n"
	if e = os.WriteFile(filepath.Join(dir, "NOTICE.txt"), []byte(notice), 0644); e != nil {
		return e
	}
	if p.LicenseText != "" {
		if e = os.WriteFile(filepath.Join(dir, "SOURCE_LICENSE.txt"), []byte(p.LicenseText), 0644); e != nil {
			return e
		}
	}
	success = true
	return nil
}

func Package(dir string) (string, error) {
	dll := filepath.Join(dir, "dist", "KabeFabricBridge.dll")
	if _, e := os.Stat(dll); e != nil {
		return "", e
	}
	dest := filepath.Join(dir, "dist", "KabeFabricBridge.mcmod")
	f, e := os.Create(dest)
	if e != nil {
		return "", e
	}
	defer f.Close()
	z := zip.NewWriter(f)
	files := []string{"KabeFabricBridge.dll", "manifest.json", "config/bridge.json", "NOTICE.txt", "COPYING", "Bridge.cpp", "BridgeAPI.h", "Generated.h", "xmake.lua", "xmake-repo/packages/l/levilamina/xmake.lua", "xmake-repo/packages/l/levilamina/versions/versions.txt"}
	if _, err := os.Stat(filepath.Join(dir, "SOURCE_LICENSE.txt")); err == nil {
		files = append(files, "SOURCE_LICENSE.txt")
	}
	for _, name := range files {
		source := filepath.Join(dir, filepath.FromSlash(name))
		if name == "KabeFabricBridge.dll" {
			source = dll
		}
		b, e := os.ReadFile(source)
		if e != nil {
			z.Close()
			return "", e
		}
		w, e := z.Create(name)
		if e != nil {
			z.Close()
			return "", e
		}
		if _, e = w.Write(b); e != nil {
			z.Close()
			return "", e
		}
	}
	if e = z.Close(); e != nil {
		return "", e
	}
	return dest, nil
}

func readLicense(jar string) string {
	z, err := zip.OpenReader(jar)
	if err != nil {
		return ""
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == "LICENSE" || f.Name == "LICENSE.txt" {
			if f.UncompressedSize64 > 1<<20 {
				return ""
			}
			b, err := readBounded(f)
			if err == nil {
				return string(b)
			}
		}
	}
	return ""
}
