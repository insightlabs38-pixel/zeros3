package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogWideParquetGeneric3670(t *testing.T) {
	for _, m := range []string{"3639/out/producers.json", "3665/out/mixed.json"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + m)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct {
			Name, Path, SHA                   string
			Physical, Footer, Rowgroups, Cols int
		}
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		for _, p := range rows {
			t.Run(p.Name, func(t *testing.T) {
				raw, e := os.ReadFile(p.Path)
				if e != nil {
					t.Fatal(e)
				}
				sum := sha256.Sum256(raw)
				if fmt.Sprintf("%x", sum) != p.SHA {
					t.Fatal("source SHA")
				}
				lim := repStructuredParquetLimits()
				lim.Thrift.MaxValues = 1 << 22
				components := map[repPQID][]byte{}
				var bytesUnique, callbacks int64
				emit := func(_ string, id repPQID, v []byte) error {
					callbacks++
					if len(v) > 32<<20 || len(components) >= 1<<18 {
						return errRepLimit
					}
					if sha256.Sum256(v) != id {
						return errRepCorrupt
					}
					if z, ok := components[id]; ok {
						if !bytes.Equal(z, v) {
							return errRepCorrupt
						}
						return nil
					}
					components[id] = bytes.Clone(v)
					bytesUnique += int64(len(v))
					return nil
				}
				get := func(id repPQID) ([]byte, error) {
					v, ok := components[id]
					if !ok {
						return nil, fmt.Errorf("missing emitted identity")
					}
					if sha256.Sum256(v) != id {
						return nil, errRepCorrupt
					}
					return v, nil
				}
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				recipe, sizes, stats, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 4 << 10}, emit)
				dur := time.Since(start)
				runtime.ReadMemStats(&z)
				if e != nil {
					if !errors.Is(e, repPQErrLimit) && !errors.Is(e, repPQErrUnsupported) && !errors.Is(e, errRepLimit) {
						t.Fatal(e)
					}
					t.Logf("held existing codec/emit limit %v chunks=%d pages=%d unique=%d bytes=%d alloc=%d time=%v", e, stats.LogicalChunks, stats.Pages, len(components), bytesUnique, z.TotalAlloc-a.TotalAlloc, dur)
					return
				}
				stock := repStructuredParquetLimits()
				pr, e := repPQParseRecipe(recipe, stock)
				if e != nil {
					if !errors.Is(e, repPQErrLimit) && !errors.Is(e, repPQErrUnsupported) {
						t.Fatal(e)
					}
					t.Logf("held existing decoder limit %v recipe=%d", e, len(recipe))
					return
				}
				head := len(recipe) - 32*len(pr.Digests)
				if head < 0 || head > 16<<20 || len(pr.Digests) > 1<<18 {
					t.Logf("held existing outer recipe envelope head=%d members=%d", head, len(pr.Digests))
					return
				}
				var whole bytes.Buffer
				if e = repPQDecode(&whole, recipe, get, stock); e != nil || !bytes.Equal(whole.Bytes(), raw) {
					t.Fatal("whole exact source", e)
				}
				for _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 4096)} {
					var out bytes.Buffer
					_, e = repPQDecodeRange(&out, recipe, get, off, 4096, stock)
					if e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
						t.Fatal("narrow exact", e)
					}
				}
				t.Logf("verified source=%d recipe=%d breakdown=%d head=%d members=%d segments=%d callbacks=%d unique=%d uniqueBytes=%d logicalChunks=%d opaqueChunks=%d pages=%d allocationTraffic=%d wall=%v", len(raw), len(recipe), sizes.Total(), head, len(pr.Digests), len(pr.Segs), callbacks, len(components), bytesUnique, stats.LogicalChunks, stats.OpaqueChunks, stats.Pages, z.TotalAlloc-a.TotalAlloc, dur)
			})
		}
	}
}
