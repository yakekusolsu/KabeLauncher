package modbrowser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchProvidersAndPaging(t *testing.T) {
	var requests []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.String())
		if r.URL.Path == "/v2/search" {
			if r.URL.Query().Get("offset") != "20" || r.URL.Query().Get("limit") != "20" || r.URL.Query().Get("index") != "downloads" || !strings.Contains(r.URL.Query().Get("facets"), "categories:fabric") {
				t.Errorf("Modrinth parameters: %s", r.URL)
			}
			w.Write([]byte(`{"hits":[{"project_id":"A1","title":"HUD","author":"me","versions":["1.21.1"]}],"total_hits":42}`))
			return
		}
		if r.URL.Path == "/v1/mods/search" {
			if r.Header.Get("x-api-key") != "fixture" || r.URL.Query().Get("gameId") != "78022" || r.URL.Query().Get("index") != "20" || r.URL.Query().Get("sortField") != "2" {
				t.Errorf("CurseForge parameters: %s", r.URL)
			}
			w.Write([]byte(`{"data":[{"id":7,"gameId":78022,"name":"Bedrock pack","allowModDistribution":true,"isAvailable":true,"latestFiles":[{"fileName":"pack.mcaddon","isAvailable":true,"downloadUrl":"https://files.example/pack.mcaddon","gameVersions":["1.26.60"]}]}],"pagination":{"totalCount":25}}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer s.Close()
	b := New(s.URL, s.URL, "fixture", s.Client())
	m, err := b.Search(context.Background(), SearchRequest{Source: "modrinth", Sort: "downloads", Loader: "fabric", Page: 2})
	if err != nil || m.Total != 42 || len(m.Items) != 1 || m.Items[0].Installable {
		t.Fatalf("modrinth: %+v %v", m, err)
	}
	c, err := b.Search(context.Background(), SearchRequest{Source: "curseforge", Sort: "popular", Page: 2})
	if err != nil || c.Total != 25 || len(c.Items) != 1 || !c.Items[0].Installable {
		t.Fatalf("curseforge: %+v %v", c, err)
	}
	_, _ = b.Search(context.Background(), SearchRequest{Source: "curseforge", Sort: "popular", Page: 2})
	if len(requests) != 2 {
		t.Fatalf("cache misses: %d", len(requests))
	}
}

func TestErrorsAndCompatibility(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/search":
			w.Write([]byte(`{"hits":[],"total_hits":0}`))
		case "/v1/mods/search":
			w.WriteHeader(429)
		case "/v1/mods/9":
			w.Write([]byte(`{"data":{"id":9,"gameId":432,"name":"Java"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	b := New(s.URL, s.URL, "", s.Client())
	empty, err := b.Search(context.Background(), SearchRequest{Source: "modrinth"})
	if err != nil || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("empty: %+v %v", empty, err)
	}
	if _, err = b.Search(context.Background(), SearchRequest{Source: "curseforge"}); err == nil || !strings.Contains(err.Error(), "キー") {
		t.Fatalf("missing key: %v", err)
	}
	b = New(s.URL, s.URL, "fixture", s.Client())
	if _, err = b.Search(context.Background(), SearchRequest{Source: "curseforge"}); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("rate limit: %v", err)
	}
	if _, err = b.Detail(context.Background(), "curseforge", "9"); err == nil || !strings.Contains(err.Error(), "Java Edition") {
		t.Fatalf("Java rejection: %v", err)
	}
	if cfInstallable(cfFile{FileName: "../pack.mcaddon", IsAvailable: true, DownloadURL: "https://x", GameVersions: []string{"1.26"}}) {
		t.Fatal("unsafe filename accepted")
	}
	if cfInstallable(cfFile{FileName: "pack.jar", IsAvailable: true, DownloadURL: "https://x", GameVersions: []string{"1.26"}}) {
		t.Fatal("Java JAR accepted")
	}
}

func TestAuthenticationAndNetworkFailures(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	b := New(s.URL, s.URL, "fixture", s.Client())
	if _, err := b.Search(context.Background(), SearchRequest{Source: "curseforge"}); err == nil || !strings.Contains(err.Error(), "authentication") {
		t.Fatalf("authentication error: %v", err)
	}
	s.Close()
	b = New(s.URL, s.URL, "fixture", s.Client())
	if _, err := b.Search(context.Background(), SearchRequest{Source: "modrinth"}); err == nil || !strings.Contains(err.Error(), "connection") {
		t.Fatalf("network error: %v", err)
	}
}

func TestModrinthDetailDependencies(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/project/A1":
			w.Write([]byte(`{"id":"A1","title":"HUD","body":"text","gallery":[{"url":"https://img.example/a.png"}]}`))
		case "/v2/project/A1/version":
			w.Write([]byte(`[{"id":"V1","version_number":"1.0","loaders":["fabric"],"game_versions":["1.21.1"],"dependencies":[{"project_id":"DEP","dependency_type":"required"}],"files":[{"filename":"hud.jar","url":"https://cdn.modrinth.com/hud.jar","hashes":{"sha512":"` + strings.Repeat("a", 128) + `"},"size":10}]}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	b := New(s.URL, s.URL, "", s.Client())
	d, err := b.Detail(context.Background(), "modrinth", "A1")
	if err != nil || len(d.Files) != 1 || !d.Files[0].Installable || len(d.Files[0].Dependencies) != 1 || d.Files[0].Dependencies[0] != "DEP" {
		t.Fatalf("detail: %+v %v", d, err)
	}
}
