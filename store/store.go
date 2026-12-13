// Package store keeps the app's own copies of uploaded .fg files together
// with a version history for each of them.
//
// Layout inside the store directory:
//
//	<name>.fg                               the working copy
//	.fmark/versions/<name>/<id>.fg|.json    every recorded version and its metadata
//	.fmark/trash/<stamp>_<name>[.versions]  deleted files with their history
package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"fmark/fg"
)

var (
	ErrNotFound    = errors.New("không tìm thấy")
	ErrExists      = errors.New("tệp đã tồn tại")
	ErrInvalidName = errors.New(`tên tệp không hợp lệ: phải có đuôi .fg và không chứa / \ < > : " | ? *`)
)

// InvalidFileError means the content is not a readable .fg document.
type InvalidFileError struct{ Err error }

func (e InvalidFileError) Error() string { return "tệp không đọc được: " + e.Err.Error() }
func (e InvalidFileError) Unwrap() error { return e.Err }

// Reasons recorded with a version; the UI turns them into text.
const (
	ReasonInitial   = "initial"   // first time the tool saw the file
	ReasonOriginal  = "original"  // imported from an old <name>.bak
	ReasonExternal  = "external"  // file changed outside the tool
	ReasonUntracked = "untracked" // saved by an earlier build, before history existed
	ReasonUpload    = "upload"
	ReasonReplace   = "replace" // uploaded over an existing file
	ReasonSave      = "save"
	ReasonRestore   = "restore"
	ReasonManual    = "manual" // checkpoint requested by the user
	ReasonAutosave  = "autosave"
)

type Summary struct {
	Semester string `json:"semester"`
	Login    string `json:"login"`
	Classes  int    `json:"classes"`
	Students int    `json:"students"`
}

func summarize(f *fg.File) Summary {
	s := Summary{Semester: f.Semester, Login: f.Login, Classes: len(f.Classes)}
	for _, c := range f.Classes {
		s.Students += len(c.Students)
	}
	return s
}

type FileInfo struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	Summary
	Versions int    `json:"versions"`
	Error    string `json:"error,omitempty"`
}

type Version struct {
	ID      string      `json:"id"`
	Time    int64       `json:"time"` // unix ms
	Reason  string      `json:"reason"`
	From    string      `json:"from,omitempty"` // restored version id
	Size    int64       `json:"size"`
	Hash    string      `json:"hash"`
	Changes *fg.Changes `json:"changes,omitempty"`
	Summary
	Current bool `json:"current"` // set when listing
}

type Store struct {
	dir   string
	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	size, mod int64
	sum       Summary
	err       string
}

func Open(dir string) (*Store, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s không phải thư mục", dir)
	}
	return &Store{dir: dir, cache: map[string]cached{}}, nil
}

var idPattern = regexp.MustCompile(`^\d{8}T\d{6}\.\d{9}$`)

const idLayout = "20060102T150405.000000000"

