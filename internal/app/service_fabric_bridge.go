package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/fabricbridge"
	"github.com/liteldev/LeviLauncher/internal/mcservice"
	"github.com/liteldev/LeviLauncher/internal/mods"
	"github.com/liteldev/LeviLauncher/internal/versions"
)

type BridgeBuild struct {
	ID          string `json:"id"`
	ModName     string `json:"modName"`
	PackagePath string `json:"packagePath"`
	SourceDir   string `json:"sourceDir"`
	Log         string `json:"log"`
	Error       string `json:"error,omitempty"`
}
type BridgeTarget struct {
	GameVersion       string `json:"gameVersion"`
	PackageType       string `json:"packageType"`
	LeviLaminaVersion string `json:"leviLaminaVersion"`
	Supported         bool   `json:"supported"`
	Reason            string `json:"reason"`
}
type FabricBridgeService struct {
	mu        sync.Mutex
	builds    map[string]BridgeBuild
	llVersion func(string) (string, error)
}

func NewFabricBridgeService() *FabricBridgeService {
	return &FabricBridgeService{builds: map[string]BridgeBuild{}, llVersion: func(instance string) (string, error) {
		state := mcservice.GetPackageInstallState(context.Background(), instance, "github.com/LiteLDev/LeviLamina")
		if state.Error != "" {
			return "", errors.New(state.Error)
		}
		if !state.Installed {
			return "", errors.New("LeviLamina クライアントが導入されていません")
		}
		if strings.Contains(strings.ToLower(state.PackageRef), "#server") {
			return "", errors.New("サーバー版 LeviLamina は使用できません")
		}
		return state.InstalledVersion, nil
	}}
}
func (s *FabricBridgeService) AnalyzeJar(path string) (fabricbridge.Plan, error) {
	return fabricbridge.Prepare(path)
}
func (s *FabricBridgeService) InspectJar(path string) (fabricbridge.Report, error) {
	r, err := fabricbridge.Analyze(path)
	if err != nil {
		return fabricbridge.Report{Status: "判定不能", Reasons: []string{err.Error()}}, nil
	}
	return r, nil
}
func (s *FabricBridgeService) PreviewJar(path string, manual []fabricbridge.Feature) (fabricbridge.Plan, error) {
	if len(manual) > 0 {
		return fabricbridge.PrepareManual(path, manual)
	}
	return fabricbridge.Prepare(path)
}
func (s *FabricBridgeService) Build(path, digest string, manual []fabricbridge.Feature) BridgeBuild {
	r, err := s.build(path, digest, manual)
	if err != nil {
		r.Error = err.Error()
	}
	return r
}
func (s *FabricBridgeService) build(path, digest string, manual []fabricbridge.Feature) (BridgeBuild, error) {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return BridgeBuild{}, errors.New("Windows x64 でのみ DLL をビルドできます")
	}
	for _, tool := range []string{"xmake", "clang-cl"} {
		if _, e := exec.LookPath(tool); e != nil {
			return BridgeBuild{}, fmt.Errorf("%s が PATH にありません。LLVM 22、xmake 3.0.9、Visual Studio 2022 C++ Build Tools が必要です", tool)
		}
	}
	p, e := s.PreviewJar(path, manual)
	if e != nil {
		return BridgeBuild{}, e
	}
	if !strings.EqualFold(p.SHA256, digest) {
		return BridgeBuild{}, errors.New("プレビュー後に JAR が変更されました。再解析してください")
	}
	cache, e := os.UserCacheDir()
	if e != nil {
		return BridgeBuild{}, e
	}
	var token [12]byte
	if _, e = rand.Read(token[:]); e != nil {
		return BridgeBuild{}, e
	}
	id := hex.EncodeToString(token[:])
	dir := filepath.Join(cache, "KabeLauncher", "FabricBridge", id)
	if e = fabricbridge.Generate(p, dir); e != nil {
		return BridgeBuild{}, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	var log strings.Builder
	for _, args := range [][]string{{"f", "-p", "windows", "-a", "x64", "-m", "release", "-y", "-vD"}, {"-y", "-vD"}} {
		cmd := exec.CommandContext(ctx, "xmake", args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		if len(b) > 512<<10 {
			b = b[len(b)-(512<<10):]
		}
		log.Write(b)
		if err != nil {
			return BridgeBuild{ID: id, ModName: p.ModName, SourceDir: dir, Log: log.String()}, fmt.Errorf("DLL ビルド失敗: %w", err)
		}
	}
	pkg, e := fabricbridge.Package(dir)
	if e != nil {
		return BridgeBuild{ID: id, SourceDir: dir, Log: log.String()}, e
	}
	result := BridgeBuild{ID: id, ModName: p.ModName, PackagePath: pkg, SourceDir: dir, Log: log.String()}
	s.mu.Lock()
	s.builds[id] = result
	s.mu.Unlock()
	return result, nil
}
func (s *FabricBridgeService) Install(instance, id string, overwrite bool) error {
	s.mu.Lock()
	b, ok := s.builds[id]
	s.mu.Unlock()
	if !ok {
		return errors.New("この起動セッションのビルド成果物がありません")
	}
	target := s.CheckTarget(instance)
	if !target.Supported {
		return errors.New(target.Reason)
	}
	data, e := os.ReadFile(b.PackagePath)
	if e != nil {
		return e
	}
	if code := mods.ImportZipToMods(instance, data, overwrite); code != "" {
		return fmt.Errorf("導入失敗: %s", code)
	}
	return nil
}
func (s *FabricBridgeService) CheckTarget(instance string) BridgeTarget {
	var result BridgeTarget
	root, err := apppath.InstancesDir()
	if err != nil || instance == "" || instance == "." || instance == ".." || strings.ContainsAny(instance, `/\:`) {
		result.Reason = "インスタンス名が不正です"
		return result
	}
	meta := mcservice.GetVersionMeta(instance)
	result.GameVersion = meta.GameVersion
	result.PackageType = versions.DetectPackageType(filepath.Join(root, instance), meta)
	if !fabricbridge.Supports(result.GameVersion, result.PackageType) {
		result.Reason = "Minecraft 1.26.60.5 GDK のインスタンスのみ導入できます"
		return result
	}
	result.LeviLaminaVersion, err = s.llVersion(instance)
	if err != nil || result.LeviLaminaVersion != fabricbridge.TargetLeviLamina {
		result.Reason = fmt.Sprintf("LeviLamina %s クライアントが必要です: 検出値 %q (%v)", fabricbridge.TargetLeviLamina, result.LeviLaminaVersion, err)
		return result
	}
	result.Supported = true
	return result
}
func (s *FabricBridgeService) Disable(instance, modName string) error {
	if !strings.HasPrefix(modName, "KabeBridge_") {
		return errors.New("Bridge Mod 名が不正です")
	}
	if code := mods.DisableMod(instance, modName); code != "" {
		return errors.New(code)
	}
	return nil
}
func (s *FabricBridgeService) Delete(instance, modName string) error {
	if !strings.HasPrefix(modName, "KabeBridge_") {
		return errors.New("Bridge Mod 名が不正です")
	}
	if code := mcservice.DeleteMod(context.Background(), instance, modName); code != "" {
		return errors.New(code)
	}
	return nil
}
