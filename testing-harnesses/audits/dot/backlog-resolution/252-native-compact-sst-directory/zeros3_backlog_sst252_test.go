package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogSST252CompactDirectory(t *testing.T) {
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
			x := repSSIndex252Stock(rec)
			q := repSSIndex(rec)
			if q.compact == nil {
				t.Fatal("small index unexpectedly wide")
			}
			for i, v := range x.starts {
				if int64(q.compact.starts[i]) != v || int64(q.compact.before[i]) != x.before[i] {
					t.Fatal("prefix", i)
				}
			}
			for i, v := range x.groups {
				if int64(q.compact.groups[i]) != v {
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
			if _, e = repSSdecodeIndexed(h, q, get, 0, -1, lim); e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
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
				sa, e := repSSdecodeIndexed252Stock(&a, x, get, off, n, lim)
				if e != nil {
					t.Fatal(e)
				}
				sb, e := repSSdecodeIndexed(&b, q, get, off, n, lim)
				if e != nil || !bytes.Equal(a.Bytes(), b.Bytes()) || !bytes.Equal(b.Bytes(), raw[off:off+n]) || !reflect.DeepEqual(sa, sb) {
					t.Fatal("range identity", e)
				}
			}
			if x.retained(len(recipe))-q.retained(len(recipe)) != int64(4*(len(q.compact.starts)+len(q.compact.before)+len(q.compact.groups))-72) {
				t.Fatal("retained cost mismatch")
			}
			t.Logf("family=%s bytes=%d blocks=%d groups=%d recipe=%d stock_table_bytes=%d narrow_table_bytes=%d", filepath.Base(path), len(raw), st.Blocks, len(rec.Groups), len(recipe), 8*(len(x.starts)+len(x.before)+len(x.groups)), 4*(len(q.compact.starts)+len(q.compact.before)+len(q.compact.groups)))
			for rep := 0; rep < 4; rep++ {
				for _, compact := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 128; i++ {
						if compact {
							v := repSSIndex(rec)
							if v.compact == nil {
								t.Fatal("fallback")
							}
							runtime.KeepAlive(v)
						} else {
							runtime.KeepAlive(repSSIndex252Stock(rec))
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&b)
					var accum int64
					start := time.Now()
					for j := 0; j < 16; j++ {
						for _, off := range offs {
							if compact {
								k := sort.Search(len(rec.Blocks), func(i int) bool { return int64(q.compact.starts[i+1]) > off })
								accum += int64(q.compact.before[k])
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

func TestBacklogSST252WideFallback(t *testing.T) {
	r := &repSSRecipe{Size: 5 << 30, Blocks: make([]repSSBlockRec, 1280), Groups: []uint32{1280}}
	for i := range r.Blocks {
		r.Blocks[i].CSize = 4 << 20
		r.Blocks[i].Entries = 1
	}
	x := repSSIndex(r)
	old := repSSIndex252Stock(r)
	if x.compact != nil || !reflect.DeepEqual(x.starts, old.starts) || !reflect.DeepEqual(x.before, old.before) || !reflect.DeepEqual(x.groups, old.groups) {
		t.Fatal("wide directory fallback")
	}
}

func TestBacklogSST252TinyFallback(t *testing.T) {
	r := &repSSRecipe{Size: 100, Blocks: []repSSBlockRec{{CSize: 90, Entries: 1}}, Groups: []uint32{1}}
	x, old := repSSIndex(r), repSSIndex252Stock(r)
	if x.compact != nil || !reflect.DeepEqual(x.starts, old.starts) || !reflect.DeepEqual(x.before, old.before) || !reflect.DeepEqual(x.groups, old.groups) {
		t.Fatal("tiny directory fallback")
	}
}
