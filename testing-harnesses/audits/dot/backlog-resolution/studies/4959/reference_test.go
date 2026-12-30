package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogWindowBound4959(t *testing.T) {
	root := os.Getenv("ZS_GO_ROOT")
	read := func(name string) []byte {
		p, e := os.ReadFile(filepath.Join(root, "src/cmd/compile/internal/ssa", name))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	a, b := read("rewriteAMD64.go"), read("rewriteARM64.go")
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	target := bytes.Clone(raw[65536 : 65536+(4<<20)])
	for j := 0; j < len(target); j += 65537 {
		target[j] ^= 1
	}
	rep := bytes.Repeat(raw[100000:132768], 128)
	edited := bytes.Clone(rep)
	for j := 123; j < len(edited); j += 65531 {
		edited[j] ^= 7
	}
	inputs := []struct {
		name         string
		base, target []byte
	}{{"authentic-generated-ssa", a, b}, {"controlled-real-source-relocation", raw[:5<<20], target}, {"controlled-real-source-repeat", rep, edited}}
	for _, x := range inputs {
		for _, loc := range []int{0, 64} {
			p := dwDcoreDefaultWParams()
			p.Anchor.MaxAnchors = 1 << 18
			p.Window = 1 << 20
			p.Segment = 64 << 10
			p.PageSize = 64 << 10
			p.CachePages = 32
			p.Workers = 1
			p.Coded = true
			p.Resid = true
			p.Locality = loc
			base := dwDcore_mem(x.base)
			idx, e := dwDcoreBuildWIndex(base, int64(len(base)), p.Anchor, 1, nil)
			if e != nil || idx.SHA != sha256.Sum256(base) {
				t.Fatal("index", e)
			}
			t.Logf("%s loc=%d base=%d/%x target=%d/%x anchors=%d", x.name, loc, len(base), idx.SHA, len(x.target), sha256.Sum256(x.target), idx.Anchors)
			var original [32]byte
			var size int
			for pair := 0; pair < 3; pair++ {
				for flip := 0; flip < 2; flip++ {
					dw4959Skip = (pair+flip)%2 == 1
					dw4959Probe.Store(0)
					dw4959Eligible.Store(0)
					dw4959Skipped.Store(0)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					st := time.Now()
					var rec bytes.Buffer
					stats, e := dwDcoreWEncode(&rec, dwDcore_mem(x.target), int64(len(x.target)), base, int64(len(base)), idx, p)
					wall := time.Since(st)
					runtime.ReadMemStats(&m1)
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(rec.Bytes())
					if pair == 0 && flip == 0 {
						original = sum
						size = rec.Len()
					} else if sum != original || rec.Len() != size {
						t.Fatal("encoded wire changed")
					}
					record, e := dwDcoreOpenWRecord(bytes.NewReader(rec.Bytes()), int64(rec.Len()))
					if e != nil {
						t.Fatal(e)
					}
					var out bytes.Buffer
					_, e = record.Decode(&out, base, p)
					if e != nil || !bytes.Equal(out.Bytes(), x.target) {
						t.Fatal("exact source", e)
					}
					off := int64(len(x.target) / 2)
					n := min(int64(4096), int64(len(x.target))-off)
					q, _, e := record.DecodeRange(base, p, off, n)
					if e != nil || !bytes.Equal(q, x.target[off:off+n]) {
						t.Fatal("selected", e)
					}
					t.Logf("%s loc=%d pair=%d candidate=%t record=%d/%x misses=%d bound=%d skipped=%d read=%d alloc=%d wall=%s", x.name, loc, pair, dw4959Skip, size, sum, dw4959Probe.Load(), dw4959Eligible.Load(), dw4959Skipped.Load(), stats.BaseReadBytes, m1.TotalAlloc-m0.TotalAlloc, wall)
				}
			}
			// File-backed ReaderAt deliberately retains every stock evaluation and its I/O errors.
			dw4959Skip = true
			dw4959Probe.Store(0)
			dw4959Skipped.Store(0)
			var rec bytes.Buffer
			s, e := dwDcoreWEncode(&rec, dwDcore_mem(x.target), int64(len(x.target)), bytes.NewReader(x.base), int64(len(x.base)), idx, p)
			if e != nil || sha256.Sum256(rec.Bytes()) != original || dw4959Probe.Load() != 0 || dw4959Skipped.Load() != 0 {
				t.Fatal("non-memory branch", e)
			}
			t.Logf("reader fallback %s loc=%d reads=%d record=%s", x.name, loc, s.BaseReadBytes, fmt.Sprintf("%x", original))
		}
	}
}
