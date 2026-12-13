package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fmark/fg"
)

func sample(semester, grade string) *fg.File {
	return &fg.File{Version: "1.0", Semester: semester, Login: "t", Classes: []fg.Class{{
		Subject: "S1", Class: "C1", Components: []string{"[G]Lab 1"},
		Students: []fg.Student{{Roll: "R1", Name: "A", Grades: []fg.Grade{{Component: "[G]Lab 1", Grade: grade}}}},
	}}}
}

func newStore(t *testing.T) (*Store, string) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestUploadSaveRestore(t *testing.T) {
	s, dir := newStore(t)

	if _, err := s.Upload("a.fg", []byte("not a grade file"), false); !errors.As(err, &InvalidFileError{}) {
		t.Fatalf("garbage upload: %v", err)
	}
	if _, err := s.Upload("../a.fg", sample("Fall 2026", "5.0").Encode(), false); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("bad name: %v", err)
	}

	v1, err := s.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)
	if err != nil || v1.Reason != ReasonUpload {
		t.Fatalf("upload: %v %+v", err, v1)
	}
	if _, err := s.Upload("a.fg", sample("Fall 2026", "6.0").Encode(), false); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate upload without replace: %v", err)
	}

	v2, err := s.Save("a.fg", sample("Fall 2026", "7.0"))
	if err != nil || v2.Changes == nil || v2.Changes.Grades != 1 {
		t.Fatalf("save: %v %+v", err, v2)
	}
	// Saving identical content does not add a version.
	if v, _ := s.Save("a.fg", sample("Fall 2026", "7.0")); v.ID != v2.ID {
		t.Errorf("no-op save created version %s", v.ID)
	}

	if _, err := s.Restore("a.fg", v1.ID); err != nil {
		t.Fatal(err)
	}
	cur, _ := s.Read("a.fg")
	f, _ := fg.Decode(cur)
	if f.Classes[0].Students[0].Grades[0].Grade != "5.0" {
		t.Errorf("restore did not bring back 5.0")
	}

	vs, _ := s.Versions("a.fg")
	if len(vs) != 3 || !vs[0].Current || vs[0].Reason != ReasonRestore || vs[0].From != v1.ID {
		t.Errorf("versions after restore: %+v", vs)
	}

	// A change made outside the tool is kept before the next write.
	os.WriteFile(filepath.Join(dir, "a.fg"), sample("Fall 2026", "9.0").Encode(), 0o644)
	if _, err := s.Save("a.fg", sample("Fall 2026", "1.0")); err != nil {
		t.Fatal(err)
	}
	vs, _ = s.Versions("a.fg")
	if len(vs) != 5 || vs[1].Reason != ReasonExternal {
		t.Errorf("external change not recorded: %+v", vs)
	}
}

func TestPlainXMLUploadIsStoredAsHex(t *testing.T) {
	s, _ := newStore(t)
	if _, err := s.Upload("x.fg", sample("Spring 2027", "8.0").XML(), false); err != nil {
		t.Fatal(err)
	}
	raw, _ := s.Read("x.fg")
	if fg.IsPlainXML(raw) {
		t.Error("stored as plain XML")
	}
	if f, err := fg.Decode(raw); err != nil || f.Semester != "Spring 2027" {
		t.Errorf("decode: %v", err)
	}
}

func TestListCreatesBaselineAndImportsBak(t *testing.T) {
	s, dir := newStore(t)
	os.WriteFile(filepath.Join(dir, "old.fg.bak"), sample("Fall 2026", "5.0").Encode(), 0o644)
	os.WriteFile(filepath.Join(dir, "old.fg"), sample("Fall 2026", "6.0").Encode(), 0o644)
	os.WriteFile(filepath.Join(dir, "new.fg"), sample("Spring 2027", "6.0").Encode(), 0o644)
	// A .bak copied later than the file must still come first in history.
	future := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(dir, "old.fg.bak"), future, future)

	files, err := s.List()
	if err != nil || len(files) != 2 {
		t.Fatalf("list: %v %+v", err, files)
	}
	for _, f := range files {
		vs, _ := s.Versions(f.Name)
		switch f.Name {
		case "old.fg":
			if len(vs) != 2 || vs[1].Reason != ReasonOriginal || vs[0].Reason != ReasonUntracked || !vs[0].Current || vs[0].Changes.Grades != 1 {
				t.Errorf("old.fg history: %+v", vs)
			}
		case "new.fg":
			if len(vs) != 1 || vs[0].Reason != ReasonInitial || f.Semester != "Spring 2027" {
				t.Errorf("new.fg history: %+v %+v", vs, f)
			}
		}
	}
}

func TestRenameAndDelete(t *testing.T) {
	s, dir := newStore(t)
	s.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)
	s.Upload("b.fg", sample("Fall 2026", "5.0").Encode(), false)

	if err := s.Rename("a.fg", "b.fg"); !errors.Is(err, ErrExists) {
		t.Errorf("rename onto existing: %v", err)
	}
	if err := s.Rename("a.fg", "c.fg"); err != nil {
		t.Fatal(err)
	}
	if vs, _ := s.Versions("c.fg"); len(vs) != 1 {
		t.Errorf("history did not follow rename: %+v", vs)
	}

	moved, err := s.Delete("c.fg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, moved)); err != nil {
		t.Errorf("deleted file not in trash: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, moved+".versions")); err != nil {
		t.Errorf("history not in trash: %v", err)
	}
	if _, err := s.Read("c.fg"); !errors.Is(err, ErrNotFound) {
		t.Errorf("read after delete: %v", err)
	}
}
