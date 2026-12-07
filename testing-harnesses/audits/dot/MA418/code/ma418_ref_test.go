package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

func (s *Store) ma418Original() (int, error) {
	s.auth.pubMu.Lock()
	defer s.auth.pubMu.Unlock()
	live, _, err := s.agLive()
	if err != nil {
		return 0, err
	}
	for _, sha := range slices.SortedFunc(maps.Keys(live), func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
		data, _, err := s.agLoadRecord(sha)
		if err != nil {
			return 0, err
		}
		if err := os.MkdirAll(s.authShardDir(sha), 0o755); err != nil {
			return 0, err
		}
		if err := writeFileDurable(filepath.Join(s.root, "tmp"), s.authPath(sha), data); err != nil {
			return 0, err
		}
		if err := ma418DirSync(s.authShardDir(sha)); err != nil {
			return 0, err
		}
	}
	x := &s.auth.ag
	x.mu.Lock()
	x.reset()
	x.loaded = false
	x.mu.Unlock()
	if err := os.RemoveAll(s.agDir()); err != nil {
		return 0, err
	}
	if err := ma418DirSync(s.authDir()); err != nil {
		return 0, err
	}
	s.formatMu.Lock()
	f := s.format
	f.Features = slices.DeleteFunc(slices.Clone(f.Features), func(x string) bool { return x == agFeature })
	data, err := json.MarshalIndent(f, "", "  ")
	if err == nil {
		err = writeFileDurable(filepath.Join(s.root, "tmp"), filepath.Join(s.root, "FORMAT.json"), data)
	}
	if err == nil {
		err = ma418DirSync(s.root)
	}
	if err == nil {
		s.format = f
	}
	s.formatMu.Unlock()
	s.authInvalidate()
	return len(live), err
}
