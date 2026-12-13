package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAutosaveCoalescesWithinWindow(t *testing.T) {
	s, _ := newStore(t)
	s.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)

	v1, err := s.Autosave("a.fg", sample("Fall 2026", "6.0"))
	if err != nil || v1.Reason != ReasonAutosave {
		t.Fatalf("first autosave: %v %+v", err, v1)
	}
	v2, _ := s.Autosave("a.fg", sample("Fall 2026", "7.0"))
	if v2.ID != v1.ID {
		t.Errorf("second autosave made a new version %s", v2.ID)
	}
	if v2.Changes == nil || v2.Changes.Grades != 1 {
		t.Errorf("changes should be relative to the upload: %+v", v2.Changes)
	}
	vs, _ := s.Versions("a.fg")
	if len(vs) != 2 || !vs[0].Current {
		t.Fatalf("versions: %+v", vs)
	}
	if b, _ := os.ReadFile(filepath.Join(s.vdir("a.fg"), vs[0].ID+".fg")); string(b) != string(sample("Fall 2026", "7.0").Encode()) {
		t.Error("version content not updated")
	}

	// A manual save ends the run: the next autosave starts a new entry.
	s.Save("a.fg", sample("Fall 2026", "8.0"))
	v3, _ := s.Autosave("a.fg", sample("Fall 2026", "9.0"))
	if v3.ID == v1.ID {
		t.Error("autosave after manual save reused the old entry")
	}
	if vs, _ := s.Versions("a.fg"); len(vs) != 4 {
		t.Errorf("expected upload, autosave, save, autosave; got %d", len(vs))
	}
}

func TestAutosaveStartsNewEntryAfterWindow(t *testing.T) {
	s, _ := newStore(t)
	s.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)
	v1, _ := s.Autosave("a.fg", sample("Fall 2026", "6.0"))

	// Pretend that autosave entry was created long ago.
	old := time.Now().Add(-AutosaveWindow - time.Minute).UTC().Format(idLayout)
	dir := s.vdir("a.fg")
	os.Rename(filepath.Join(dir, v1.ID+".fg"), filepath.Join(dir, old+".fg"))
	b, _ := os.ReadFile(filepath.Join(dir, v1.ID+".json"))
	os.Remove(filepath.Join(dir, v1.ID+".json"))
	os.WriteFile(filepath.Join(dir, old+".json"), []byte(string(b[:0])+replaceID(string(b), v1.ID, old)), 0o644)

	v2, _ := s.Autosave("a.fg", sample("Fall 2026", "7.0"))
	if v2.ID == old {
		t.Error("autosave reused an entry older than the window")
	}
}

func replaceID(s, from, to string) string {
	for i := 0; i+len(from) <= len(s); i++ {
		if s[i:i+len(from)] == from {
			return s[:i] + to + s[i+len(from):]
		}
	}
	return s
}
