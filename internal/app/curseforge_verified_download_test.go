package app

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cursetypes "github.com/liteldev/LeviLauncher/internal/curseforge/client/types"
)

func TestVerifyCurseForgeFile(t *testing.T) {
	data := []byte("verified add-on")
	p := filepath.Join(t.TempDir(), "pack.mcaddon")
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	h := sha1.Sum(data)
	f := cursetypes.File{FileLength: len(data), Hashes: []cursetypes.Hashes{{Value: hex.EncodeToString(h[:]), Algo: cursetypes.HashAlgoSHA1}}}
	if err := verifyCurseForgeFile(p, f); err != nil {
		t.Fatal(err)
	}
	f.Hashes[0].Value = strings.Repeat("0", 40)
	if err := verifyCurseForgeFile(p, f); err == nil {
		t.Fatal("hash mismatch accepted")
	}
	f.Hashes = nil
	f.FileLength++
	if err := verifyCurseForgeFile(p, f); err == nil {
		t.Fatal("length mismatch accepted")
	}
}

func TestRemoveCurseForgeTempFileRejectsUnrelatedPath(t *testing.T) {
	p := filepath.Join(t.TempDir(), "user.txt")
	if err := os.WriteFile(p, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	a := &Minecraft{}
	if got := a.RemoveCurseForgeTempFile(p); got != "ERR_PATH_ESCAPE" {
		t.Fatalf("got %s", got)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}
