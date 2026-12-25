package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogPQ258LayoutDirectory(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_245_ROOT")
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_245_WIDE"), "*.parquet"))
	if e != nil || len(files) < 4 {
		t.Fatal(e)
	}
	for _, p := range []string{"snappy.parquet", "small-lz4.parquet", "mixed.parquet", "small-brotli.parquet"} {
		files = append(files, filepath.Join(root, "pq103-acquisition/fixtures", p))
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comp := map[repPQID][]byte{}
			recipe, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 4 << 10}, func(cl string, id repPQID, b []byte) error {
				if sha256.Sum256(b) != [32]byte(id) {
					t.Fatal("component identity")
				}
				if old, ok := comp[id]; ok {
					if !bytes.Equal(old, b) {
						t.Fatal("component bytes")
					}
				} else {
					comp[id] = bytes.Clone(b)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			rebuilt := *rec
			rebuilt.compactForCache()
			if len(rec.Segs) >= 1024 && rebuilt.compact == nil {
				t.Fatal("wide actual fixture should compact")
			}
			for i := range rec.Segs {
				var scratch repPQSeg
				if !reflect.DeepEqual(rec.Segs[i], *rebuilt.segAt(i, &scratch)) {
					t.Fatal("exact native row", i)
				}
			}
			get := func(id repPQID) ([]byte, error) {
				b, ok := comp[id]
				if !ok {
					return nil, fmt.Errorf("no component")
				}
				return b, nil
			}
			var a, b bytes.Buffer
			sa, e := repPQdecodeRange(&a, rec, get, 0, rec.Size, lim)
			sb, e2 := repPQdecodeRange(&b, &rebuilt, get, 0, rec.Size, lim)
			if e != nil || e2 != nil || !bytes.Equal(a.Bytes(), raw) || !bytes.Equal(a.Bytes(), b.Bytes()) || !reflect.DeepEqual(sa, sb) {
				t.Fatal("native full", e, e2)
			}
			rng := rand.New(rand.NewSource(258))
			for i := 0; i < 64; i++ {
				off := rng.Int63n(rec.Size)
				n := min(rec.Size-off, int64(1+rng.Intn(8192)))
				a.Reset()
				b.Reset()
				aa, e := repPQdecodeRange(&a, rec, get, off, n, lim)
				bb, e2 := repPQdecodeRange(&b, &rebuilt, get, off, n, lim)
				if e != nil || e2 != nil || !reflect.DeepEqual(aa, bb) || !bytes.Equal(a.Bytes(), raw[off:off+n]) || !bytes.Equal(a.Bytes(), b.Bytes()) {
					t.Fatal("native exact range", e, e2)
				}
			}
			old, compact := rec.retained(len(recipe)), rebuilt.retained(len(recipe))
			t.Logf("family=%s rows=%d stock_charge=%d compact_charge=%d selected=%t", filepath.Base(path), len(rec.Segs), old, compact, rebuilt.compact != nil)
			if rebuilt.compact != nil && compact >= old {
				t.Fatal("cache did not shrink")
			}
			for _, whole := range []bool{true, false} {
				for rep := 0; rep < 4; rep++ {
					for _, use := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						q := rec
						if use {
							q = &rebuilt
						}
						if whole {
							for j := 0; j < 4; j++ {
								var out bytes.Buffer
								if _, e := repPQdecodeRange(&out, q, get, 0, q.Size, lim); e != nil || !bytes.Equal(raw, out.Bytes()) {
									t.Fatal(e)
								}
							}
						} else {
							for j := 0; j < 64; j++ {
								off := int64(j*7919) % q.Size
								n := min(q.Size-off, int64(4096))
								var out bytes.Buffer
								if _, e := repPQdecodeRange(&out, q, get, off, n, lim); e != nil || !bytes.Equal(raw[off:off+n], out.Bytes()) {
									t.Fatal(e)
								}
							}
						}
						d := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("family=%s rep=%d compact=%t whole=%t wall=%s alloc=%d", filepath.Base(path), rep, use, whole, d, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
