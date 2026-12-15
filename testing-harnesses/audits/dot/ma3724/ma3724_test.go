package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

var ma3724Mode int
var ma3724Parses, ma3724StockCharge, ma3724BackingCharge atomic.Int64

const (
	ma3724UnitHeaderBytes = int64(unsafe.Sizeof([]byte(nil)))
	ma3724SegmentBytes    = int64(unsafe.Sizeof(zipSeg{}))
)

func TestMA3724ZipCacheCost(t *testing.T) {
	defer func() { ma3724Mode = 0 }()
	type fixture struct {
		label         string
		data          []byte
		env           *repEnv
		c             *repCall
		off, n        int64
		old, est, pre int64
	}
	fs := make([]fixture, 0, 2)
	for _, family := range []string{"pydantic-core", "sqlglot"} {
		raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
		mustOK(t, e)
		l := newAuthLab(t)
		env, c, _, done := f34ZipCall(t, l, "wheel", raw)
		defer done()
		env.Cache = nil
		ma3724Mode = 0
		s, e := zipParse(c)
		mustOK(t, e)
		a, b := ma3724StockCharge.Load(), ma3724BackingCharge.Load()
		ma3724Mode = 2
		_, e = zipParse(c)
		mustOK(t, e)
		p := ma3724BackingCharge.Load()
		if p > b {
			t.Fatal("exact unit array capacity was larger")
		}
		k := -1
		for i, x := range s {
			if len(x.units) > 1 && len(x.index) > 0 && (k < 0 || x.outLen > s[k].outLen) {
				k = i
			}
		}
		if k < 0 {
			t.Fatal("failed to detect indexed entry")
		}
		q := s[k]
		fs = append(fs, fixture{family, raw, env, c, q.out + q.outLen/3, min(4096, q.outLen/4), a, b, p})
		t.Logf("MA3724 footprint family=%s tableStock=%d tableBacking=%d reservedBacking=%d", family, a, b, p)
	}
	round, repeat := 5, 6
	if os.Getenv("MA3724_RACE") == "1" {
		round, repeat = 1, 2
	}
	var quotes []int64
	for _, f := range fs {
		quotes = append(quotes, 4*f.old, 4*f.pre, 4*f.est)
	}
	for _, cap := range []int64{slices.Min(quotes), slices.Max(quotes), 32 << 20} {
		for r := 0; r < round; r++ {
			arms := []int{0, 1, 2, 3}
			if r%2 == 1 {
				arms = []int{3, 2, 1, 0}
			}
			for _, a := range arms {
				ma3724Mode = a % 3
				cache := newRepReadCache(cap)
				for _, f := range fs {
					f.env.Cache = cache
				}
				var out bytes.Buffer
				out.Grow(4096)
				ma3724Parses.Store(0)
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start := time.Now()
				for range repeat {
					for _, f := range fs {
						out.Reset()
						mustOK(t, zipReadRange(f.c, f.off, f.n, &out))
						if !bytes.Equal(out.Bytes(), f.data[f.off:f.off+f.n]) {
							t.Fatal("verified zip range altered")
						}
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&y)
				admitted := 0
				for _, f := range fs {
					if _, ok := cache.derived[f.c.ID]; ok {
						admitted++
					}
				}
				if cap == 32<<20 && (admitted != 2 || ma3724Parses.Load() != 2) {
					t.Fatal("warm headroom control did not settle")
				}
				t.Logf("MA3724 price cap=%d r=%d arm=%d ns=%d bytes=%d allocs=%d tables=%d parses=%d", cap, r, a, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, admitted, ma3724Parses.Load())
			}
		}
	}
	t.Log("MA3724 exact: authentic compressed range parity across admission boundaries")
}
