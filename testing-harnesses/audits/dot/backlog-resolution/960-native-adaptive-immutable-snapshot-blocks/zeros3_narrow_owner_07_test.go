package main

// Exact owner test helper declarations extracted from zeros3_df82_test.go.
import (
	"testing"
)

func df82Version(family, v int) []byte {
	b := b4Body(7000+family, 96<<10)
	for e := range v {
		off := (e*7919 + v*104729) % (len(b) - 64)
		copy(b[off:], b4Body(v*31+e, 48))
	}
	return b
}

func df82Delta(t *testing.T, s *Store, base, data []byte) [32]byte {
	t.Helper()
	bsha, depth := sha256Sum(base), byte(1)
	if br, err := s.authLoad(bsha); err != nil || br != nil {
		mustOK(t, err)
		depth = br.Depth + 1 // a chain: the base is itself served by a record
	} else {
		_, err = g1Pin(s, base)
		mustOK(t, err)
	}
	sha := sha256Sum(data)
	if rec, err := s.authLoad(sha); err != nil || rec != nil {
		mustOK(t, err)
		return sha
	}
	blob, refs, err := xdEncode([]xdSrc{{bsha, base}}, data, 0)
	mustOK(t, err)
	rec := &authRecord{SHA: sha, Size: int64(len(data)), Gen: 1, Form: authFormDelta, Depth: depth, Bases: refs}
	rec.Pieces, err = s.authWritePieces(t.Context(), blob)
	mustOK(t, err)
	mustOK(t, s.authPublish(rec))
	return sha
}
