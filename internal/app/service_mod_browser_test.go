package app

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloadVerifiedRollback(t *testing.T) {
	body := []byte("fabric test JAR")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer s.Close()
	h := sha512.Sum512(body)
	want := hex.EncodeToString(h[:])
	dest := filepath.Join(t.TempDir(), "mod.jar")
	if err := downloadVerified(context.Background(), s.Client(), s.URL, dest, strings.Repeat("0", 128), int64(len(body))); err == nil {
		t.Fatal("hash mismatch accepted")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination exists after failure: %v", err)
	}
	if err := downloadVerified(context.Background(), s.Client(), s.URL, dest, want, int64(len(body))); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil || string(got) != string(body) {
		t.Fatalf("download: %q %v", got, err)
	}
	if err := downloadVerified(context.Background(), &http.Client{}, "http://127.0.0.1:1", dest, want, int64(len(body))); err == nil {
		t.Fatal("network failure accepted")
	}
	got, _ = os.ReadFile(dest)
	if string(got) != string(body) {
		t.Fatal("previous file lost on failed update")
	}
}
