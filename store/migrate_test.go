package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateMovesInPlaceHistory(t *testing.T) {
	old := t.TempDir()
	work := filepath.Join(old, "fmark-data")

	// Layout of the earlier build: files edited in place, history beside them.
	prev, _ := Open(old)
	prev.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)
	prev.Save("a.fg", sample("Fall 2026", "6.0"))
	edited, _ := os.ReadFile(filepath.Join(old, "a.fg"))

	moved, err := Migrate(old, work)
	if err != nil || len(moved) != 1 {
		t.Fatalf("migrate: %v %v", moved, err)
	}
	if _, err := os.Stat(filepath.Join(old, ".fmark")); !os.IsNotExist(err) {
		t.Error("old history folder still present")
	}
	if b, _ := os.ReadFile(filepath.Join(old, "a.fg")); !bytes.Equal(b, edited) {
		t.Error("file in the old folder was changed")
	}

	s, _ := Open(work)
	files, _ := s.List()
	if len(files) != 1 || files[0].Versions != 2 {
		t.Fatalf("after migrate: %+v", files)
	}
	if cur, _ := s.Read("a.fg"); !bytes.Equal(cur, edited) {
		t.Error("working copy differs from the migrated file")
	}
	if again, _ := Migrate(old, work); again != nil {
		t.Error("second migrate did something")
	}
}
