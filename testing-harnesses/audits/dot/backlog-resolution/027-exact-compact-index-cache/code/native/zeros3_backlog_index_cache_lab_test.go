//go:build backloglab

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeIndexCache(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	if root == "" {
		t.Fatal("corpus required")
	}
	var data [][]byte
	for _, p := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e"} {
		b, e := os.ReadFile(filepath.Join(root, p+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	if os.Getenv("ZEROS3_BACKLOG_CACHE_EDGE") == "1" {
		a := make([]byte, 3<<20)
		copy(a, data[0])
		b := make([]byte, 4<<20)
		copy(b, data[1])
		data[0], data[1] = a, b
		t.Logf("default-boundary source slices %d %d", len(a), len(b))
	}
	p := dwDcoreDefaultParams()
	for _, budget := range []int64{40 << 20, 48 << 20} {
		for _, trace := range []struct {
			name string
			req  []int
		}{{"two-local", []int{0, 1, 0, 1, 0, 1, 0, 1}}, {"three-rotating", []int{0, 1, 2, 0, 1, 2, 0, 1, 2}}, {"burst", []int{0, 0, 0, 1, 1, 2, 2, 0, 0, 1}}} {
			t.Run(fmt.Sprintf("%d/%s", budget, trace.name), func(t *testing.T) {
				c := &authIdxCache{budget: budget, m: map[[32]byte]*authIdxEnt{}}
				var sums [][32]byte
				for _, b := range data {
					sums = append(sums, sha256.Sum256(b))
				}
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				builds := 0
				var physical int64
				h := sha256.New()
				for _, i := range trace.req {
					if c.m[sums[i]] == nil {
						builds++
					}
					x, e := c.get(sums[i], data[i], p)
					if e != nil {
						t.Fatal(e)
					}
					for _, o := range x.MatchLocal(data[(i+1)%len(data)], 64) {
						fmt.Fprintf(h, "%d/%d/%d/%d;", o.TPos, o.N, o.Base, o.Off)
						h.Write(o.Lit)
					}
					if c.used > c.budget {
						t.Fatal("budget")
					}
					physical = max(physical, c.used)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				var charge int64
				for _, e := range c.m {
					charge += e.cost
				}
				if charge != c.used {
					t.Fatal("charge")
				}
				t.Logf("budget=%d shape=%s builds=%d entries=%d peak-charge=%d elapsed=%v allocated=%d mallocs=%d GC=%d digest=%x", budget, trace.name, builds, len(c.m), physical, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, post.NumGC-pre.NumGC, h.Sum(nil))
				runtime.KeepAlive(c)
			})
		}
	}
}
