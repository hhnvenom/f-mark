package store

import "testing"

func TestBackupRoundTrip(t *testing.T) {
	src, _ := newStore(t)
	src.Upload("a.fg", sample("Fall 2026", "5.0").Encode(), false)
	src.Save("a.fg", sample("Fall 2026", "6.0"))
	files, err := src.Export()
	if err != nil || len(files) != 1 || len(files[0].Versions) != 2 {
		t.Fatalf("export: %v %+v", err, files)
	}

	// Into an empty store: same name, full history.
	dst, _ := newStore(t)
	res := dst.Import(files)
	if len(res.Imported) != 1 || res.Imported[0].To != "a.fg" || res.Imported[0].Versions != 2 {
		t.Fatalf("import: %+v", res)
	}
	vs, _ := dst.Versions("a.fg")
	if len(vs) != 2 || !vs[0].Current {
		t.Fatalf("versions after import: %+v", vs)
	}

	// Again: nothing new.
	res = dst.Import(files)
	if !res.Imported[0].Merged || res.Imported[0].Versions != 0 {
		t.Errorf("re-import should only merge: %+v", res)
	}

	// Same name, different content: kept apart, nothing overwritten.
	dst.Save("a.fg", sample("Fall 2026", "9.0"))
	res = dst.Import(files)
	if res.Imported[0].To != "a (khôi phục).fg" {
		t.Errorf("conflicting import went to %q", res.Imported[0].To)
	}
	if b, _ := dst.Read("a.fg"); string(b) != string(sample("Fall 2026", "9.0").Encode()) {
		t.Error("existing file was overwritten")
	}

	// Garbage is skipped, not fatal.
	res = dst.Import([]BackupFile{{Name: "bad.fg", Content: "zz"}, {Name: "../x.fg", Content: files[0].Content}})
	if len(res.Skipped) != 2 || len(res.Imported) != 0 {
		t.Errorf("bad entries: %+v", res)
	}
}
