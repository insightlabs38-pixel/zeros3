package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"testing"
)

func TestMA953NativeGitDigest(t *testing.T) {
	for _, f := range []struct {
		name string
		algo repGTAlgo
	}{
		{"git-ofs", repGTSHA1}, {"libarchive-ref", repGTSHA1}, {"sha256-ref", repGTSHA256},
	} {
		a, e := os.ReadFile("../../ma820/source/testing-harnesses/z3/gitz3/testdata/" + f.name + ".pack")
		if e != nil {
			t.Fatal(e)
		}
		p, e := repGTParsePackAt(bytes.NewReader(a), int64(len(a)), f.algo, repGitLimits())
		if e != nil {
			t.Fatal(e)
		}
		if _, e = p.Resolve(); e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		h.Write(p.Trailer)
		for _, r := range p.Entries {
			h.Write(r.ID)
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(r.ZEnd))
			h.Write(b[:])
		}
		t.Logf("MA953 name=%s input=%x proof=%x entries=%d", f.name, sha256.Sum256(a), h.Sum(nil), len(p.Entries))
	}
}
