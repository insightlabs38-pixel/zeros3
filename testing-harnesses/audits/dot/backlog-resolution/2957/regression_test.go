package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogSSTRestartControlled2957(t *testing.T) {
	var manifest []struct {
		Name, SHA256 string
		Bytes        int
	}
	path := "/tmp/zs-resume/studies/1988/data"
	b, e := os.ReadFile(filepath.Join(path, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	for _, v := range manifest {
		body, e := os.ReadFile(filepath.Join(path, v.Name+".sst"))
		if e != nil || len(body) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != v.SHA256 {
			t.Fatal("source")
		}
		for _, form := range []repSSForm{repSSFormBlocks, repSSFormUKV} {
			store := map[repSSID][]byte{}
			recipe, _, _, e := repSSEncode(bytes.NewReader(body), int64(len(body)), repSSOptions{Form: form, Limits: repStructuredSSTLimits()}, func(_ string, id repSSID, p []byte) error {
				if _, ok := store[id]; !ok {
					store[id] = bytes.Clone(p)
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repSSParseRecipe(recipe, repStructuredSSTLimits())
			if e != nil {
				t.Fatal(e)
			}
			wide, narrow := repSSIndexStride(rec, 1), repSSIndex(rec)
			get := func(i int, id repSSID) ([]byte, error) {
				p, ok := store[id]
				if !ok {
					return nil, fmt.Errorf("missing")
				}
				return p, nil
			}
			offsets := make([]int64, 512)
			var q uint64 = 9876123
			for i := range offsets {
				q = q*6364136223846793005 + 1
				offsets[i] = int64((q >> 16) % uint64(len(body)-4096))
			}
			run := func(x *repSSIndexed) (time.Duration, uint64) {
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				var out bytes.Buffer
				for _, off := range offsets {
					out.Reset()
					_, e := repSSdecodeIndexed(&out, x, get, off, 4096, repStructuredSSTLimits())
					if e != nil || !bytes.Equal(out.Bytes(), body[off:off+4096]) {
						t.Fatal("exact native selected", e)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				return elapsed, after.TotalAlloc - before.TotalAlloc
			}
			// Warm both representations, then balanced paired ABBA runs.
			run(wide)
			run(narrow)
			var wt, nt []float64
			var wa, na []uint64
			for _, i := range []int{0, 1, 1, 0, 1, 0, 0, 1} {
				x := wide
				if i == 1 {
					x = narrow
				}
				d, a := run(x)
				if i == 0 {
					wt = append(wt, float64(d.Microseconds())/1000)
					wa = append(wa, a)
				} else {
					nt = append(nt, float64(d.Microseconds())/1000)
					na = append(na, a)
				}
			}
			sort.Float64s(wt)
			sort.Float64s(nt)
			sort.Slice(wa, func(i, j int) bool { return wa[i] < wa[j] })
			sort.Slice(na, func(i, j int) bool { return na[i] < na[j] })
			t.Logf("%s form=%v 512 actual selected wide-ms=%v sparse-ms=%v median=%.3f→%.3f alloc=%d→%d retained=%d→%d", v.Name, form, wt, nt, (wt[1]+wt[2])/2, (nt[1]+nt[2])/2, (wa[1]+wa[2])/2, (na[1]+na[2])/2, wide.retained(len(recipe)), narrow.retained(len(recipe)))
		}
	}
}
