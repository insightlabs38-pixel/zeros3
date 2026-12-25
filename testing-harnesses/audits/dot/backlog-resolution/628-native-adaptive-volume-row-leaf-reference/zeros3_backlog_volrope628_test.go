package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func volSpliceFast628(rows []volRow, r volRow) []volRow {
	if r.n > 0 && (len(rows) == 0 || rows[len(rows)-1].end() <= r.start) {
		return volAppendRow(rows, r)
	}
	i, _ := slices.BinarySearchFunc(rows, r.start, func(x volRow, b uint64) int {
		if x.end() <= b {
			return -1
		}
		return 1
	})
	j, _ := slices.BinarySearchFunc(rows, r.end(), func(x volRow, b uint64) int {
		if x.start < b {
			return -1
		}
		return 1
	})
	var scratch [5]volRow
	mid := scratch[:0]
	if i > 0 {
		i-- // the row before may join
		mid = append(mid, rows[i])
	}
	if k := i + len(mid); k < j && rows[k].start < r.start {
		mid = volAppendRow(mid, rows[k].part(rows[k].start, r.start))
	}
	mid = volAppendRow(mid, r)
	if j > 0 && rows[j-1].end() > r.end() {
		mid = volAppendRow(mid, rows[j-1].part(r.end(), rows[j-1].end()))
	}
	if j < len(rows) { // and the row after
		mid = volAppendRow(mid, rows[j])
		j++
	}
	return slices.Replace(rows, i, j, mid...)
}

// A bounded-row leaf vector, not a fixed spatial partition. Huge ranges remain
// single rows; existing native row splice and joins are the oracle.
type rope628 struct {
	leaves [][]volRow
	target int
}

