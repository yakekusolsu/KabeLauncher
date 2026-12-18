package app

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/liteldev/LeviLauncher/internal/curseforge/client"
	cursetypes "github.com/liteldev/LeviLauncher/internal/curseforge/client/types"
)

// StartCurseForgeFileDownload retrieves official metadata before downloading.
// The downloader publishes the destination only after all supplied hashes
// and the declared length match. It stages in cache, not user Downloads.
func (a *Minecraft) StartCurseForgeFileDownload(projectID, fileID int64) string {
	if projectID <= 0 || fileID <= 0 {
		return "ERR_PKG_INVALID_IDENTIFIER"
	}
	project, err := a.curseClient.GetModsByIDs(a.ctx, &client.GetModsByIdsListRequest{ModIds: []int64{projectID}})
	if err != nil || project == nil || len(project.Data) != 1 {
		return "ERR_CURSEFORGE_METADATA"
	}
	m := project.Data[0]
	if m.GameID != 78022 || !m.AllowModDistribution || !m.IsAvailable {
		return "ERR_CURSEFORGE_DISTRIBUTION"
	}
	files, err := a.curseClient.GetModFiles(a.ctx, projectID)
	if err != nil || files == nil {
		return "ERR_CURSEFORGE_METADATA"
	}
	var selected *cursetypes.File
	for i := range files.Data {
		if int64(files.Data[i].ID) == fileID {
			selected = &files.Data[i]
			break
		}
	}
	if selected == nil || selected.ModID != int(projectID) || !selected.IsAvailable || !strings.HasPrefix(selected.DownloadURL, "https://") || len(selected.GameVersions) == 0 {
		return "ERR_CURSEFORGE_METADATA"
	}
	name := selected.FileName
	if filepath.Base(name) != name || strings.ContainsAny(name, "\\/:*?\"<>|") || name == "" || len(name) > 180 {
		return "ERR_INVALID_NAME"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mcaddon", ".mcpack", ".mcworld":
	default:
		return "ERR_UNSUPPORTED_FILE"
	}
	if selected.FileLength < 0 || selected.FileLength > 128<<20 {
		return "ERR_FILE_TOO_LARGE"
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "ERR_CACHE_DIR"
	}
	dir := filepath.Join(cache, "KabeLauncher", "Marketplace", fmt.Sprintf("%d-%d", projectID, fileID))
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "ERR_CACHE_DIR"
	}
	dest := filepath.Join(dir, name)
	verify := func(path string) error { return verifyCurseForgeFile(path, *selected) }
	if _, err = fileDownloader.StartVerified(a.ctx, selected.DownloadURL, dest, verify); err != nil {
		return err.Error()
	}
	return dest
}

func verifyCurseForgeFile(path string, file cursetypes.File) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sha := sha1.New()
	md := md5.New()
	n, err := io.Copy(io.MultiWriter(sha, md), io.LimitReader(f, 128<<20+1))
	if err != nil {
		return err
	}
	if n > 128<<20 {
		return errors.New("file exceeds 128 MiB")
	}
	if file.FileLength > 0 && n != int64(file.FileLength) {
		return errors.New("file length mismatch")
	}
	for _, h := range file.Hashes {
		var actual string
		switch h.Algo {
		case cursetypes.HashAlgoSHA1:
			actual = hex.EncodeToString(sha.Sum(nil))
		case cursetypes.HashAlgoMD5:
			actual = hex.EncodeToString(md.Sum(nil))
		default:
			continue
		}
		if !strings.EqualFold(actual, h.Value) {
			return errors.New("file hash mismatch")
		}
	}
	return nil
}

// RemoveCurseForgeTempFile only removes the staged file created for this
// marketplace download. It cannot delete an arbitrary user path.
func (a *Minecraft) RemoveCurseForgeTempFile(path string) string {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "ERR_CACHE_DIR"
	}
	root := filepath.Join(cache, "KabeLauncher", "Marketplace")
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(root, clean)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "ERR_PATH_ESCAPE"
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) != 2 || parts[1] == "" {
		return "ERR_PATH_ESCAPE"
	}
	if _, err := os.Stat(clean); os.IsNotExist(err) {
		return ""
	}
	if err = os.Remove(clean); err != nil {
		return "ERR_REMOVE_FILE"
	}
	return ""
}
