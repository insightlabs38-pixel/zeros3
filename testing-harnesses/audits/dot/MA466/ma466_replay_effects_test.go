package main

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
)

func ma466SparseStarts(rec *repPQRecipe) []int64 {
	var starts []int64
	seen := map[int]bool{}
	for _, s := range rec.Segs {
		if s.Kind == repPQSegData && s.DictSeg >= 0 && !rec.Segs[s.DictSeg].DictExplicit && !seen[s.DictSeg] {
			starts = append(starts, s.Off+1)
			seen[s.DictSeg] = true
			if len(starts) >= 8 {
				break
			}
		}
	}
	return starts
}

func TestMA466ReplayEffects(t *testing.T) {
	for _, f := range ma465Files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, raw, rec, get, lim := ma465Build(t, f)
			var out bytes.Buffer
			if e := repPQDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), data) {
				t.Fatalf("original whole: %v", e)
			}
			for _, off := range ma466SparseStarts(rec) {
				n := min(int64(len(data))-off, 4096)
				out.Reset()
				if _, e := repPQDecodeRange(&out, raw, get, off, n, lim); e != nil || !bytes.Equal(out.Bytes(), data[off:off+n]) {
					t.Fatalf("original dictionary-backed range %d+%d: %v", off, n, e)
				}
			}
			t.Logf("size=%d inferred=%d dictionary-range-starts=%d", len(data), len(ma466Dicts(rec)), len(ma466SparseStarts(rec)))
		})
	}
}

func BenchmarkMA466ReplayEffects(b *testing.B) {
	for _, f := range ma465Files {
		b.Run(filepath.Base(f), func(b *testing.B) {
			b.Setenv("ZEROS3_PQ_WORKERS", "1")
			data, raw, rec, get, lim := ma465Build(b, f)
			if len(ma466Dicts(rec)) == 0 {
				b.Skip("no inferred dicts in this producer input")
			}
			starts := ma466SparseStarts(rec)
			b.Run("whole", func(b *testing.B) {
				b.SetBytes(int64(len(data)))
				for b.Loop() {
					if e := repPQDecode(io.Discard, raw, get, lim); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run("dictionary-ranges", func(b *testing.B) {
				if len(starts) == 0 {
					b.Skip("no native dictionary range")
				}
				for b.Loop() {
					for _, off := range starts {
						n := min(int64(len(data))-off, 4096)
						if _, e := repPQDecodeRange(io.Discard, raw, get, off, n, lim); e != nil {
							b.Fatal(e)
						}
					}
				}
			})
		})
	}
}
