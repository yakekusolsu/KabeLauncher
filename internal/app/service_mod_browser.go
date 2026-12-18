package app

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/liteldev/LeviLauncher/internal/curseforge"
	"github.com/liteldev/LeviLauncher/internal/modbrowser"
)

// ModBrowserService shares the provider model between the two marketplaces.
// Installation of Bedrock add-ons remains in the existing package manager.
type ModBrowserService struct {
	browser *modbrowser.Browser
	mu      sync.Mutex
	cancel  context.CancelFunc
	client  *http.Client
}

func NewModBrowserService() *ModBrowserService {
	c := &http.Client{Timeout: 30 * time.Second}
	return &ModBrowserService{browser: modbrowser.New("https://api.modrinth.com", "https://api.curseforge.com", curseforge.APIKey(), c), client: c}
}

func (s *ModBrowserService) Search(q modbrowser.SearchRequest) (modbrowser.SearchResult, error) {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	s.cancel = cancel
	s.mu.Unlock()
	defer cancel()
	return s.browser.Search(ctx, q)
}
func (s *ModBrowserService) CancelSearch() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.mu.Unlock()
}
func (s *ModBrowserService) GetDetail(source, id string) (modbrowser.Detail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return s.browser.Detail(ctx, source, id)
}
func (s *ModBrowserService) GetCategories(source string) ([]modbrowser.Category, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return s.browser.Categories(ctx, source)
}

// DownloadFabricJar verifies a Modrinth file and stages it for Bridge's
// static analyzer. The JAR is never executed or installed into Minecraft.
func (s *ModBrowserService) DownloadFabricJar(projectID, versionID, fileName string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	detail, err := s.browser.Detail(ctx, "modrinth", projectID)
	if err != nil {
		return "", err
	}
	for _, f := range detail.Files {
		if f.ID == versionID && f.Name == fileName && f.Installable {
			dir, err := os.UserCacheDir()
			if err != nil {
				return "", err
			}
			dir = filepath.Join(dir, "KabeLauncher", "FabricBridge", "downloads")
			if err = os.MkdirAll(dir, 0700); err != nil {
				return "", err
			}
			u, err := url.Parse(f.URL)
			if err != nil {
				return "", err
			}
			if u.Scheme != "https" || !strings.EqualFold(u.Hostname(), "cdn.modrinth.com") || u.User != nil {
				return "", errors.New("unsupported download host")
			}
			if len(f.SHA512) != 128 {
				return "", errors.New("invalid SHA-512")
			}
			dest := filepath.Join(dir, projectID+"-"+versionID+"-"+f.SHA512[:16]+".jar")
			if stat, e := os.Stat(dest); e == nil && stat.Size() <= 128<<20 && (f.Size <= 0 || stat.Size() == f.Size) {
				if existing, e := os.ReadFile(dest); e == nil {
					sum := sha512.Sum512(existing)
					if strings.EqualFold(hex.EncodeToString(sum[:]), f.SHA512) {
						return dest, nil
					}
				}
			}
			if err = downloadVerified(ctx, s.client, f.URL, dest, f.SHA512, f.Size); err != nil {
				return "", err
			}
			return dest, nil
		}
	}
	return "", errors.New("Fabric JAR was not found or cannot be verified")
}

func downloadVerified(ctx context.Context, client *http.Client, src, dest, want string, size int64) error {
	if len(want) != 128 {
		return errors.New("SHA-512 is required")
	}
	if size < 0 || size > 128<<20 {
		return errors.New("file exceeds 128 MiB limit")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", src, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".bridge-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha512.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, 128<<20+1))
	if err != nil {
		return err
	}
	if n > 128<<20 {
		return errors.New("file exceeds 128 MiB limit")
	}
	if size > 0 && n != size {
		return errors.New("download size mismatch")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("SHA-512 mismatch")
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}
