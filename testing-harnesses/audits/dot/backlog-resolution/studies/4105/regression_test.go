package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestTabixDraftPreflight4105(t *testing.T) {
	var m struct {
		Cases []struct {
			Reference, SHA                          string
			Start, End, Rows, LogicalCandidateBytes int64
			Linear                                  bool
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4099/out/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	dir := os.Getenv("ZS4105_INPUT")
	raw, e := os.ReadFile(filepath.Join(dir, "intervals.bed.gz"))
	if e != nil {
		t.Fatal(e)
	}
	idx, e := os.ReadFile(filepath.Join(dir, "intervals.bed.gz.tbi"))
	if e != nil {
		t.Fatal(e)
	}
	s := Store{files: map[string][]byte{"/data": raw, "/index": idx}, root: [32]byte{1}}
	lim := TabixBEDLimits{64 << 20, 8 << 20, 1 << 20, 1000000, 4096}
	v, e := s.FileTreeOpenTabixBED(context.Background(), "test", 1, "/data", "/index", s.root, lim)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Close()
	n := 0
	for _, q := range m.Cases {
		if !q.Linear {
			continue
		}
		r, e := v.Query(context.Background(), q.Reference, q.Start, q.End, 64<<20, 32<<20)
		if e != nil || r.Rows != q.Rows || r.CandidateDecodedBytes != q.LogicalCandidateBytes || fmt.Sprintf("%x", sha256.Sum256(r.Bytes)) != q.SHA {
			t.Fatalf("query %+v got %d %d %v", q, r.Rows, r.CandidateDecodedBytes, e)
		}
		n++
	}
	if n != 144 {
		t.Fatal("coverage")
	}
	t.Logf("exact draft source + all %d independent query receipts in isolated preflight", n)
}
