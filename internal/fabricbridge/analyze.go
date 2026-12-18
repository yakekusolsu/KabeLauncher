// Package fabricbridge reads Fabric archives without executing their contents.
package fabricbridge

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

const MaxArchiveSize = 64 << 20
const maxEntrySize = 8 << 20
const maxTotalSize = 128 << 20
const maxEntries = 4096

var safeID = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)

type Manifest struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Version     string                     `json:"version"`
	License     json.RawMessage            `json:"license"`
	Environment string                     `json:"environment"`
	Depends     map[string]json.RawMessage `json:"depends"`
	Entrypoints map[string]json.RawMessage `json:"entrypoints"`
	Mixins      []json.RawMessage          `json:"mixins"`
}

type Report struct {
	Manifest      Manifest     `json:"manifest"`
	License       []string     `json:"license"`
	Minecraft     string       `json:"minecraft"`
	FabricLoader  string       `json:"fabricLoader"`
	Dependencies  []string     `json:"dependencies"`
	Entrypoints   []string     `json:"entrypoints"`
	Mixins        []string     `json:"mixins"`
	Assets        []string     `json:"assets"`
	Classes       int          `json:"classes"`
	APIReferences []string     `json:"apiReferences"`
	Reflection    bool         `json:"reflection"`
	ClientOnly    bool         `json:"clientOnly"`
	Status        string       `json:"status"`
	Reasons       []string     `json:"reasons"`
	Features      []Feature    `json:"features"`
	Unsupported   []string     `json:"unsupported"`
	Declaration   *Declaration `json:"declaration,omitempty"`
}

