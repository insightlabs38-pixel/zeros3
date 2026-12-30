package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeTabixBuffer4113(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		BGZFSHA, IndexSHA string
		Cases             []struct {
			Reference, SHA                          string
			Start, End, Rows, LogicalCandidateBytes int64
			Linear                                  bool
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4097/out/result.json")
	must(e)
	must(json.Unmarshal(b, &m))
	input := os.Getenv("ZS4113_INPUT")
	raw, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz"))
	must(e)
	idx, e := os.ReadFile(filepath.Join(input, "intervals.bed.gz.tbi"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != m.BGZFSHA || fmt.Sprintf("%x", sha256.Sum256(idx)) != m.IndexSHA {
		t.Fatal("actual source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, q := range []struct {
		Path string
		Data []byte
	}{{"/data", raw}, {"/index", idx}} {
		op := FileTreeOp{Op: "put", Path: q.Path, Data: q.Data}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	ctx := context.Background()
	lim := TabixBEDLimits{SourceDecodedBytes: 64 << 20, IndexDecodedBytes: 8 << 20, BGZFIndexBytes: 1 << 20, IndexEntries: 1000000, LineBytes: 4096}
	type sample struct {
		openNS, queryNS       int64
		openAlloc, queryAlloc uint64
	}
	var arms [3][]sample
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 3; j++ {
			mode := (rep + j) % 3
			runtime.GC()
			var before, opened, after runtime.MemStats
			runtime.ReadMemStats(&before)
			now := time.Now()
			v, e := s.auditOpenTabix4113(ctx, root.Tree, root.Gen, "/data", "/index", root.Commitment(), lim, mode)
			must(e)
			openNS := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&opened)
			now = time.Now()
			n := 0
			for _, q := range m.Cases {
				if !q.Linear {
					continue
				}
				r, e := v.auditQueryTabix4113(ctx, q.Reference, q.Start, q.End, 64<<20, 32<<20, mode)
				must(e)
				if r.Rows != q.Rows || r.CandidateDecodedBytes != q.LogicalCandidateBytes || fmt.Sprintf("%x", sha256.Sum256(r.Bytes)) != q.SHA {
					t.Fatal("exact original query", mode, q)
				}
				n++
			}
			if n != 144 {
				t.Fatal("query count")
			}
			queryNS := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&after)
			arms[mode] = append(arms[mode], sample{openNS, queryNS, opened.TotalAlloc - before.TotalAlloc, after.TotalAlloc - opened.TotalAlloc})
			must(v.Close())
		}
	}
	for mode, x := range arms {
		med := func(fn func(sample) uint64) uint64 {
			a := []uint64{}
			for _, q := range x {
				a = append(a, fn(q))
			}
			sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
			return a[len(a)/2]
		}
		t.Logf("actual mode=%d openNS=%d queryNS=%d openAlloc=%d queryAlloc=%d", mode, med(func(x sample) uint64 { return uint64(x.openNS) }), med(func(x sample) uint64 { return uint64(x.queryNS) }), med(func(x sample) uint64 { return x.openAlloc }), med(func(x sample) uint64 { return x.queryAlloc }))
	}
	// Actual fragmented line and subsequent short borrowed line, unchanged cap.
	for mode := 0; mode < 3; mode++ {
		src := strings.Repeat("x", 30) + "\ny\n"
		r := bufio.NewReaderSize(strings.NewReader(src), 16)
		b, e := tabixLine4113(r, 64, mode)
		if e != nil || string(b) != strings.Repeat("x", 30)+"\n" {
			t.Fatal("fragmented line", mode, e)
		}
		b, e = tabixLine4113(r, 64, mode)
		if e != nil || string(b) != "y\n" {
			t.Fatal("short line", mode, e)
		}
		r = bufio.NewReaderSize(strings.NewReader(src), 16)
		if b, e := tabixLine4113(r, 10, mode); e == nil || len(b) != 0 {
			t.Fatal("row cap", mode)
		}
	}

}
