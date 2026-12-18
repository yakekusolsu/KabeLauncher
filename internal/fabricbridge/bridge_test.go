package fabricbridge

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassReferencesExcludeStringLiterals(t *testing.T) {
	b := []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 61, 0, 4}
	putString := func(s string) { b = append(b, 1, byte(len(s)>>8), byte(len(s))); b = append(b, []byte(s)...) }
	putString("net/fabricmc/fake/StringOnly")                                  // CP index 1, no Class entry
	putString("net/fabricmc/fabric/api/client/rendering/v1/HudRenderCallback") // index 2
	b = append(b, 7, 0, 2)                                                     // CP index 3 references index 2
	refs := map[string]bool{}
	scanClass(b, refs)
	if refs["net/fabricmc/fake/StringOnly"] || !refs["net/fabricmc/fabric/api/client/rendering/v1/HudRenderCallback"] {
		t.Fatalf("references: %+v", refs)
	}
	if len(refs) != 1 {
		t.Fatalf("unexpected references: %+v", refs)
	}
}

func jar(t *testing.T, files map[string]string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "test.jar")
	f, e := os.Create(file)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for name, body := range files {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(body)); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	return file
}
func fixture() map[string]string {
	return map[string]string{
		"fabric.mod.json":                  `{"schemaVersion":1,"id":"samplehud","name":"Sample HUD","version":"1.0.0","license":"MIT","environment":"client","depends":{"minecraft":"1.21.x","fabricloader":">=0.16.0"},"entrypoints":{"client":["example.Sample"]}}`,
		"kabe.bridge.json":                 `{"schema":1,"modId":"samplehud","features":[{"kind":"coordinates","x":8,"y":8,"scale":1,"color":"#FFFFFF"},{"kind":"fps","x":8,"y":30,"scale":1,"color":"#00FF00"},{"kind":"keystrokes","x":8,"y":52,"scale":1,"color":"#FFFFFF"},{"kind":"cps","x":8,"y":74,"scale":1,"color":"#FFFFFF"}]}`,
		"assets/samplehud/lang/en_us.json": `{"title":"Sample"}`,
	}
}
func TestParseGeneratePackage(t *testing.T) {
	p, e := Prepare(jar(t, fixture()))
	if e != nil {
		t.Fatal(e)
	}
	if p.Report.Status != "自動移植対応" || len(p.IR.Features) != 4 || len(p.Report.Assets) != 1 {
		t.Fatalf("bad report: %+v", p.Report)
	}
	if len(p.Report.Entrypoints) != 1 || p.Report.Entrypoints[0] != "client: example.Sample" {
		t.Fatalf("entrypoints: %+v", p.Report.Entrypoints)
	}
	dir := filepath.Join(t.TempDir(), "generated")
	if e = Generate(p, dir); e != nil {
		t.Fatal(e)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "xmake-repo", "packages", "l", "levilamina", "versions", "versions.txt")); err != nil || !strings.Contains(string(b), "26.60.14") {
		t.Fatalf("SDK pin missing: %v", err)
	}
	b, e := os.ReadFile(filepath.Join(dir, "Generated.h"))
	if e != nil || !strings.Contains(string(b), "Kind::Coordinates") {
		t.Fatalf("bad generated code: %v", e)
	}
	b, e = os.ReadFile(filepath.Join(dir, "config", "bridge.json"))
	if e != nil {
		t.Fatal(e)
	}
	var config map[string]any
	if e = json.Unmarshal(b, &config); e != nil || config["sourceId"] != "samplehud" {
		t.Fatalf("bad config: %v", e)
	}
	b, e = os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest map[string]any
	if e = json.Unmarshal(b, &manifest); e != nil || manifest["platform"] != "client" {
		t.Fatalf("client manifest: %v", e)
	}
	if _, e = Package(dir); e == nil {
		t.Fatal("packaged without a DLL")
	}
	if e = os.MkdirAll(filepath.Join(dir, "dist"), 0755); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "dist", "KabeFabricBridge.dll"), []byte("test DLL"), 0644); e != nil {
		t.Fatal(e)
	}
	archive, e := Package(dir)
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(archive)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	seen := map[string]bool{}
	for _, entry := range z.File {
		seen[entry.Name] = true
	}
	for _, name := range []string{"KabeFabricBridge.dll", "manifest.json", "config/bridge.json", "Bridge.cpp", "BridgeAPI.h", "COPYING"} {
		if !seen[name] {
			t.Fatalf("package lacks %s", name)
		}
	}
}
func TestUnsafeArchives(t *testing.T) {
	for _, name := range []string{"../evil", `C:\evil`, "/evil", "assets/../../evil"} {
		t.Run(name, func(t *testing.T) {
			files := fixture()
			files[name] = "evil"
			_, e := Analyze(jar(t, files))
			if e == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
	files := fixture()
	files["huge.bin"] = strings.Repeat("x", maxEntrySize+1)
	if _, e := Analyze(jar(t, files)); e == nil {
		t.Fatal("bomb accepted")
	}
	file := filepath.Join(t.TempDir(), "broken.jar")
	os.WriteFile(file, []byte("not a zip"), 0644)
	if _, e := Analyze(file); e == nil {
		t.Fatal("broken jar accepted")
	}
}
func TestConservativeClassification(t *testing.T) {
	files := fixture()
	delete(files, "kabe.bridge.json")
	r, e := Analyze(jar(t, files))
	if e != nil || r.Status != "手動移植が必要" {
		t.Fatalf("status %s, %v", r.Status, e)
	}
	files = fixture()
	files["fabric.mod.json"] = `{"id":"samplehud","name":"test","version":"1","license":"MIT","depends":{"fabricloader":">=0.16","helpermod":"*"},"mixins":["mixins.json"]}`
	r, e = Analyze(jar(t, files))
	if e != nil || r.Status != "一部移植対応" || len(r.Unsupported) == 0 || len(r.Dependencies) == 0 {
		t.Fatalf("bad mixed case: %+v, %v", r, e)
	}
	files = fixture()
	files["fabric.mod.json"] = `{"id":"samplehud","version":"1"}`
	r, e = Analyze(jar(t, files))
	if e != nil || r.Status != "非対応" {
		t.Fatalf("license: %+v, %v", r, e)
	}
}
func TestUnknownFeatureRejected(t *testing.T) {
	files := fixture()
	files["kabe.bridge.json"] = `{"schema":1,"modId":"samplehud","features":[{"kind":"inventory","x":1,"y":1,"scale":1,"color":"#FFFFFF"}]}`
	if _, e := Analyze(jar(t, files)); e == nil {
		t.Fatal("unknown feature accepted")
	}
}

func TestManualDeclarationRequiresKnownLicense(t *testing.T) {
	files := fixture()
	delete(files, "kabe.bridge.json")
	feature := []Feature{{Kind: "fps", X: 8, Y: 8, Scale: 1, Color: "#FFFFFF"}}
	p, err := PrepareManual(jar(t, files), feature)
	if err != nil || p.Report.Status != "一部移植対応" || len(p.IR.Features) != 1 {
		t.Fatalf("manual preview: %+v, %v", p, err)
	}
	files["fabric.mod.json"] = `{"id":"samplehud","version":"1","license":"All Rights Reserved"}`
	if _, err := PrepareManual(jar(t, files), feature); err == nil {
		t.Fatal("unknown license accepted")
	}
	files["fabric.mod.json"] = `{"id":"samplehud","version":"1","license":["MIT","proprietary"]}`
	if _, err := PrepareManual(jar(t, files), feature); err == nil {
		t.Fatal("ambiguous license accepted")
	}
}