func (v *rope628) split(rows []volRow) [][]volRow {
	if len(rows) == 0 {
		return nil
	}
	if len(rows) <= 2*v.target {
		return [][]volRow{rows}
	}
	var out [][]volRow
	for len(rows) > v.target {
		out = append(out, rows[:v.target:v.target])
		rows = rows[v.target:]
	}
	if len(rows) > 0 {
		out = append(out, rows)
	}
	return out
}
func (v *rope628) splice(r volRow) {
	if len(v.leaves) == 0 {
		v.leaves = [][]volRow{{r}}
		return
	}
	i, _ := slices.BinarySearchFunc(v.leaves, r.start, func(x []volRow, b uint64) int {
		if x[len(x)-1].end() < b {
			return -1
		}
		return 1
	})
	j, _ := slices.BinarySearchFunc(v.leaves, r.end(), func(x []volRow, b uint64) int {
		if x[0].start <= b {
			return -1
		}
		return 1
	})
	if i == len(v.leaves) {
		i--
		j = len(v.leaves)
	} else if j <= i {
		j = i + 1
	}
	var rows []volRow
	if j == i+1 {
		rows = v.leaves[i]
	} else {
		n := 0
		for _, x := range v.leaves[i:j] {
			n += len(x)
		}
		rows = make([]volRow, 0, n+2)
		for _, x := range v.leaves[i:j] {
			rows = append(rows, x...)
		}
	}
	rows = volSpliceFast628(rows, r)
	v.leaves = slices.Replace(v.leaves, i, j, v.split(rows)...)
	// Neighbor coalescence is local; preserve exact global row sequence and avoid
	// indefinitely retaining tiny leaf headers after broad range overwrites.
	k := max(0, i-1)
	if k+1 < len(v.leaves) && len(v.leaves[k])+len(v.leaves[k+1]) <= v.target {
		rows := append(v.leaves[k], v.leaves[k+1]...)
		v.leaves = slices.Replace(v.leaves, k, k+2, rows)
	}
}
func (v *rope628) flat() []volRow {
	n := 0
	for _, x := range v.leaves {
		n += len(x)
	}
	r := make([]volRow, 0, n)
	for _, x := range v.leaves {
		r = append(r, x...)
	}
	return r
}
func (v *rope628) find(b uint64) (volRow, bool) {
	i, _ := slices.BinarySearchFunc(v.leaves, b, func(x []volRow, b uint64) int {
		if x[len(x)-1].end() <= b {
			return -1
		}
		return 1
	})
	if i == len(v.leaves) {
		return volRow{}, false
	}
	return volFind(v.leaves[i], b)
}
func edits628(n int, pattern string, data volRow) []volRow {
	out := make([]volRow, 0, n*2)
	rng := rand.New(rand.NewPCG(uint64(n), 628))
	perm := rng.Perm(n)
	for i := 0; i < n; i++ {
		index := i
		if pattern != "ascending" {
			index = perm[i]
		}
		pos := uint64(index) * 4
		var r volRow
		switch i % 3 {
		case 0:
			r = volRow{start: pos, n: 1, kind: volZero}
		case 1:
			r = volRow{start: pos, n: 1, kind: volHole}
		default:
			r = data
			r.start = pos
		}
		out = append(out, r)
	}
	if pattern != "ascending" {
		for i := 0; i < n/2; i++ {
			pos := uint64(rng.IntN(n)) * 4
			span := uint64(rng.IntN(16) + 1)
			r := volRow{start: pos, n: span, kind: volHole}
			if i%2 == 0 {
				r.kind = volZero
			}
			out = append(out, r)
		}
	}
	if pattern == "wide" {
		out = append(out, volRow{start: 1 << 32, n: 1 << 38, kind: volHole}, volRow{start: 1 << 33, n: 1 << 34, kind: volZero}, volRow{start: 1 << 35, n: 1 << 36, kind: volHole})
	}
	return out
}
func TestBacklogVolumeRope628(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_628_TS"), "3.9.10.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	geo := VolumeGeometry{Block: 4096, Fanout: 64}
	root, e := s.VolumeImport(bytes.NewReader(raw), int64(len(raw)), geo)
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.VolumeOpenReader(root.Volume, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := rd.view.rows(0, rd.view.geo.blocks(rd.Size()))
	if e != nil {
		t.Fatal(e)
	}
	rd.Close()
	var source volRow
	for _, r := range rows {
		if r.kind == volData && r.n > 0 {
			source = r.part(r.start, r.start+1)
			break
		}
	}
	if source.kind != volData {
		t.Fatal("actual native data row missing")
	}
	for _, n := range []int{4096, 16384, 65536} {
		for _, pattern := range []string{"ascending", "random", "wide"} {
			t.Run(fmt.Sprintf("%d-%s", n, pattern), func(t *testing.T) {
				edits := edits628(n, pattern, source)
				var expected []volRow
				var exact []volRow
				v := rope628{target: 256}
				// Every checkpoint (not just final) tests exact row vectors and selected lookup.
				for i, r := range edits {
					expected = volSplice(expected, r)
					exact = volSpliceFast628(exact, r)
					v.splice(r)
					if i%257 == 0 || i == len(edits)-1 {
						if !slices.Equal(expected, exact) || !slices.Equal(expected, v.flat()) {
							t.Fatal("exact canonical pending row mismatch", i)
						}
						for _, b := range []uint64{r.start, r.end(), 0, uint64(n) * 2} {
							x, ok := volFind(expected, b)
							y, got := v.find(b)
							if ok != got || ok && x != y {
								t.Fatal("exact lookup", i, b)
							}
						}
					}
				}
				for round := 0; round < 2; round++ {
					for _, arm := range []int{0, 1, 2} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						var got []volRow
						var leaves int
						switch arm {
						case 0:
							for _, r := range edits {
								got = volSplice(got, r)
							}
						case 1:
							for _, r := range edits {
								got = volSpliceFast628(got, r)
							}
						case 2:
							q := rope628{target: 256}
							for _, r := range edits {
								q.splice(r)
							}
							leaves = len(q.leaves)
							got = q.flat()
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&b)
						if !slices.Equal(expected, got) {
							t.Fatal("exact measured pending rows")
						}
						t.Logf("geometry n=%d pattern=%s arm=%d round=%d edits=%d exact_rows=%d leaves=%d wall=%s alloc=%d allocs=%d", n, pattern, arm, round, len(edits), len(got), leaves, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			})
		}
	}
	// Actual ordinary writer pending zero/hole geometry, native commit, reopen,
	// original full body and all data/zero/hole semantics untouched.
	const size = 64 << 20
	r, e := s.VolumeCreate(size, geo)
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	v := rope628{target: 256}
	rng := rand.New(rand.NewPCG(628, 91))
	for i := 0; i < 8192; i++ {
		pos := uint64(rng.IntN(size/4096 - 8))
		span := uint64(rng.IntN(8) + 1)
		k := uint8(volZero)
		if i%2 == 0 {
			k = volHole
			e = w.Discard(int64(pos)*4096, int64(span)*4096)
		} else {
			e = w.WriteZeroes(int64(pos)*4096, int64(span)*4096)
		}
		if e != nil {
			t.Fatal(e)
		}
		v.splice(volRow{start: pos, n: span, kind: k})
		if i%127 == 0 && !slices.Equal(v.flat(), w.pend) {
			t.Fatal("actual native pending state", i)
		}
	}
	if !slices.Equal(v.flat(), w.pend) {
		t.Fatal("actual final pending state")
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	reader, e := s.VolumeOpenReader(head.Volume, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close()
	var ext []VolumeExtent
	if e = reader.Extents(func(x VolumeExtent) error { ext = append(ext, x); return nil }); e != nil {
		t.Fatal(e)
	}
	var expect []VolumeExtent
	for _, x := range v.flat() {
		if x.kind == volZero {
			expect = append(expect, VolumeExtent{Off: int64(x.start) * 4096, Len: int64(x.n) * 4096, Zero: true})
		}
	}
	if !slices.Equal(expect, ext) {
		t.Fatal("exact actual allocated/hole geometry")
	}
	var wg sync.WaitGroup
	for lane := 0; lane < 4; lane++ {
		wg.Add(1)
		go func(lane int) {
			defer wg.Done()
			p := make([]byte, 64<<10)
			for off := int64(lane) * int64(len(p)); off < size; off += 4 * int64(len(p)) {
				n, e := reader.ReadAt(p, off)
				if n != len(p) || e != nil || !volIsZero(p) {
					t.Errorf("actual reopened exact zero content %d %v", off, e)
					return
				}
			}
		}(lane)
	}
	wg.Wait()
	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("actual source/volume deep", e, deep.Issues)
	}
	t.Logf("actual native pending edits=8192 final_rows=%d allocated_extents=%d generation=%d exact_full_bytes=%d deep=true", len(v.flat()), len(ext), head.Gen, size)
}
