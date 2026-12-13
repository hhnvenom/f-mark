package store

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"encoding/json"

	"fmark/fg"
)

// BackupVersion is one recorded version with its content.
type BackupVersion struct {
	Version
	Content string `json:"content"`
}

// BackupFile is a working copy together with its whole history.
type BackupFile struct {
	Name     string          `json:"name"`
	Content  string          `json:"content"`
	Versions []BackupVersion `json:"versions"`
}

// Imported reports where a backed-up file ended up.
type Imported struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Versions int    `json:"versions"` // versions added to the history
	Merged   bool   `json:"merged"`   // same content was already here: only history was added
}

type Skipped struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

type ImportResult struct {
	Imported []Imported `json:"imported"`
	Skipped  []Skipped  `json:"skipped"`
}

// Export returns every readable file with its history, for a backup.
func (s *Store) Export() ([]BackupFile, error) {
	files, err := s.List() // also gives each file a baseline version
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []BackupFile{}
	for _, f := range files {
		if f.Error != "" {
			continue
		}
		cur, err := s.readCurrent(f.Name)
		if err != nil {
			continue
		}
		vs, _ := s.versions(f.Name)
		bf := BackupFile{Name: f.Name, Content: string(cur), Versions: []BackupVersion{}}
		for _, v := range vs {
			b, err := os.ReadFile(filepath.Join(s.vdir(f.Name), v.ID+".fg"))
			if err != nil {
				continue
			}
			v.Current = false
			bf.Versions = append(bf.Versions, BackupVersion{Version: v, Content: string(b)})
		}
		out = append(out, bf)
	}
	return out, nil
}

// Import adds backed-up files without overwriting anything: a file with the
// same name and content only gains the missing history; a file with the same
// name but other content is imported under a new name.
func (s *Store) Import(files []BackupFile) ImportResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := ImportResult{Imported: []Imported{}, Skipped: []Skipped{}}
	for _, bf := range files {
		content := []byte(strings.TrimSpace(bf.Content))
		if !ValidName(bf.Name) {
			res.Skipped = append(res.Skipped, Skipped{bf.Name, ErrInvalidName.Error()})
			continue
		}
		if _, err := fg.Decode(content); err != nil {
			res.Skipped = append(res.Skipped, Skipped{bf.Name, InvalidFileError{err}.Error()})
			continue
		}
		target, merged, err := s.importTarget(bf.Name, content)
		if err != nil {
			res.Skipped = append(res.Skipped, Skipped{bf.Name, err.Error()})
			continue
		}
		if !merged {
			if err := writeAtomic(s.path(target), content); err != nil {
				res.Skipped = append(res.Skipped, Skipped{bf.Name, err.Error()})
				continue
			}
		}
		added, err := s.importVersions(target, bf.Versions)
		if err != nil {
			res.Skipped = append(res.Skipped, Skipped{bf.Name, err.Error()})
			continue
		}
		delete(s.cache, target)
		res.Imported = append(res.Imported, Imported{From: bf.Name, To: target, Versions: added, Merged: merged})
	}
	return res
}

// importTarget picks the name a backed-up file is restored under. Caller holds the lock.
func (s *Store) importTarget(name string, content []byte) (string, bool, error) {
	cur, err := os.ReadFile(s.path(name))
	if errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(s.vdir(name)); err == nil {
			// Orphaned history under this name: keep it apart.
			return s.freeName(name)
		}
		return name, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if bytes.Equal(bytes.TrimSpace(cur), content) {
		return name, true, nil
	}
	return s.freeName(name)
}

func (s *Store) freeName(name string) (string, bool, error) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	for i := 1; i < 100; i++ {
		suffix := " (khôi phục)"
		if i > 1 {
			suffix = fmt.Sprintf(" (khôi phục %d)", i)
		}
		n := base + suffix + ".fg"
		if !ValidName(n) {
			break
		}
		_, e1 := os.Stat(s.path(n))
		_, e2 := os.Stat(s.vdir(n))
		if errors.Is(e1, os.ErrNotExist) && errors.Is(e2, os.ErrNotExist) {
			return n, false, nil
		}
	}
	return "", false, fmt.Errorf("%s: %w", name, ErrExists)
}

// importVersions writes the versions the history does not have yet. Caller holds the lock.
func (s *Store) importVersions(name string, vs []BackupVersion) (int, error) {
	dir := s.vdir(name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	added := 0
	for _, bv := range vs {
		if !idPattern.MatchString(bv.ID) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, bv.ID+".json")); err == nil {
			continue
		}
		content := []byte(bv.Content)
		v := bv.Version
		v.Current = false
		v.Size = int64(len(content))
		v.Hash = hashOf(content)
		if err := writeAtomic(filepath.Join(dir, v.ID+".fg"), content); err != nil {
			return added, err
		}
		meta, _ := json.MarshalIndent(v, "", "  ")
		if err := writeAtomic(filepath.Join(dir, v.ID+".json"), meta); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
