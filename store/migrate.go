package store

import (
	"os"
	"path/filepath"
)

// Migrate moves data an earlier build kept in oldDir (files edited in place,
// with history in oldDir/.fmark) into newDir, so nothing recorded is lost:
// each tracked file is copied as the working copy and the history folder is
// moved. Files in oldDir itself are left as they are. It does nothing when
// oldDir has no history or newDir already has its own.
func Migrate(oldDir, newDir string) (moved []string, err error) {
	oldMeta := filepath.Join(oldDir, ".fmark")
	newMeta := filepath.Join(newDir, ".fmark")
	if _, err := os.Stat(oldMeta); err != nil {
		return nil, nil
	}
	if _, err := os.Stat(newMeta); err == nil {
		return nil, nil
	}
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		return nil, err
	}
	dirs, _ := os.ReadDir(filepath.Join(oldMeta, "versions"))
	for _, d := range dirs {
		name := d.Name()
		if !d.IsDir() || !ValidName(name) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(oldDir, name))
		if err != nil {
			continue // file gone; its history still moves below
		}
		if err := writeAtomic(filepath.Join(newDir, name), raw); err != nil {
			return moved, err
		}
		moved = append(moved, name)
	}
	return moved, os.Rename(oldMeta, newMeta)
}
