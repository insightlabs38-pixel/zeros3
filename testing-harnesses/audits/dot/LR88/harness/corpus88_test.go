package main

import (
	"os"
	"testing"
)

func TestLR88CorpusTrace(t *testing.T) {
	// Project code plus real structured layouts made by the repository's generators.
	source, e := os.ReadFile("zeros3.go")
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Skip("run in engine source directory")
	}
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for _, v := range []struct {
		k    string
		data []byte
	}{
		{"go", source},
		{"sqlite", repTestSQLite(300, 4096, 369)},
		{"car", repTestCAR(repTestBlocks(430, 2400, 991))},
	} {
		_, e := s.PutObject("b", v.k, v.data, "application/octet-stream", nil)
		mustOK(t, e)
	}
	rr, e := s.reachabilityScanOpts(reachOpts{})
	mustOK(t, e)
	if len(rr.invalidChunks) != 0 {
		t.Fatal("invalid reference fixture")
	}
	st := s.packSnap()
	var needs []lr88Need
	for i := 0; i < rr.tbl.len(); i++ {
		k := rr.tbl.keys[i]
		loc, ok := st.lookup(k)
		if ok && !st.packs[loc.pack].open && int64(loc.logical) == rr.tbl.lens[i] {
			needs = append(needs, lr88Need{k, loc})
		}
	}
	if len(needs) < 40 {
		t.Fatal("packed corpus lanes underpopulated", len(needs))
	}
	run88(t, s, st, needs, "Go-SQLite-CAR", "mixed-corpus")
}
