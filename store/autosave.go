package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"fmark/fg"
)

// AutosaveWindow is how long consecutive autosaves keep updating the same
// history entry, so typing grades does not leave a version per keystroke.
const AutosaveWindow = 10 * time.Minute

// Autosave writes edited data like Save. If the newest version is an
// autosave made less than AutosaveWindow ago and still matches the file on
// disk, that version is updated in place instead of adding another one.
func (s *Store) Autosave(name string, f *fg.File) (*Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.readCurrent(name)
	if err != nil {
		return nil, err
	}
	content := f.Encode()
	vs, err := s.versions(name)
	if err != nil {
		return nil, err
	}

	if len(vs) > 0 && vs[0].Reason == ReasonAutosave && vs[0].Hash == hashOf(cur) {
		if created, err := time.Parse(idLayout, vs[0].ID); err == nil && time.Since(created) < AutosaveWindow {
			if bytes.Equal(cur, content) {
				return &vs[0], nil
			}
			return s.updateVersion(name, vs, content)
		}
	}
	return s.commit(name, content, ReasonAutosave, "")
}

// updateVersion replaces the newest version (vs[0]) and the current file
// with content. Its change summary stays relative to the version before it.
// Caller holds the lock.
func (s *Store) updateVersion(name string, vs []Version, content []byte) (*Version, error) {
	if err := writeAtomic(s.path(name), content); err != nil {
		return nil, err
	}
	v := vs[0]
	v.Time = time.Now().UnixMilli()
	v.Size = int64(len(content))
	v.Hash = hashOf(content)
	v.Changes = nil
	if f, err := fg.Decode(content); err == nil {
		v.Summary = summarize(f)
		if len(vs) > 1 {
			if b, err := os.ReadFile(filepath.Join(s.vdir(name), vs[1].ID+".fg")); err == nil {
				if prev, err := fg.Decode(b); err == nil {
					c := fg.Diff(prev, f)
					v.Changes = &c
				}
			}
		}
	}
	dir := s.vdir(name)
	if err := writeAtomic(filepath.Join(dir, v.ID+".fg"), content); err != nil {
		return nil, err
	}
	meta, _ := json.MarshalIndent(v, "", "  ")
	if err := writeAtomic(filepath.Join(dir, v.ID+".json"), meta); err != nil {
		return nil, err
	}
	return &v, nil
}
