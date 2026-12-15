package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma3720On bool
var ma3720Parses, ma3720Reuse atomic.Int64

func TestMA3720ColdSkeleton(t *testing.T) {
	defer func() { ma3720On = false }()
	for _, family := range []string{"pydantic-core", "sqlglot"} {
		t.Run(family, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
			mustOK(t, e)
			l := newAuthLab(t)
			env, c, _, done := f34ZipCall(t, l, "archive", raw)
			defer done()
			segs, e := zipParse(c)
			mustOK(t, e)
			k := -1
			for i, s := range segs {
				if len(s.units) > 1 && len(s.index) > 0 && (k < 0 || s.outLen > segs[k].outLen) {
					k = i
				}
			}
			if k < 0 || segs[0].kind != zipSegRaw {
				t.Fatal("missing required fixture geometry")
			}
			seg := segs[k]
			qs := [][2]int64{{seg.out + seg.outLen/4, min(4096, seg.outLen/4)}, {segs[0].out, min(40, segs[0].outLen)}}
			rounds, batch := 5, 6
			if os.Getenv("MA3720_RACE") == "1" {
				rounds, batch = 1, 2
			}
			for shape, q := range qs {
				for _, warm := range []bool{false, true} {
					for r := 0; r < rounds; r++ {
						arms := []int{0, 1, 2}
						if r%2 == 1 {
							arms = []int{2, 1, 0}
						}
						for _, a := range arms {
							ma3720On = a == 1
							fresh := make([]*repReadCache, batch)
							for i := range fresh {
								fresh[i] = newRepReadCache(32 << 20)
								if warm {
									env.Cache = fresh[i]
									var warm bytes.Buffer
									mustOK(t, zipReadRange(c, q[0], q[1], &warm))
								}
							}
							var out bytes.Buffer
							out.Grow(int(q[1]))
							var before, after runtime.MemStats
							ma3720Parses.Store(0)
							ma3720Reuse.Store(0)
							runtime.ReadMemStats(&before)
							start := time.Now()
							for _, cache := range fresh {
								env.Cache = cache
								out.Reset()
								mustOK(t, zipReadRange(c, q[0], q[1], &out))
								if !bytes.Equal(out.Bytes(), raw[q[0]:q[0]+q[1]]) {
									t.Fatal("changed exact compressed range")
								}
							}
							ns := time.Since(start).Nanoseconds()
							runtime.ReadMemStats(&after)
							p, u := ma3720Parses.Load(), ma3720Reuse.Load()
							var wantP, wantU int64
							if !warm && shape == 0 {
								if ma3720On {
									wantU = int64(batch)
								} else {
									wantP = int64(batch)
								}
							}
							if p != wantP || u != wantU {
								t.Fatalf("seeker parses=%d reuse=%d want=%d/%d", p, u, wantP, wantU)
							}
							t.Logf("MA3720 price family=%s shape=%d warm=%t r=%d arm=%d ns=%d bytes=%d allocs=%d seekParse=%d reuse=%d", family, shape, warm, r, a, ns, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, p, u)
						}
					}
				}
			}
			t.Log("MA3720 exact: authentic compressed ranges and cold/warm/raw controls")
		})
	}
}