// Analyze opens a bounded JAR. All reads are streamed with limits; no entries are extracted.
func Analyze(file string) (Report, error) {
	var out Report
	st, err := os.Stat(file)
	if err != nil {
		return out, err
	}
	if st.Size() > MaxArchiveSize {
		return out, errors.New("JAR が 64 MiB を超えています")
	}
	z, err := zip.OpenReader(file)
	if err != nil {
		return out, err
	}
	defer z.Close()
	if len(z.File) > maxEntries {
		return out, errors.New("JAR の項目数が上限を超えています")
	}
	seen := map[string]bool{}
	var total uint64
	var manifest, decl []byte
	refs := map[string]bool{}
	for _, f := range z.File {
		name := f.Name
		for _, c := range name {
			if c < 32 || c == 127 {
				return out, fmt.Errorf("制御文字を含む JAR パス: %q", name)
			}
		}
		if name == "" || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, ":") || path.Clean(name) != strings.TrimSuffix(name, "/") || strings.HasPrefix(name, "../") || name == ".." {
			return out, fmt.Errorf("危険な JAR パス: %q", name)
		}
		if seen[name] {
			return out, fmt.Errorf("重複した JAR パス: %q", name)
		}
		seen[name] = true
		if f.Mode()&os.ModeSymlink != 0 {
			return out, fmt.Errorf("シンボリックリンクは不可: %q", name)
		}
		if f.UncompressedSize64 > maxEntrySize {
			return out, fmt.Errorf("JAR 項目が大きすぎます: %q", name)
		}
		total += f.UncompressedSize64
		if total > maxTotalSize {
			return out, errors.New("JAR の展開サイズが上限を超えています")
		}
		if f.UncompressedSize64 > 1<<20 && f.CompressedSize64 > 0 && f.UncompressedSize64/f.CompressedSize64 > 100 {
			return out, fmt.Errorf("圧縮率が異常です: %q", name)
		}
		if strings.HasSuffix(name, "/") {
			continue
		}
		if strings.HasSuffix(strings.ToLower(name), ".jar") && len(out.Unsupported) < 24 {
			out.Unsupported = append(out.Unsupported, "入れ子 JAR は未解析: "+name)
		}
		switch {
		case name == "fabric.mod.json", name == "kabe.bridge.json":
			b, e := readBounded(f)
			if e != nil {
				return out, e
			}
			if name == "fabric.mod.json" {
				manifest = b
			} else {
				decl = b
			}
		case strings.HasSuffix(name, ".class"):
			out.Classes++
			b, e := readBounded(f)
			if e != nil {
				return out, e
			}
			scanClass(b, refs)
		case strings.HasPrefix(name, "assets/"):
			if len(out.Assets) < 200 {
				out.Assets = append(out.Assets, name)
			}
		default:
			// Verify actual decompressed size even for entries we do not interpret.
			r, e := f.Open()
			if e != nil {
				return out, e
			}
			n, e := io.Copy(io.Discard, io.LimitReader(r, maxEntrySize+1))
			r.Close()
			if e != nil || n > maxEntrySize || uint64(n) != f.UncompressedSize64 {
				return out, fmt.Errorf("JAR 項目サイズが不正: %q", name)
			}
		}
	}
	if len(manifest) == 0 {
		return out, errors.New("fabric.mod.json がありません")
	}
	if err := json.Unmarshal(manifest, &out.Manifest); err != nil {
		return out, fmt.Errorf("fabric.mod.json: %w", err)
	}
	if !safeID.MatchString(out.Manifest.ID) || out.Manifest.Version == "" {
		return out, errors.New("Mod ID またはバージョンが不正です")
	}
	_ = json.Unmarshal(out.Manifest.License, &out.License)
	if len(out.License) == 0 {
		var license string
		if json.Unmarshal(out.Manifest.License, &license) == nil && license != "" {
			out.License = []string{license}
		}
	}
	out.Minecraft = stringValue(out.Manifest.Depends["minecraft"])
	out.FabricLoader = stringValue(out.Manifest.Depends["fabricloader"])
	for k := range out.Manifest.Depends {
		if k != "minecraft" && k != "fabricloader" && k != "java" {
			out.Dependencies = append(out.Dependencies, k)
		}
	}
	sort.Strings(out.Dependencies)
	for k, raw := range out.Manifest.Entrypoints {
		var entries []json.RawMessage
		if json.Unmarshal(raw, &entries) != nil {
			out.Entrypoints = append(out.Entrypoints, k+": "+stringValue(raw))
			continue
		}
		for _, entry := range entries {
			var value string
			if json.Unmarshal(entry, &value) != nil {
				var object struct {
					Value string `json:"value"`
				}
				if json.Unmarshal(entry, &object) == nil {
					value = object.Value
				}
			}
			if value == "" {
				value = "(不明なエントリ形式)"
			}
			out.Entrypoints = append(out.Entrypoints, k+": "+value)
		}
	}
	sort.Strings(out.Entrypoints)
	for _, raw := range out.Manifest.Mixins {
		out.Mixins = append(out.Mixins, stringValue(raw))
	}
	out.ClientOnly = out.Manifest.Environment == "client"
	if _, ok := out.Manifest.Entrypoints["client"]; ok {
		out.ClientOnly = true
	}
	for k := range refs {
		out.APIReferences = append(out.APIReferences, k)
	}
	sort.Strings(out.APIReferences)
	for _, r := range out.APIReferences {
		if strings.Contains(r, "java/lang/reflect") || strings.Contains(r, "java/lang/invoke/MethodHandle") {
			out.Reflection = true
		}
	}
	if len(decl) > 0 {
		var d Declaration
		if e := json.Unmarshal(decl, &d); e != nil {
			return out, fmt.Errorf("kabe.bridge.json: %w", e)
		}
		if e := d.Validate(out.Manifest.ID); e != nil {
			return out, e
		}
		out.Declaration = &d
		out.Features = d.Features
	}
	classify(&out)
	return out, nil
}

func readBounded(f *zip.File) ([]byte, error) {
	r, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, maxEntrySize+1))
	if e != nil {
		return nil, e
	}
	if len(b) > maxEntrySize || uint64(len(b)) != f.UncompressedSize64 {
		return nil, fmt.Errorf("JAR 項目サイズが不正: %q", f.Name)
	}
	return b, nil
}
func stringValue(b json.RawMessage) string {
	var s string
	if json.Unmarshal(b, &s) == nil {
		return s
	}
	return string(b)
}

