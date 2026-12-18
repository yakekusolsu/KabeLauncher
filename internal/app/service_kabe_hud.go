package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/liteldev/LeviLauncher/internal/kabehud"
	"github.com/liteldev/LeviLauncher/internal/mcservice"
	"github.com/liteldev/LeviLauncher/internal/mods"
	"github.com/liteldev/LeviLauncher/internal/versions"
)

type kabeHUDStatus struct {
	Settings  kabehud.Settings `json:"settings"`
	Available bool             `json:"available"`
	ErrorCode string           `json:"errorCode,omitempty"`
}

// Find only an installed, enabled KabeJavaUI mod in the selected instance.
func kabeHUDModDir(instance string) (string, string) {
	instance = strings.TrimSpace(instance)
	if instance == "" || instance == "." || instance == ".." || strings.ContainsAny(instance, "/\\:") {
		return "", "ERR_KABE_HUD_INVALID"
	}
	var match string
	for _, m := range mods.GetMods(instance) {
		if m.Name != "KabeJavaUI" || !strings.EqualFold(m.Entry, "KabeJavaUI.dll") || m.Type != "native" {
			continue
		}
		if match != "" {
			return "", "ERR_KABE_HUD_INVALID"
		}
		dir, ok := mods.ModDir(instance, m.Folder)
		if !ok {
			return "", "ERR_KABE_HUD_INVALID"
		}
		match = dir
	}
	if match == "" {
		return "", "ERR_KABE_HUD_NOT_INSTALLED"
	}
	info, err := os.Lstat(filepath.Join(match, "manifest.json"))
	if err != nil || !info.Mode().IsRegular() {
		return "", "ERR_KABE_HUD_DISABLED"
	}
	meta := mcservice.GetVersionMeta(instance)
	if !kabehud.Supports(meta.GameVersion, versions.DetectPackageType(filepath.Dir(filepath.Dir(match)), meta)) {
		return "", "ERR_KABE_HUD_UNSUPPORTED_VERSION"
	}
	return match, ""
}

func kabeHUDError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, kabehud.ErrInvalid):
		return "ERR_KABE_HUD_INVALID"
	case errors.Is(err, kabehud.ErrPack):
		return "ERR_KABE_HUD_PACK"
	default:
		return "ERR_KABE_HUD_FILE"
	}
}

// GetKabeHUDSettings reads the installed mod's current display settings.
func (s *ContentService) GetKabeHUDSettings(instance string) string {
	result := kabeHUDStatus{Settings: kabehud.Default()}
	dir, code := kabeHUDModDir(instance)
	if code == "" {
		settings, err := kabehud.Load(dir)
		code = kabeHUDError(err)
		if err == nil {
			result.Settings = settings
		}
	}
	result.Available = code == ""
	result.ErrorCode = code
	data, _ := json.Marshal(result)
	return string(data)
}

// SetKabeHUDSettings applies settings to the selected installed mod.
func (s *ContentService) SetKabeHUDSettings(instance, settingsJSON string) string {
	settings, err := kabehud.Parse([]byte(settingsJSON))
	if err != nil {
		return kabeHUDError(err)
	}
	dir, code := kabeHUDModDir(instance)
	if code != "" {
		return code
	}
	return kabeHUDError(kabehud.Apply(dir, settings))
}
