package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func (s streamSet) values32_2248() ([]uint32, bool) {
	if s.n < 0 || s.p > 31 || uint64(s.n) > (uint64(math.MaxUint32)+1)>>s.p {
		return nil, false
	}
	out := make([]uint32, 0, s.n)
	var prev uint64
	at, end := 0, 8*len(s.bits)
	v := uint64(0)
	for range s.n {
		for {
			if at >= end {
				return out, false
			}
			one := s.bits[at/8]>>(7-at%8)&1 == 1
			if at++; !one {
				break
			}
			v += 1 << s.p
		}
		if at+int(s.p) > end {
			return out, false
		}
		low := uint64(0)
		for range s.p {
			low = low<<1 | uint64(s.bits[at/8]>>(7-at%8)&1)
			at++
		}
		v += low
		if v > math.MaxUint32 || len(out) > 0 && v < prev {
			return out, false
		}
		prev = v
		out = append(out, uint32(v))
	}
	return out, true
}

func TestBacklogNarrowStateIDFilter2248(t *testing.T) {
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var hashes []uint64
	var hold []uint64
	stop := fmt.Errorf("done")
	e := filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		r := bufio.NewScanner(f)
		r.Buffer(make([]byte, 4096), 1<<20)
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		n := 0
		for r.Scan() {
			n++
			h := streamHash([]byte(fmt.Sprintf("%s:%d", rel, n)))
			if len(hashes) < 1000000 {
				hashes = append(hashes, h)
			} else if len(hold) < 50000 {
				hold = append(hold, h)
			} else {
				return stop
			}
		}
		return r.Err()
	})
	if e != nil && e != stop {
		t.Fatal(e)
	}
	if len(hashes) < 500000 || len(hold) < 1000 {
		t.Fatal("actual corpus", len(hashes), len(hold))
	}
	slices.Sort(hashes)
	hashes = slices.Compact(hashes)
	set, ok := newStreamSet(hashes, 1<<40)
	if !ok {
		t.Fatal("native filter")
	}
	mapv := func(h uint64) uint64 { v, _ := bits.Mul64(h, uint64(set.n)<<set.p); return v }
	var qry []uint64
	for i := 0; i < min(50000, len(hashes)); i++ {
		qry = append(qry, mapv(hashes[(i*7919)%len(hashes)]), mapv(hold[(i*3571)%len(hold)]))
	}
	expectedVals := set.values()
	if len(expectedVals) != set.n {
		t.Fatal("native set")
	}
	expected := make([]bool, len(qry))
	for i, v := range qry {
		_, expected[i] = slices.BinarySearch(expectedVals, v)
	}
	for arm := 0; arm < 2; arm++ {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var vals []uint64
		var narrow []uint32
		if arm == 0 {
			vals = set.values()
		} else {
			narrow, ok = set.values32_2248()
			if !ok || len(narrow) != set.n {
				t.Fatal("narrow actual values")
			}
			for i, v := range narrow {
				if uint64(v) != expectedVals[i] {
					t.Fatal("mapped value identity", i)
				}
			}
		}
		build := time.Since(start)
		runtime.ReadMemStats(&after)
		for rep := 0; rep < 5; rep++ {
			start = time.Now()
			for i, v := range qry {
				var got bool
				if arm == 0 {
					_, got = slices.BinarySearch(vals, v)
				} else if v <= math.MaxUint32 {
					_, got = slices.BinarySearch(narrow, uint32(v))
				}
				if got != expected[i] {
					t.Fatal("mapped membership", arm, i)
				}
			}
			t.Logf("actual IDs=%d encoded=%d arm=%d retained_values=%d build_alloc=%d build=%s point=%s", set.n, len(set.bits), arm, set.n*(8-4*arm), after.TotalAlloc-before.TotalAlloc, build, time.Since(start))
		}
		runtime.KeepAlive(vals)
		runtime.KeepAlive(narrow)
	}
	bad := set
	bad.bits = bad.bits[:len(bad.bits)/2]
	if _, ok := bad.values32_2248(); ok {
		t.Fatal("truncated set accepted")
	}
	// No allocation on impossible narrow range; actual decoder would fall back to uint64.
	wide := streamSet{n: 1 << 23, p: 10, bits: []byte{0}}
	if _, ok := wide.values32_2248(); ok {
		t.Fatal("wide range narrowed")
	}
}
