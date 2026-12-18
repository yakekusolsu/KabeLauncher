package kabehud

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// PrepareUpdate carries an installed HUD's choices and backup history into a
// staged replacement. The caller replaces the original only after this succeeds.
func PrepareUpdate(installed, staged string) error {
	settings, err := Load(installed)
	if err != nil {
		return err
	}
	if err := Apply(staged, settings); err != nil {
		return err
	}
	for _, rel := range []string{"config", "data"} {
		if err := copyStoredFiles(installed, staged, rel); err != nil {
			return err
		}
	}
	return nil
}

func copyStoredFiles(installed, staged, rel string) error {
	source, err := safePath(installed, rel)
	if err != nil {
		return err
	}
	info, err := os.Lstat(source)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return ErrPack
	}
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return ErrPack
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return ErrPack
		}
		rel, err := filepath.Rel(installed, path)
		if err != nil {
			return err
		}
		if rel == filepath.Join("config", "kabe-java-ui.json") {
			return nil
		}
		destination, err := safePath(staged, rel)
		if err != nil {
			return err
		}
		data, ok, err := readOptional(path)
		if err != nil || !ok {
			return ErrPack
		}
		if _, exists, err := readOptional(destination); err != nil {
			return err
		} else if exists {
			return ErrPack
		}
		return atomicWrite(destination, data)
	})
}
