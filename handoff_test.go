package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveCopy(t *testing.T) {
	dir := t.TempDir()
	p1, err := saveCopy(dir, "a b.fg", []byte("one"))
	if err != nil || filepath.Base(p1) != "a b.fg" {
		t.Fatalf("first: %s %v", p1, err)
	}
	// Same content again: reuse the file instead of making a duplicate.
	if p, _ := saveCopy(dir, "a b.fg", []byte("one")); p != p1 {
		t.Errorf("identical copy not reused: %s", p)
	}
	// Different content: never overwrite, pick the next free name.
	p2, _ := saveCopy(dir, "a b.fg", []byte("two"))
	if filepath.Base(p2) != "a b (2).fg" {
		t.Errorf("second name: %s", p2)
	}
	if b, _ := os.ReadFile(p1); string(b) != "one" {
		t.Error("existing file overwritten")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	s := &settingsFile{path: filepath.Join(t.TempDir(), ".fmark", "settings.json")}
	if v := s.Load(); v != (Settings{}) {
		t.Errorf("empty load: %+v", v)
	}
	want := Settings{TeacherName: "Nguyễn Văn A", FormURL: "https://docs.google.com/forms/d/e/X/viewform", NameEntry: "123"}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	if got := s.Load(); got != want {
		t.Errorf("got %+v", got)
	}
}