func ValidName(name string) bool {
	// Characters and endings Windows does not allow, so files move freely between machines.
	if name == "" || len(name) > 200 || name != filepath.Base(name) || strings.HasPrefix(name, ".") ||
		strings.ContainsAny(name, `/\<>:"|?*`) || strings.TrimRight(name, ". ") != name ||
		!strings.EqualFold(filepath.Ext(name), ".fg") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func (s *Store) path(name string) string { return filepath.Join(s.dir, name) }
func (s *Store) vdir(name string) string { return filepath.Join(s.dir, ".fmark", "versions", name) }

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (s *Store) readCurrent(name string) ([]byte, error) {
	if !ValidName(name) {
		return nil, ErrInvalidName
	}
	b, err := os.ReadFile(s.path(name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("tệp %s: %w", name, ErrNotFound)
	}
	return b, err
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// ---------- files ----------

func (s *Store) List() ([]FileInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	out := []FileInfo{}
	for _, e := range entries {
		if e.IsDir() || !ValidName(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		name := e.Name()
		fi := FileInfo{Name: name, Size: info.Size(), Modified: info.ModTime().UnixMilli()}

		c, ok := s.cache[name]
		if !ok || c.size != fi.Size || c.mod != fi.Modified {
			c = cached{size: fi.Size, mod: fi.Modified}
			if raw, err := os.ReadFile(s.path(name)); err != nil {
				c.err = err.Error()
			} else if f, err := fg.Decode(raw); err != nil {
				c.err = err.Error()
			} else {
				c.sum = summarize(f)
			}
			s.cache[name] = c
		}
		fi.Summary, fi.Error = c.sum, c.err

		versions, _ := s.versions(name)
		if len(versions) == 0 && c.err == "" {
			// Give every file a history from the moment the tool first sees it.
			if err := s.ensureBaseline(name); err == nil {
				versions, _ = s.versions(name)
			}
		}
		fi.Versions = len(versions)
		out = append(out, fi)
	}
	return out, nil
}

func (s *Store) Read(name string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readCurrent(name)
}

// Save writes edited data over an existing file.
func (s *Store) Save(name string, f *fg.File) (*Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.readCurrent(name); err != nil {
		return nil, err
	}
	return s.commit(name, f.Encode(), ReasonSave, "")
}

// Upload adds a file, or with replace a new version of an existing one.
// Plain XML is accepted and stored in the hex form the grading tool expects.
func (s *Store) Upload(name string, raw []byte, replace bool) (*Version, error) {
	if !ValidName(name) {
		return nil, ErrInvalidName
	}
	f, err := fg.Decode(raw)
	if err != nil {
		return nil, InvalidFileError{err}
	}
	content := bytes.TrimSpace(raw)
	if fg.IsPlainXML(raw) {
		content = f.Encode()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	reason := ReasonUpload
	if _, err := os.Stat(s.path(name)); err == nil {
		if !replace {
			return nil, fmt.Errorf("%s: %w", name, ErrExists)
		}
		reason = ReasonReplace
	}
	return s.commit(name, content, reason, "")
}

func (s *Store) Rename(from, to string) error {
	if !ValidName(from) || !ValidName(to) {
		return ErrInvalidName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.readCurrent(from); err != nil {
		return err
	}
	if from == to {
		return nil
	}
	// A case-only rename on a case-insensitive disk finds "to" as itself.
	if _, err := os.Stat(s.path(to)); err == nil && !strings.EqualFold(from, to) {
		return fmt.Errorf("%s: %w", to, ErrExists)
	}
	if _, err := os.Stat(s.vdir(to)); err == nil && !strings.EqualFold(from, to) {
		return fmt.Errorf("lịch sử phiên bản của %s: %w", to, ErrExists)
	}
	if err := os.Rename(s.path(from), s.path(to)); err != nil {
		return err
	}
	if _, err := os.Stat(s.vdir(from)); err == nil {
		if err := os.Rename(s.vdir(from), s.vdir(to)); err != nil {
			os.Rename(s.path(to), s.path(from))
			return err
		}
	}
	delete(s.cache, from)
	return nil
}

// Delete moves a file and its history into .fmark/trash; nothing is erased.
func (s *Store) Delete(name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.readCurrent(name); err != nil {
		return "", err
	}
	trash := filepath.Join(s.dir, ".fmark", "trash")
	if err := os.MkdirAll(trash, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(trash, time.Now().Format("20060102-150405")+"_"+name)
	if err := os.Rename(s.path(name), dest); err != nil {
		return "", err
	}
	if _, err := os.Stat(s.vdir(name)); err == nil {
		if err := os.Rename(s.vdir(name), dest+".versions"); err != nil {
			return "", err
		}
	}
	delete(s.cache, name)
	rel, _ := filepath.Rel(s.dir, dest)
	return rel, nil
}

// ---------- versions ----------

func (s *Store) Versions(name string) ([]Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.readCurrent(name)
	if err != nil {
		return nil, err
	}
	vs, err := s.versions(name)
	if err != nil {
		return nil, err
	}
	h := hashOf(cur)
	for i := range vs {
		if vs[i].Hash == h {
			vs[i].Current = true
			break
		}
	}
	return vs, nil
}

func (s *Store) VersionContent(name, id string) ([]byte, error) {
	if !ValidName(name) {
		return nil, ErrInvalidName
	}
	if !idPattern.MatchString(id) {
		return nil, fmt.Errorf("phiên bản %s: %w", id, ErrNotFound)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(filepath.Join(s.vdir(name), id+".fg"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("phiên bản %s: %w", id, ErrNotFound)
	}
	return b, err
}

func (s *Store) Restore(name, id string) (*Version, error) {
	content, err := s.VersionContent(name, id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.readCurrent(name); err != nil {
		return nil, err
	}
	return s.commit(name, content, ReasonRestore, id)
}

// Checkpoint records the current content if the history does not have it yet.
func (s *Store) Checkpoint(name string) (*Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.readCurrent(name)
	if err != nil {
		return nil, err
	}
	vs, err := s.versions(name)
	if err != nil {
		return nil, err
	}
	if len(vs) > 0 && vs[0].Hash == hashOf(cur) {
		return &vs[0], nil
	}
	var prev *fg.File
	if len(vs) > 0 {
		if b, err := os.ReadFile(filepath.Join(s.vdir(name), vs[0].ID+".fg")); err == nil {
			prev, _ = fg.Decode(b)
		}
	}
	return s.snapshot(name, cur, ReasonManual, "", prev, time.Now())
}

// versions lists recorded versions, newest first. Caller holds the lock.
func (s *Store) versions(name string) ([]Version, error) {
	matches, err := filepath.Glob(filepath.Join(s.vdir(name), "*.json"))
	if err != nil {
		return nil, err
	}
	out := []Version{}
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		var v Version
		if json.Unmarshal(b, &v) == nil && idPattern.MatchString(v.ID) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

// ensureBaseline makes sure the current content of an existing file is in
// its history before it gets overwritten. Caller holds the lock.
func (s *Store) ensureBaseline(name string) error {
	info, err := os.Stat(s.path(name))
	if err != nil {
		return err
	}
	cur, err := os.ReadFile(s.path(name))
	if err != nil {
		return err
	}
	vs, err := s.versions(name)
	if err != nil {
		return err
	}
	if len(vs) > 0 && vs[0].Hash == hashOf(cur) {
		return nil
	}

	var prev *fg.File
	reason := ReasonInitial
	if len(vs) > 0 {
		reason = ReasonExternal
		if b, err := os.ReadFile(filepath.Join(s.vdir(name), vs[0].ID+".fg")); err == nil {
			prev, _ = fg.Decode(b)
		}
	} else if bak, err := os.ReadFile(s.path(name) + ".bak"); err == nil && !bytes.Equal(bak, cur) {
		// Earlier builds kept the untouched original as <name>.bak.
		if bf, err := fg.Decode(bak); err == nil {
			// The original predates the current file, whatever the .bak's own mtime says.
			at := info.ModTime().Add(-time.Second)
			if bi, err := os.Stat(s.path(name) + ".bak"); err == nil && bi.ModTime().Before(at) {
				at = bi.ModTime()
			}
			if _, err := s.snapshot(name, bak, ReasonOriginal, "", nil, at); err != nil {
				return err
			}
			prev, reason = bf, ReasonUntracked
		}
	}
	at := info.ModTime()
	if len(vs) > 0 && at.UnixMilli() <= vs[0].Time {
		at = time.Now()
	}
	_, err = s.snapshot(name, cur, reason, "", prev, at)
	return err
}

// commit writes content as the new current file and records it as a version.
// Caller holds the lock.
func (s *Store) commit(name string, content []byte, reason, from string) (*Version, error) {
	var prev *fg.File
	if old, err := os.ReadFile(s.path(name)); err == nil {
		if err := s.ensureBaseline(name); err != nil {
			return nil, err
		}
		if bytes.Equal(old, content) {
			vs, err := s.versions(name)
			if err != nil || len(vs) == 0 {
				return nil, err
			}
			return &vs[0], nil
		}
		prev, _ = fg.Decode(old)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := writeAtomic(s.path(name), content); err != nil {
		return nil, err
	}
	return s.snapshot(name, content, reason, from, prev, time.Now())
}

func (s *Store) snapshot(name string, content []byte, reason, from string, prev *fg.File, at time.Time) (*Version, error) {
	dir := s.vdir(name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	at = at.UTC()
	id := at.Format(idLayout)
	for {
		if _, err := os.Stat(filepath.Join(dir, id+".json")); errors.Is(err, os.ErrNotExist) {
			break
		}
		at = at.Add(time.Nanosecond)
		id = at.Format(idLayout)
	}
	v := Version{ID: id, Time: at.UnixMilli(), Reason: reason, From: from, Size: int64(len(content)), Hash: hashOf(content)}
	if f, err := fg.Decode(content); err == nil {
		v.Summary = summarize(f)
		if prev != nil {
			c := fg.Diff(prev, f)
			v.Changes = &c
		}
	}
	if err := writeAtomic(filepath.Join(dir, id+".fg"), content); err != nil {
		return nil, err
	}
	meta, _ := json.MarshalIndent(v, "", "  ")
	if err := writeAtomic(filepath.Join(dir, id+".json"), meta); err != nil {
		return nil, err
	}
	return &v, nil
}
