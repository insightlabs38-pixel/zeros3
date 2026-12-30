package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeTabixBEDCompatibility4118(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		BGZFSHA, IndexSHA     string
		BGZFBytes, IndexBytes int64
		Cases                 []struct {
			Reference, SHA              string
			Start, End                  int64
			Rows, LogicalCandidateBytes int64
			Linear                      bool
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4099/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	input := os.Getenv("ZS4118_TBI")
	raw, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz"))
	must(e)
	idx, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz.tbi"))
	must(e)
	alt, e := os.ReadFile(filepath.Join(input, "other.bed.gz.tbi"))
	must(e)
	if int64(len(raw)) != m.BGZFBytes || int64(len(idx)) != m.IndexBytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != m.BGZFSHA || fmt.Sprintf("%x", sha256.Sum256(idx)) != m.IndexSHA || bytes.Equal(idx, alt) {
		t.Fatal("fixture identity")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, q := range []struct {
		Path string
		Data []byte
	}{{"/data", raw}, {"/index", idx}, {"/other-index", alt}} {
		op := FileTreeOp{Op: "put", Path: q.Path, Data: q.Data}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	ctx := context.Background()
	lim := TabixBEDLimits{SourceDecodedBytes: 64 << 20, IndexDecodedBytes: 8 << 20, BGZFIndexBytes: 1 << 20, IndexEntries: 1000000, LineBytes: 4096}
	started := time.Now()
	v, e := s.FileTreeOpenTabixBED(ctx, root.Tree, root.Gen, "/data", "/index", root.Commitment(), lim)
	must(e)
	defer v.Close()
	openNS := time.Since(started).Nanoseconds()
	var scans, rows int64
	count := 0
	start := time.Now()
	for _, q := range m.Cases {
		if !q.Linear {
			continue
		}
		got, e := v.Query(ctx, q.Reference, q.Start, q.End, 64<<20, 32<<20)
		must(e)
		if got.Rows != q.Rows || got.CandidateDecodedBytes != q.LogicalCandidateBytes || fmt.Sprintf("%x", sha256.Sum256(got.Bytes)) != q.SHA || got.Root != root.Commitment() || fmt.Sprintf("%x", got.SourceSHA) != m.BGZFSHA || fmt.Sprintf("%x", got.IndexSHA) != m.IndexSHA {
			t.Fatal("actual source query", q, got.Rows, got.CandidateDecodedBytes)
		}
		if count == 0 {
			if len(got.Bytes) > 0 {
				small, e := v.Query(ctx, q.Reference, q.Start, q.End, 64<<20, int64(len(got.Bytes)))
				must(e)
				if !bytes.Equal(small.Bytes, got.Bytes) {
					t.Fatal("output exact bound")
				}
				if len(got.Bytes) > 1 {
					bad, e := v.Query(ctx, q.Reference, q.Start, q.End, 64<<20, int64(len(got.Bytes)-1))
					if e == nil || len(bad.Bytes) != 0 {
						t.Fatal("output refusal")
					}
				}
			}
			if got.CandidateDecodedBytes > 1 {
				bad, e := v.Query(ctx, q.Reference, q.Start, q.End, got.CandidateDecodedBytes-1, 32<<20)
				if e == nil || len(bad.Bytes) != 0 {
					t.Fatal("scan refusal")
				}
			}
		}
		scans += got.CandidateDecodedBytes
		rows += got.Rows
		count++
	}
	if count != 144 {
		t.Fatal("source query count", count)
	}
	elapsed := time.Since(start).Nanoseconds()
	t.Logf("actual strict Tabix source rows=528776 queries=%d resultRows=%d candidateDecoded=%d openNS=%d queryNS=%d", count, rows, scans, openNS, elapsed)
	for _, q := range []struct {
		gen   uint64
		root  [32]byte
		index string
		lim   TabixBEDLimits
	}{{root.Gen, [32]byte{1}, "/index", lim}, {0, root.Commitment(), "/index", lim}, {root.Gen, root.Commitment(), "/other-index", lim}, {root.Gen, root.Commitment(), "/index", TabixBEDLimits{SourceDecodedBytes: 1, IndexDecodedBytes: 8 << 20, BGZFIndexBytes: 1 << 20, IndexEntries: 1000000, LineBytes: 4096}}} {
		bad, e := s.FileTreeOpenTabixBED(ctx, root.Tree, q.gen, "/data", q.index, q.root, q.lim)
		if e == nil {
			bad.Close()
			t.Fatal("strict open refusal", q)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if bad, e := v.Query(cancelled, "missing", 0, 1, 1, 1); e == nil || len(bad.Bytes) != 0 {
		t.Fatal("invalid query refusal")
	}
	if bad, e := v.Query(cancelled, m.Cases[0].Reference, 0, 1, 1<<20, 1<<20); e == nil || len(bad.Bytes) != 0 {
		t.Fatal("cancelled query")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
