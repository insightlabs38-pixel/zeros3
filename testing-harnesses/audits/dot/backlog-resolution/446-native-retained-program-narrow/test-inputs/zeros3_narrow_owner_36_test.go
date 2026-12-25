package main

// Exact owner test helper declarations extracted from zeros3_df39_test.go.
import (
	"bytes"
	"fmt"
	"crypto/sha256"
	"slices"
	"testing"
)

func df39Outcome(t *testing.T, s *Store) string {
	t.Helper()
	files, err := s.authFiles()
	mustOK(t, err)
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	for _, f := range files {
		r, err := s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		fmt.Fprintf(h, "%x %d %d %d|", r.SHA, r.Form, r.Size, r.Depth)
		for _, b := range r.Bases {
			fmt.Fprintf(h, "b%x;", b.SHA)
		}
		for _, p := range r.Pieces {
			fmt.Fprintf(h, "p%x:%d;", p.SHA, p.Len)
		}
	}
	return fmt.Sprintf("records=%d sha=%x", len(files), h.Sum(nil)[:8])
}
