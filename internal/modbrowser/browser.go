package modbrowser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// SearchRequest is deliberately source neutral. All searches are scoped to
// Mods (or Bedrock add-ons); the providers never mix Java and Bedrock files.
type SearchRequest struct {
	Source      string `json:"source"`
	Query       string `json:"query"`
	Sort        string `json:"sort"`
	Category    string `json:"category"`
	Version     string `json:"version"`
	Loader      string `json:"loader"`
	Environment string `json:"environment"`
	Page        int    `json:"page"`
	PageSize    int    `json:"pageSize"`
}

type Item struct {
	ID          string   `json:"id"`
	Source      string   `json:"source"`
	Name        string   `json:"name"`
	Author      string   `json:"author"`
	Summary     string   `json:"summary"`
	Icon        string   `json:"icon"`
	Downloads   int64    `json:"downloads"`
	Categories  []string `json:"categories"`
	Updated     string   `json:"updated"`
	Versions    []string `json:"versions"`
	Loaders     []string `json:"loaders"`
	URL         string   `json:"url"`
	Kind        string   `json:"kind"` // java-mod, bedrock-addon, or unknown
	Installable bool     `json:"installable"`
	Reason      string   `json:"reason"`
}

type File struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	GameVersions []string `json:"gameVersions"`
	Loaders      []string `json:"loaders"`
	Dependencies []string `json:"dependencies"`
	URL          string   `json:"url"`
	SHA256       string   `json:"sha256"`
	Size         int64    `json:"size"`
	Installable  bool     `json:"installable"`
	Reason       string   `json:"reason"`
}

type Detail struct {
	Item        Item     `json:"item"`
	Description string   `json:"description"`
	Screenshots []string `json:"screenshots"`
	Files       []File   `json:"files"`
}

type SearchResult struct {
	Items    []Item `json:"items"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Provider interface {
	Search(context.Context, SearchRequest) (SearchResult, error)
	Detail(context.Context, string) (Detail, error)
	Categories(context.Context) ([]Category, error)
}

type cached struct {
	value SearchResult
	until time.Time
}
type Browser struct {
	Providers map[string]Provider
	mu        sync.Mutex
	cache     map[string]cached
}

func New(modrinthURL, curseForgeURL, curseForgeKey string, client *http.Client) *Browser {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &Browser{Providers: map[string]Provider{
		"modrinth":   &modrinth{base: modrinthURL, client: client},
		"curseforge": &curseForge{base: curseForgeURL, key: curseForgeKey, client: client},
	}, cache: map[string]cached{}}
}

func (b *Browser) provider(source string) (Provider, error) {
	p := b.Providers[source]
	if p == nil {
		return nil, fmt.Errorf("unknown source %q", source)
	}
	return p, nil
}

func (b *Browser) Search(ctx context.Context, q SearchRequest) (SearchResult, error) {
	p, err := b.provider(q.Source)
	if err != nil {
		return SearchResult{}, err
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 50 {
		q.PageSize = 20
	}
	if len(q.Query) > 200 || len(q.Category) > 80 || len(q.Version) > 80 {
		return SearchResult{}, errors.New("search filter is too long")
	}
	key := fmt.Sprintf("%#v", q)
	b.mu.Lock()
	entry, ok := b.cache[key]
	b.mu.Unlock()
	if ok && time.Now().Before(entry.until) {
		return entry.value, nil
	}
	result, err := p.Search(ctx, q)
	if err != nil {
		return result, err
	}
	if result.Items == nil {
		result.Items = []Item{}
	}
	b.mu.Lock()
	if len(b.cache) > 100 {
		b.cache = map[string]cached{}
	}
	b.cache[key] = cached{result, time.Now().Add(2 * time.Minute)}
	b.mu.Unlock()
	return result, nil
}

func (b *Browser) Detail(ctx context.Context, source, id string) (Detail, error) {
	p, err := b.provider(source)
	if err != nil {
		return Detail{}, err
	}
	if !safeID(id) {
		return Detail{}, errors.New("invalid project ID")
	}
	return p.Detail(ctx, id)
}
func (b *Browser) Categories(ctx context.Context, source string) ([]Category, error) {
	p, err := b.provider(source)
	if err != nil {
		return nil, err
	}
	return p.Categories(ctx)
}
func safeID(id string) bool {
	if id == "" || len(id) > 80 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// requestJSON returns only bounded JSON. Never include the API key or a
// response body in errors; third-party servers may echo credentials.
func requestJSON(ctx context.Context, c *http.Client, base, path, key string, out any) error {
	u, err := url.Parse(base)
	if err != nil {
		return err
	}
	ref, err := url.Parse(path)
	if err != nil {
		return err
	}
	u = u.ResolveReference(ref)
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "KabeLauncher/ModBrowser (https://github.com/yakekusolsu/KabeLauncher)")
	if key != "" {
		req.Header.Set("x-api-key", key)
	}
	safeClient := *c
	safeClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := safeClient.Do(req)
	if err != nil {
		return fmt.Errorf("API connection failed: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 401, 403:
		return errors.New("API authentication failed (HTTP 401/403)")
	case 429:
		return errors.New("API rate limit reached (HTTP 429)")
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}
	if err = decodeLimited(resp.Body, out); err != nil {
		return fmt.Errorf("API response invalid: %w", err)
	}
	return nil
}

func facet(groups ...string) string {
	parts := make([]string, 0, len(groups))
	for _, g := range groups {
		if strings.TrimSpace(g) != "" {
			parts = append(parts, g)
		}
	}
	return "[" + strings.Join(parts, ",") + "]"
}