// scanClass follows constant-pool Class references, not arbitrary UTF8 strings.
// Invalid classes yield no API claims.
func scanClass(b []byte, refs map[string]bool) {
	if len(b) < 10 || binary.BigEndian.Uint32(b) != 0xcafebabe {
		return
	}
	n := int(binary.BigEndian.Uint16(b[8:]))
	p := 10
	utf8 := make([]string, n)
	classes := make([]uint16, 0)
	for i := 1; i < n && p < len(b); i++ {
		tag := b[p]
		p++
		switch tag {
		case 1:
			if p+2 > len(b) {
				return
			}
			size := int(binary.BigEndian.Uint16(b[p:]))
			p += 2
			if p+size > len(b) {
				return
			}
			s := string(b[p : p+size])
			p += size
			utf8[i] = s
		case 3, 4, 9, 10, 11, 12, 17, 18:
			p += 4
		case 5, 6:
			p += 8
			i++
		case 7:
			if p+2 > len(b) {
				return
			}
			classes = append(classes, binary.BigEndian.Uint16(b[p:]))
			p += 2
		case 8, 16, 19, 20:
			p += 2
		case 15:
			p += 3
		default:
			return
		}
		if p > len(b) {
			return
		}
	}
	for _, idx := range classes {
		if int(idx) >= len(utf8) {
			return
		}
		s := utf8[idx]
		if len(s) > 0 && len(s) < 256 && (strings.HasPrefix(s, "net/fabricmc/") || strings.HasPrefix(s, "net/minecraft/") || strings.HasPrefix(s, "java/lang/reflect/") || strings.HasPrefix(s, "java/lang/invoke/MethodHandle")) {
			refs[s] = true
		}
		if s == "java/lang/Class" || s == "java/lang/ClassLoader" {
			for _, u := range utf8 {
				if u == "forName" || u == "loadClass" || strings.HasPrefix(u, "getDeclared") {
					refs["java/lang/reflect/dynamic"] = true
					break
				}
			}
		}
	}
}

func classify(r *Report) {
	r.Status = "判定不能"
	if len(r.Mixins) > 0 {
		r.Unsupported = append(r.Unsupported, "Mixin: "+strings.Join(r.Mixins, ", "))
	}
	if r.Reflection {
		r.Unsupported = append(r.Unsupported, "リフレクション / MethodHandle")
	}
	for _, ref := range r.APIReferences {
		if strings.HasPrefix(ref, "net/fabricmc/") || strings.HasPrefix(ref, "net/minecraft/") {
			if len(r.Unsupported) < 24 {
				r.Unsupported = append(r.Unsupported, "Java API: "+ref)
			}
		}
	}
	if len(r.Dependencies) > 0 {
		r.Reasons = append(r.Reasons, "依存 Mod の充足は別途確認が必要: "+strings.Join(r.Dependencies, ", "))
	}
	allowed := map[string]bool{"MIT": true, "Apache-2.0": true, "BSD-2-Clause": true, "BSD-3-Clause": true, "CC0-1.0": true, "GPL-3.0-only": true, "GPL-3.0-or-later": true}
	if len(r.License) != 1 || !allowed[r.License[0]] {
		r.Status = "非対応"
		r.Reasons = append(r.Reasons, "ライセンスの再配布条件をこの限定的な経路では確認できません")
		return
	}
	if r.Declaration == nil {
		r.Status = "手動移植が必要"
		r.Reasons = append(r.Reasons, "静的解析だけでは HUD の動作を確定できません。kabe.bridge.json に対応機能を宣言してください")
		return
	}
	if len(r.Unsupported) > 0 || len(r.Dependencies) > 0 {
		r.Status = "一部移植対応"
		r.Reasons = append(r.Reasons, "宣言済み HUD のみ生成可能。元の Java コードとリソースは移植しません")
		return
	}
	r.Status = "自動移植対応"
	r.Reasons = append(r.Reasons, "明示された HUD 宣言から限定された C++ テンプレートを生成可能")
}
