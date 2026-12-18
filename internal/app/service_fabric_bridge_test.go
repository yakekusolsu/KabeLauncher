package app

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/versions"
)

func TestFabricBridgeServiceInstallGuard(t *testing.T) {
	apppath.SetBaseRootOverride(t.TempDir())
	t.Cleanup(func() { apppath.SetBaseRootOverride("") })
	root, err := apppath.InstancesDir()
	if err != nil {
		t.Fatal(err)
	}
	instance := filepath.Join(root, "Demo")
	if err := os.MkdirAll(instance, 0755); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "bridge.mcmod")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, body := range map[string]string{"manifest.json": `{"name":"KabeBridge_samplehud","entry":"KabeFabricBridge.dll","version":"0.1.0","type":"native"}`, "KabeFabricBridge.dll": "DLL fixture", "config/bridge.json": `{"sourceId":"samplehud","features":[{"kind":"fps","x":8,"y":8,"scale":1,"color":"#FFFFFF"}]}`} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	service := NewFabricBridgeService()
	service.llVersion = func(string) (string, error) { return "26.60.14", nil }
	service.builds["fixture"] = BridgeBuild{ID: "fixture", ModName: "KabeBridge_samplehud", PackagePath: archive}
	if err = versions.WriteMeta(instance, versions.VersionMeta{GameVersion: "1.26.70.3", PackageType: "gdk"}); err != nil {
		t.Fatal(err)
	}
	if err = service.Install("Demo", "fixture", false); err == nil {
		t.Fatal("unsupported version installed")
	}
	if err = versions.WriteMeta(instance, versions.VersionMeta{GameVersion: "1.26.60.5", PackageType: "gdk"}); err != nil {
		t.Fatal(err)
	}
	if err = service.Install("Demo", "fixture", false); err != nil {
		t.Fatal(err)
	}
	service.llVersion = func(string) (string, error) { return "26.60.13", nil }
	if err = service.Install("Demo", "fixture", true); err == nil {
		t.Fatal("unsupported LeviLamina version accepted")
	}
	if _, err = os.Stat(filepath.Join(instance, "mods", "KabeBridge_samplehud", "KabeFabricBridge.dll")); err != nil {
		t.Fatal(err)
	}
	if err = service.Install("Demo", "unknown", true); err == nil {
		t.Fatal("unknown build accepted")
	}
}
