package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Settings for handing a file over to a Google Form. The form needs a
// signed-in Google account and only accepts files through Google's own
// upload widget, so the app cannot submit it; it saves the file where the
// user can pick it up and opens the form with the teacher name filled in.
type Settings struct {
	TeacherName string `json:"teacherName"`
	FormURL     string `json:"formUrl"`
	NameEntry   string `json:"nameEntry"` // e.g. "123456789", the id of the form's name question
}

type settingsFile struct {
	path string
	mu   sync.Mutex
}

func (s *settingsFile) Load() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	var v Settings
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &v)
	}
	return v
}

func (s *settingsFile) Save(v Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// downloadsDir is the user's Downloads folder, created if missing.
func downloadsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Downloads")
	return dir, os.MkdirAll(dir, 0o755)
}

// saveCopy writes content into dir as name, reusing an identical file of
// that name and otherwise picking "name (2).fg", "name (3).fg", …
func saveCopy(dir, name string, content []byte) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		candidate := name
		if i > 1 {
			candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		path := filepath.Join(dir, candidate)
		existing, err := os.ReadFile(path)
		if err == nil {
			if bytes.Equal(existing, content) {
				return path, nil
			}
			continue
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) {
			continue
		} else if err != nil {
			return "", err
		}
		_, werr := f.Write(content)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			os.Remove(path)
			return "", werr
		}
		return path, nil
	}
	return "", fmt.Errorf("không tìm được tên trống cho %s trong %s", name, dir)
}

// revealFile shows a file selected in Finder / Explorer, so it can be
// dragged straight into the form's upload box.
func revealFile(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", "-R", path).Start()
	case "windows":
		return exec.Command("explorer", "/select,"+path).Start()
	default:
		return openURL(filepath.Dir(path))
	}
}
