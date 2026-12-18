package modbrowser

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

func decodeLimited(r io.Reader, out any) error {
	data, err := io.ReadAll(io.LimitReader(r, 8<<20+1))
	if err != nil {
		return err
	}
	if len(data) > 8<<20 {
		return errors.New("response exceeds 8 MiB")
	}
	return json.Unmarshal(data, out)
}

type modrinth struct {
	base   string
	client *http.Client
}

func (m *modrinth) Search(ctx context.Context, q SearchRequest) (SearchResult, error) {
	v := url.Values{}
	v.Set("query", q.Query)
	v.Set("offset", strconv.Itoa((q.Page-1)*q.PageSize))
	v.Set("limit", strconv.Itoa(q.PageSize))
	sort := map[string]string{"popular": "relevance", "downloads": "downloads", "updated": "updated", "newest": "newest"}[q.Sort]
	if sort == "" {
		sort = "relevance"
	}
	v.Set("index", sort)
	groups := []string{`["project_type:mod"]`}
	for _, f := range [][2]string{{"categories", q.Category}, {"versions", q.Version}, {"categories", q.Loader}, {"environment", q.Environment}} {
		if f[1] != "" {
			b, _ := json.Marshal([]string{f[0] + ":" + f[1]})
			groups = append(groups, string(b))
		}
	}
	v.Set("facets", facet(groups...))
	var raw struct {
		Hits []struct {
			ID          string   `json:"project_id"`
			Title       string   `json:"title"`
			Description string   `json:"description"`
			Author      string   `json:"author"`
			Icon        string   `json:"icon_url"`
			Downloads   int64    `json:"downloads"`
			Categories  []string `json:"categories"`
			Versions    []string `json:"versions"`
			Updated     string   `json:"date_modified"`
			Slug        string   `json:"slug"`
		} `json:"hits"`
		Total int `json:"total_hits"`
	}
	if err := requestJSON(ctx, m.client, m.base, "/v2/search?"+v.Encode(), "", &raw); err != nil {
		return SearchResult{}, err
	}
	result := SearchResult{Items: []Item{}, Total: raw.Total, Page: q.Page, PageSize: q.PageSize}
	for _, h := range raw.Hits {
		result.Items = append(result.Items, Item{ID: h.ID, Source: "modrinth", Name: h.Title, Author: h.Author, Summary: h.Description, Icon: h.Icon, Downloads: h.Downloads, Categories: h.Categories, Updated: h.Updated, Versions: h.Versions, URL: "https://modrinth.com/mod/" + url.PathEscape(h.ID), Kind: "java-mod", Reason: "Java Edition 専用。Fabric JAR は Bridge で静的解析できます"})
	}
	return result, nil
}
func (m *modrinth) Detail(ctx context.Context, id string) (Detail, error) {
	var p struct {
		ID          string   `json:"id"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Body        string   `json:"body"`
		Icon        string   `json:"icon_url"`
		Downloads   int64    `json:"downloads"`
		Categories  []string `json:"categories"`
		Updated     string   `json:"updated"`
		Versions    []string `json:"game_versions"`
		Gallery     []struct {
			URL string `json:"url"`
		} `json:"gallery"`
	}
	if err := requestJSON(ctx, m.client, m.base, "/v2/project/"+id, "", &p); err != nil {
		return Detail{}, err
	}
	var versions []struct {
		ID           string   `json:"id"`
		Number       string   `json:"version_number"`
		GameVersions []string `json:"game_versions"`
		Loaders      []string `json:"loaders"`
		Dependencies []struct {
			ProjectID string `json:"project_id"`
			Type      string `json:"dependency_type"`
		} `json:"dependencies"`
		Files []struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
			Size     int64  `json:"size"`
			Hashes   struct {
				SHA512 string `json:"sha512"`
			} `json:"hashes"`
		} `json:"files"`
	}
	if err := requestJSON(ctx, m.client, m.base, "/v2/project/"+id+"/version", "", &versions); err != nil {
		return Detail{}, err
	}
	d := Detail{Item: Item{ID: id, Source: "modrinth", Name: p.Title, Summary: p.Description, Icon: p.Icon, Downloads: p.Downloads, Categories: p.Categories, Updated: p.Updated, Versions: p.Versions, Kind: "java-mod", URL: "https://modrinth.com/mod/" + url.PathEscape(id), Reason: "Java Edition 専用。Fabric JAR は Bridge で静的解析できます"}, Description: p.Body, Screenshots: []string{}, Files: []File{}}
	for _, g := range p.Gallery {
		d.Screenshots = append(d.Screenshots, g.URL)
	}
	for _, version := range versions {
		for _, f := range version.Files {
			deps := []string{}
			for _, dep := range version.Dependencies {
				if dep.Type == "required" && dep.ProjectID != "" {
					deps = append(deps, dep.ProjectID)
				}
			}
			_, hashErr := hex.DecodeString(f.Hashes.SHA512)
			fabric := contains(version.Loaders, "fabric") && strings.EqualFold(path.Ext(f.Filename), ".jar") && strings.HasPrefix(f.URL, "https://") && len(f.Hashes.SHA512) == 128 && hashErr == nil
			reason := "Java Mod は直接導入できません"
			if fabric {
				reason = "Bridge で静的解析可能。変換・実機動作は保証されません"
			}
			d.Files = append(d.Files, File{ID: version.ID, Name: f.Filename, Version: version.Number, GameVersions: version.GameVersions, Loaders: version.Loaders, Dependencies: deps, URL: f.URL, SHA512: f.Hashes.SHA512, Size: f.Size, Installable: fabric, Reason: reason})
		}
	}
	return d, nil
}
func (m *modrinth) Categories(ctx context.Context) ([]Category, error) {
	var raw []struct {
		Name        string `json:"name"`
		ProjectType string `json:"project_type"`
	}
	if err := requestJSON(ctx, m.client, m.base, "/v2/tag/category", "", &raw); err != nil {
		return nil, err
	}
	out := []Category{}
	for _, c := range raw {
		if c.ProjectType == "mod" {
			out = append(out, Category{ID: c.Name, Name: c.Name})
		}
	}
	return out, nil
}

type curseForge struct {
	base, key string
	client    *http.Client
}

const bedrockGameID = 78022

func (c *curseForge) checkKey() error {
	if c.key == "" {
		return errors.New("CurseForge API キーが未設定です。CURSEFORGE_API_KEY を設定してください")
	}
	return nil
}

type cfMod struct {
	ID            int64  `json:"id"`
	GameID        int    `json:"gameId"`
	Name          string `json:"name"`
	Summary       string `json:"summary"`
	DownloadCount int64  `json:"downloadCount"`
	WebsiteURL    string `json:"websiteUrl"`
	Links         struct {
		WebsiteURL string `json:"websiteUrl"`
	} `json:"links"`
	DateModified         string `json:"dateModified"`
	AllowModDistribution bool   `json:"allowModDistribution"`
	IsAvailable          bool   `json:"isAvailable"`
	Logo                 struct {
		URL string `json:"url"`
	} `json:"logo"`
	Authors []struct {
		Name string `json:"name"`
	} `json:"authors"`
	Categories []struct {
		Name string `json:"name"`
	} `json:"categories"`
	Screenshots []struct {
		URL string `json:"url"`
	} `json:"screenshots"`
	LatestFiles []cfFile `json:"latestFiles"`
}
type cfFile struct {
	ID           int64    `json:"id"`
	FileName     string   `json:"fileName"`
	DisplayName  string   `json:"displayName"`
	IsAvailable  bool     `json:"isAvailable"`
	DownloadURL  string   `json:"downloadUrl"`
	FileLength   int64    `json:"fileLength"`
	GameVersions []string `json:"gameVersions"`
	Dependencies []struct {
		ModID        int64 `json:"modId"`
		RelationType int   `json:"relationType"`
	} `json:"dependencies"`
}

func (c *curseForge) Search(ctx context.Context, q SearchRequest) (SearchResult, error) {
	if err := c.checkKey(); err != nil {
		return SearchResult{}, err
	}
	v := url.Values{}
	v.Set("gameId", strconv.Itoa(bedrockGameID))
	v.Set("pageSize", strconv.Itoa(q.PageSize))
	v.Set("index", strconv.Itoa((q.Page-1)*q.PageSize))
	v.Set("sortOrder", "desc")
	sort := map[string]string{"popular": "2", "downloads": "6", "updated": "3", "newest": "10"}[q.Sort]
	if sort == "" {
		sort = "2"
	}
	v.Set("sortField", sort)
	if q.Query != "" {
		v.Set("searchFilter", q.Query)
	}
	if q.Version != "" {
		v.Set("gameVersion", q.Version)
	}
	if q.Category != "" {
		if _, err := strconv.ParseInt(q.Category, 10, 64); err != nil {
			return SearchResult{}, errors.New("invalid CurseForge category")
		}
		v.Set("categoryId", q.Category)
	}
	var raw struct {
		Data       []cfMod `json:"data"`
		Pagination struct {
			TotalCount int `json:"totalCount"`
		} `json:"pagination"`
	}
	if err := requestJSON(ctx, c.client, c.base, "/v1/mods/search?"+v.Encode(), c.key, &raw); err != nil {
		return SearchResult{}, err
	}
	result := SearchResult{Items: []Item{}, Total: raw.Pagination.TotalCount, Page: q.Page, PageSize: q.PageSize}
	for _, mod := range raw.Data {
		if mod.GameID != bedrockGameID {
			continue
		}
		item := cfItem(mod)
		if q.Loader != "" && q.Loader != "bedrock" {
			continue
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}
func cfItem(m cfMod) Item {
	website := m.Links.WebsiteURL
	if website == "" {
		website = m.WebsiteURL
	}
	if u, err := url.Parse(website); err != nil || u.Scheme != "https" || (u.Hostname() != "www.curseforge.com" && u.Hostname() != "curseforge.com") {
		website = "https://www.curseforge.com/minecraft-bedrock/addons"
	}
	item := Item{ID: strconv.FormatInt(m.ID, 10), Source: "curseforge", Name: m.Name, Summary: m.Summary, Icon: m.Logo.URL, Downloads: m.DownloadCount, Updated: m.DateModified, URL: website, Kind: "bedrock-addon", Reason: "ファイルと対象インスタンスの互換性を詳細で確認してください", Categories: []string{}, Versions: []string{}}
	if len(m.Authors) > 0 {
		item.Author = m.Authors[0].Name
	}
	for _, cat := range m.Categories {
		item.Categories = append(item.Categories, cat.Name)
	}
	seen := map[string]bool{}
	for _, file := range m.LatestFiles {
		for _, v := range file.GameVersions {
			if !seen[v] {
				item.Versions = append(item.Versions, v)
				seen[v] = true
			}
		}
		if m.AllowModDistribution && m.IsAvailable && cfInstallable(file) {
			item.Installable = true
		}
	}
	if !m.AllowModDistribution {
		item.Reason = "配布不可。公式ページで確認してください"
	}
	return item
}
func cfInstallable(f cfFile) bool {
	ext := strings.ToLower(path.Ext(f.FileName))
	return f.IsAvailable && strings.HasPrefix(f.DownloadURL, "https://") && (ext == ".mcaddon" || ext == ".mcpack" || ext == ".mcworld") && f.FileName != "" && len(f.FileName) <= 180 && !strings.ContainsAny(f.FileName, "\\/:*?\"<>|") && len(f.GameVersions) > 0
}
func (c *curseForge) Detail(ctx context.Context, id string) (Detail, error) {
	if err := c.checkKey(); err != nil {
		return Detail{}, err
	}
	var raw struct {
		Data cfMod `json:"data"`
	}
	if err := requestJSON(ctx, c.client, c.base, "/v1/mods/"+id, c.key, &raw); err != nil {
		return Detail{}, err
	}
	if raw.Data.GameID != bedrockGameID {
		return Detail{}, errors.New("Java Edition の Mod は Bedrock に導入できません")
	}
	var desc struct {
		Data string `json:"data"`
	}
	_ = requestJSON(ctx, c.client, c.base, "/v1/mods/"+id+"/description", c.key, &desc)
	var files struct {
		Data []cfFile `json:"data"`
	}
	if err := requestJSON(ctx, c.client, c.base, "/v1/mods/"+id+"/files?pageSize=50", c.key, &files); err != nil {
		return Detail{}, err
	}
	d := Detail{Item: cfItem(raw.Data), Description: desc.Data, Screenshots: []string{}, Files: []File{}}
	for _, s := range raw.Data.Screenshots {
		d.Screenshots = append(d.Screenshots, s.URL)
	}
	for _, f := range files.Data {
		deps := []string{}
		for _, dep := range f.Dependencies {
			if dep.RelationType == 3 {
				deps = append(deps, strconv.FormatInt(dep.ModID, 10))
			}
		}
		ok := raw.Data.AllowModDistribution && raw.Data.IsAvailable && cfInstallable(f)
		reason := "対象バージョン・配布可否を確認できないため公式ページで確認してください"
		if ok {
			reason = "Bedrock アドオン。導入先と必須依存 Mod を確認してください"
		}
		d.Files = append(d.Files, File{ID: strconv.FormatInt(f.ID, 10), Name: f.FileName, Version: f.DisplayName, GameVersions: f.GameVersions, Dependencies: deps, URL: f.DownloadURL, Size: f.FileLength, Installable: ok, Reason: reason})
	}
	return d, nil
}
func (c *curseForge) Categories(ctx context.Context) ([]Category, error) {
	if err := c.checkKey(); err != nil {
		return nil, err
	}
	var raw struct {
		Data []struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			IsClass bool   `json:"isClass"`
		} `json:"data"`
	}
	if err := requestJSON(ctx, c.client, c.base, "/v1/categories?gameId=78022", c.key, &raw); err != nil {
		return nil, err
	}
	out := []Category{}
	for _, v := range raw.Data {
		if !v.IsClass {
			out = append(out, Category{ID: strconv.FormatInt(v.ID, 10), Name: v.Name})
		}
	}
	return out, nil
}
func contains(xs []string, x string) bool {
	for _, s := range xs {
		if strings.EqualFold(s, x) {
			return true
		}
	}
	return false
}

var _ Provider = (*modrinth)(nil)
var _ Provider = (*curseForge)(nil)
