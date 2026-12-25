package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

type repSSIndexed249 struct {
	rec                    *repSSRecipe
	starts, before, groups []uint32
}

func repSSIndex249(rec *repSSRecipe) (*repSSIndexed249, bool) {
	x := &repSSIndexed249{rec: rec, starts: make([]uint32, len(rec.Blocks)+1), before: make([]uint32, len(rec.Blocks)+1), groups: make([]uint32, len(rec.Groups)+1)}
	for i, b := range rec.Blocks {
		start := uint64(x.starts[i]) + b.CSize + repSStrailerLen
		before := uint64(x.before[i]) + uint64(b.Entries)
		if start > math.MaxUint32 || before > math.MaxUint32 {
			return nil, false
		}
		x.starts[i+1] = uint32(start)
		x.before[i+1] = uint32(before)
	}
	for i, g := range rec.Groups {
		n := uint64(x.groups[i]) + uint64(g)
		if n > math.MaxUint32 {
			return nil, false
		}
		x.groups[i+1] = uint32(n)
	}
	return x, true
}
func TestBacklogSST249CompactDirectory(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_248_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "sst117/fixtures/*.sst"))
	if e != nil || len(files) != 6 {
		t.Fatal(e, len(files))
	}
	extra, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_249_EXTRA"), "*.sst"))
	if e != nil || len(extra) != 2 {
		t.Fatal(e, len(extra))
	}
	files = append(files, extra...)
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredSSTLimits()
			lim.Hard = true
			comps := map[repSSID][]byte{}
			recipe, _, st, e := repSSEncode(bytes.NewReader(raw), int64(len(raw)), repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: 4 << 10, Max: 64 << 10}, Limits: lim}, func(_ string, id repSSID, p []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, p) {
					return fmt.Errorf("component identity")
				}
				comps[id] = bytes.Clone(p)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repSSParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			x := repSSIndex(rec)
			q, ok := repSSIndex249(rec)
			if !ok {
				t.Fatal("small index unexpectedly wide")
			}
			for i, v := range x.starts {
				if int64(q.starts[i]) != v || int64(q.before[i]) != x.before[i] {
					t.Fatal("prefix", i)
				}
			}
			for i, v := range x.groups {
				if int64(q.groups[i]) != v {
					t.Fatal("group", i)
				}
			}
			get := func(_ int, id repSSID) ([]byte, error) {
				p, ok := comps[id]
				if !ok || sha256.Sum256(p) != [32]byte(id) {
					return nil, fmt.Errorf("missing or wrong component")
				}
				return p, nil
			}
			h := sha256.New()
			want := sha256.Sum256(raw)
			if _, e = repSSdecodeIndexed249(h, q, get, 0, -1, lim); e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
				t.Fatal("full exact", e)
			}
			rng := rand.New(rand.NewPCG(249, 92))
			offs := make([]int64, 4096)
			for i := range offs {
				offs[i] = rng.Int64N(int64(len(raw)))
			}
			for _, off := range offs[:64] {
				n := min(4096, int64(len(raw))-off)
				var a, b bytes.Buffer
				sa, e := repSSdecodeIndexed(&a, x, get, off, n, lim)
				if e != nil {
					t.Fatal(e)
				}
				sb, e := repSSdecodeIndexed249(&b, q, get, off, n, lim)
				if e != nil || !bytes.Equal(a.Bytes(), b.Bytes()) || !bytes.Equal(b.Bytes(), raw[off:off+n]) || !reflect.DeepEqual(sa, sb) {
					t.Fatal("range identity", e)
				}
			}
			t.Logf("family=%s bytes=%d blocks=%d groups=%d recipe=%d stock_table_bytes=%d narrow_table_bytes=%d", filepath.Base(path), len(raw), st.Blocks, len(rec.Groups), len(recipe), 8*(len(x.starts)+len(x.before)+len(x.groups)), 4*(len(q.starts)+len(q.before)+len(q.groups)))
			for rep := 0; rep < 4; rep++ {
				for _, compact := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 128; i++ {
						if compact {
							v, ok := repSSIndex249(rec)
							if !ok {
								t.Fatal("fallback")
							}
							runtime.KeepAlive(v)
						} else {
							runtime.KeepAlive(repSSIndex(rec))
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					var accum int64
					start := time.Now()
					for j := 0; j < 16; j++ {
						for _, off := range offs {
							if compact {
								k := sort.Search(len(rec.Blocks), func(i int) bool { return int64(q.starts[i+1]) > off })
								accum += int64(q.before[k])
							} else {
								k := sort.Search(len(rec.Blocks), func(i int) bool { return x.starts[i+1] > off })
								accum += x.before[k]
							}
						}
					}
					query := time.Since(start)
					t.Logf("family=%s compact=%t rep=%d construction128=%s allocated=%d query65536=%s accumulator=%d", filepath.Base(path), compact, rep, wall, b.TotalAlloc-a.TotalAlloc, query, accum)
				}
			}
		})
	}
}
