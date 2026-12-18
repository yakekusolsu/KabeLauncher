//go:build windows

package versionlaunch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/versions"
)

func TestUnsupportedKabeHUDStopsBeforeGameLaunch(t *testing.T) {
	apppath.SetBaseRootOverride(t.TempDir())
	t.Cleanup(func() { apppath.SetBaseRootOverride("") })
	root, err := apppath.InstancesDir()
	if err != nil {
		t.Fatal(err)
	}
	instance := filepath.Join(root, "Demo")
	mod := filepath.Join(instance, "mods", "KabeJavaUI")
	if err := os.MkdirAll(mod, 0755); err != nil {
		t.Fatal(err)
	}
	if err := versions.WriteMeta(instance, versions.VersionMeta{GameVersion: "1.26.70.3", PackageType: "gdk"}); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(mod, "manifest.json")
	if err := os.WriteFile(manifest, []byte(`{"name":"KabeJavaUI","entry":"KabeJavaUI.dll","version":"0.1.0","type":"native"}`), 0644); err != nil {
		t.Fatal(err)
	}
	launcher := New(true)
	if got := launcher.Launch(context.Background(), "Demo", true); got != "ERR_KABE_HUD_UNSUPPORTED_VERSION" {
		t.Fatalf("enabled mod: %q", got)
	}
	if err := os.Rename(manifest, manifest+".close"); err != nil {
		t.Fatal(err)
	}
	if got := launcher.Launch(context.Background(), "Demo", true); !strings.HasPrefix(got, "ERR_NOT_FOUND_EXE:") {
		t.Fatalf("disabled mod should no longer block game launch: %q", got)
	}
}

func TestUnsupportedFabricBridgeStopsBeforeGameLaunch(t *testing.T) {
	apppath.SetBaseRootOverride(t.TempDir())
	t.Cleanup(func() { apppath.SetBaseRootOverride("") })
	root, err := apppath.InstancesDir()
	if err != nil {
		t.Fatal(err)
	}
	instance := filepath.Join(root, "BridgeDemo")
	mod := filepath.Join(instance, "mods", "KabeBridge_samplehud")
	if err := os.MkdirAll(mod, 0755); err != nil {
		t.Fatal(err)
	}
	if err := versions.WriteMeta(instance, versions.VersionMeta{GameVersion: "1.26.70.3", PackageType: "gdk"}); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(mod, "manifest.json")
	if err := os.WriteFile(manifest, []byte(`{"name":"KabeBridge_samplehud","entry":"KabeFabricBridge.dll","version":"0.1.0","type":"native"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if got := New(true).Launch(context.Background(), "BridgeDemo", true); !strings.HasPrefix(got, "ERR_KABE_BRIDGE_UNSUPPORTED_VERSION") {
		t.Fatalf("launch guard: %q", got)
	}
	if err := os.Rename(manifest, manifest+".close"); err != nil {
		t.Fatal(err)
	}
	if got := New(true).Launch(context.Background(), "BridgeDemo", true); !strings.HasPrefix(got, "ERR_NOT_FOUND_EXE:") {
		t.Fatalf("disabled bridge blocked launch: %q", got)
	}
}
