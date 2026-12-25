package main

// Exact owner test helper declarations extracted from zeros3_b9_test.go.
import (
	"path/filepath"
	"testing"
)

func b9LegacyFiles(t testing.TB, s *Store) int {
	t.Helper()
	files, err := s.authLegacyFiles()
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func b9Groups(t testing.TB, dir string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, "bodies", agDirName, "*"+agSuffix))
	return m
}
