package main

// Exact owner test helper declarations extracted from zeros3_layout_test.go.
import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

func corruptChunkAnyLayout(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	s.sealSegments()
	n := 0
	if info, err := os.Stat(s.chunkPath(sum)); err == nil {
		garbage := bytes.Repeat([]byte{0x99}, int(info.Size()))
		if err := os.WriteFile(s.chunkPath(sum), garbage, 0o644); err != nil {
			t.Fatal(err)
		}
		n++
	}
	for _, l := range s.packLocs(sum) {
		path := s.packSnap().packs[l.pack].path
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		garbage := bytes.Repeat([]byte{0x99}, int(l.stored))
		if _, err := f.WriteAt(garbage, int64(l.off)); err != nil {
			t.Fatal(err)
		}
		f.Close()
		n++
	}
	if n == 0 {
		t.Fatalf("chunk %x is stored nowhere", sum)
	}
}

func chunkSumHex(t *testing.T, h string) [32]byte {
	t.Helper()
	b, err := hex.DecodeString(h)
	if err != nil || len(b) != 32 {
		t.Fatalf("bad digest %q", h)
	}
	return [32]byte(b)
}
