package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type setMark2242 struct {
	at         int
	prev, last uint64
	count      int
}
type sparseSet2242 struct {
	set   streamSet
	marks []setMark2242
	step  int
}

func nextMapped2242(s streamSet, at *int, v *uint64) bool {
	end := len(s.bits) * 8
	for {
		if *at >= end {
			return false
		}
		// Count consecutive unary one bits within the current byte.
		j := *at % 8
		b := s.bits[*at/8] << uint(j)
		n := min(bits.LeadingZeros8(^b), 8-j)
		*v += uint64(n) << s.p
		*at += n
		if n < 8-j {
			*at++
			break
		}
	}
	if *at+int(s.p) > end {
		return false
	}
	var low uint64
	left := int(s.p)
	for left > 0 {
		j := *at % 8
		k := min(left, 8-j)
		b := uint64(s.bits[*at/8])
		low = low<<k | ((b >> uint(8-j-k)) & ((1 << k) - 1))
		*at += k
		left -= k
	}
	*v += low
	return true
}
func makeSparse2242(s streamSet, step int) (*sparseSet2242, bool) {
	if step <= 0 {
		return nil, false
	}
	x := &sparseSet2242{set: s, step: step}
	var v uint64
	at := 0
	for i := 0; i < s.n; {
		m := setMark2242{at: at, prev: v, count: min(step, s.n-i)}
		for range m.count {
			if !nextMapped2242(s, &at, &v) {
				return nil, false
			}
		}
		m.last = v
		x.marks = append(x.marks, m)
		i += m.count
	}
	return x, true
}
func (s *sparseSet2242) group(v uint64) int {
	i, _ := slices.BinarySearchFunc(s.marks, v, func(m setMark2242, q uint64) int {
		if m.last < q {
			return -1
		}
		if m.last > q {
			return 1
		}
		return 0
	})
	return i
}
func (s *sparseSet2242) has(v uint64) bool {
	i := s.group(v)
	if i >= len(s.marks) {
		return false
	}
	m := s.marks[i]
	at, x := m.at, m.prev
	for range m.count {
		if !nextMapped2242(s.set, &at, &x) {
			return false
		}
		if x >= v {
			return x == v
		}
	}
	return false
}
func (s *sparseSet2242) batch(q []uint64) []bool {
	type req struct {
		v uint64
		i int
	}
	r := make([]req, len(q))
	out := make([]bool, len(q))
	for i, v := range q {
		r[i] = req{v, i}
	}
	slices.SortFunc(r, func(a, b req) int {
		if a.v < b.v {
			return -1
		}
		if a.v > b.v {
			return 1
		}
		return 0
	})
	lastGroup := -1
	var at, left int
	var v uint64
	ready := false
	for _, z := range r {
		g := s.group(z.v)
		if g >= len(s.marks) {
			continue
		}
		if g != lastGroup {
			m := s.marks[g]
			at, left, v = m.at, m.count, m.prev
			ready = false
			lastGroup = g
		}
		for left > 0 && (!ready || v < z.v) {
			if !nextMapped2242(s.set, &at, &v) {
				left = 0
				ready = false
				break
			}
			left--
			ready = true
		}
		out[z.i] = ready && v == z.v
	}
	return out
}
func TestBacklogSparseStateIDFilter2242(t *testing.T) {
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
	for _, step := range []int{0, 16, 64, 256, 1024} {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var sparse *sparseSet2242
		var vals []uint64
		if step == 0 {
			vals = set.values()
		} else {
			sparse, ok = makeSparse2242(set, step)
			if !ok {
				t.Fatal("directory")
			}
		}
		build := time.Since(start)
		runtime.ReadMemStats(&after)
		for n := 0; n < 3; n++ {
			start = time.Now()
			for i, v := range qry {
				var got bool
				if step == 0 {
					_, got = slices.BinarySearch(vals, v)
				} else {
					got = sparse.has(v)
				}
				if got != expected[i] {
					t.Fatal("actual exact mapped membership", step, i)
				}
			}
			point := time.Since(start)
			var batch time.Duration
			if step != 0 {
				start = time.Now()
				for at := 0; at < len(qry); at += 1024 {
					z := min(len(qry), at+1024)
					got := sparse.batch(qry[at:z])
					for i, v := range got {
						if v != expected[at+i] {
							t.Fatal("actual batch", step, at+i)
						}
					}
				}
				batch = time.Since(start)
			}
			marks := 0
			if sparse != nil {
				marks = len(sparse.marks)
			}
			t.Logf("actual ids=%d encoded=%d queries=%d step=%d marks=%d build_alloc=%d build=%s point=%s batch=%s", set.n, len(set.bits), len(qry), step, marks, after.TotalAlloc-before.TotalAlloc, build, point, batch)
		}
		runtime.KeepAlive(vals)
		runtime.KeepAlive(sparse)
	}
	// Same truncated decoder boundary: sparse and current both refuse too-short representation.
	bad := set
	bad.bits = bytes.Clone(set.bits[:len(set.bits)/2])
	if len(bad.values()) == bad.n {
		t.Fatal("native truncated control")
	}
	if _, ok := makeSparse2242(bad, 64); ok {
		t.Fatal("sparse truncated control")
	}
}
