package main

import (
	"archive/tar"
	"compress/gzip"
	"container/heap"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type ma2698Input struct {
	tbl     *digestTable
	members []wholeMember
	groups  [][]int32
}

func ma2698Releases(t testing.TB) ma2698Input {
	t.Helper()
	vals := make(map[[32]byte]uint32)
	tbl := &digestTable{}
	out := ma2698Input{tbl: tbl, groups: [][]int32{{0, 1}}}
	for _, name := range []string{"MA2698_CMAKE", "MA2698_CMAKE_B"} {
		f, e := os.Open(os.Getenv(name))
		if e != nil {
			t.Fatal(e)
		}
		z, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		a := tar.NewReader(z)
		var m wholeMember
		for len(m.refs) < 10000 {
			h, e := a.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size >= 16384 {
				continue
			}
			data, e := io.ReadAll(a)
			if e != nil {
				t.Fatal(e)
			}
			d := sha256.Sum256(data)
			q, has := vals[d]
			if !has {
				q = uint32(len(tbl.lens))
				vals[d] = q
				tbl.lens = append(tbl.lens, int64(len(data)))
			}
			m.refs = append(m.refs, q)
		}
		if len(m.refs) < 4000 {
			t.Fatal(len(m.refs))
		}
		z.Close()
		f.Close()
		out.members = append(out.members, m)
	}
	return out
}
func ma2698Fixture(t testing.TB) map[string]ma2698Input {
	out := map[string]ma2698Input{"real-releases": ma2698Releases(t)}
	for _, shape := range []string{"dominant", "varied", "mostly-unique"} {
		n := 512
		if shape == "mostly-unique" {
			n = 1 << 16
		}
		tbl := &digestTable{lens: make([]int64, n)}
		r := rand.New(rand.NewPCG(2698, 89))
		for i := range tbl.lens {
			tbl.lens[i] = 1 + int64(r.IntN(65535))
		}
		in := ma2698Input{tbl: tbl, groups: [][]int32{{0, 1, 2, 3}}}
		for j := 0; j < 4; j++ {
			m := wholeMember{refs: make([]uint32, 1<<15)}
			for i := range m.refs {
				if shape == "dominant" && i%100 != 0 {
					continue
				}
				m.refs[i] = uint32(r.IntN(n))
			}
			in.members = append(in.members, m)
		}
		out[shape] = in
	}
	return out
}
func ma2698Arms() []struct {
	name string
	fn   func(*digestTable, []wholeMember, [][]int32, int64, []int32) *wholePlan
} {
	return []struct {
		name string
		fn   func(*digestTable, []wholeMember, [][]int32, int64, []int32) *wholePlan
	}{
		{"stock", ma2705StockWhole}, {"reap", planWholeGroups},
	}
}
func planSame(a, b *wholePlan) bool {
	return a.peak == b.peak && slices.Equal(a.seqM, b.seqM) && slices.Equal(a.seqR, b.seqR) && slices.Equal(a.reads, b.reads) && slices.Equal(a.uses, b.uses)
}
func TestMA2705ExactNextUseTraces(t *testing.T) {
	for name, in := range ma2698Fixture(t) {
		for _, budget := range []int64{0, 16 << 10, 64 << 10, 1 << 20, 20 << 20} {
			scratch := make([]int32, len(in.tbl.lens))
			want := ma2705StockWhole(in.tbl, in.members, in.groups, budget, scratch)
			for _, arm := range ma2698Arms()[1:] {
				got := arm.fn(in.tbl, in.members, in.groups, budget, scratch)
				if !planSame(got, want) {
					t.Fatal(name, arm.name, budget)
				}
				t.Logf("MA2705 %s bytes=%d arm=%s reads=%d exact", name, budget, arm.name, len(got.reads))
			}
		}
	}
}

var ma2698Plan *wholePlan

func BenchmarkMA2705NextUsePlan(b *testing.B) {
	d := ma2698Fixture(b)
	for _, name := range []string{"real-releases", "dominant", "varied", "mostly-unique"} {
		in := d[name]
		for _, budget := range []int64{64 << 10, 1 << 20, 20 << 20} {
			for _, v := range ma2698Arms() {
				b.Run(fmt.Sprintf("%s/%d/%s", name, budget, v.name), func(b *testing.B) {
					scratch := make([]int32, len(in.tbl.lens))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						ma2698Plan = v.fn(in.tbl, in.members, in.groups, budget, scratch)
					}
				})
			}
		}
	}
}

func ma2705StockWhole(tbl *digestTable, ms []wholeMember, groups [][]int32, budget int64, scratch []int32) *wholePlan {
	nrefs := 0
	for _, g := range groups {
		for _, j := range g {
			nrefs += len(ms[j].refs)
		}
	}
	p := &wholePlan{seqM: make([]uint32, 0, nrefs), seqR: make([]int32, 0, nrefs)}
	seqC := make([]uint32, 0, nrefs)
	type cur struct {
		off int64
		j   int32
		i   int32
	}
	var h []cur // min-heap by (off, j)
	less := func(a, b cur) bool { return a.off < b.off || a.off == b.off && a.j < b.j }
	down := func(i int) {
		for {
			l := 2*i + 1
			if l >= len(h) {
				return
			}
			if r := l + 1; r < len(h) && less(h[r], h[l]) {
				l = r
			}
			if !less(h[l], h[i]) {
				return
			}
			h[i], h[l] = h[l], h[i]
			i = l
		}
	}
	for _, g := range groups {
		h = h[:0]
		for _, j := range g {
			h = append(h, cur{0, j, 0})
		}
		for i := len(h)/2 - 1; i >= 0; i-- {
			down(i)
		}
		for len(h) > 0 {
			c := &h[0]
			m := &ms[c.j]
			ci := m.refs[c.i]
			p.seqM = append(p.seqM, uint32(c.j))
			seqC = append(seqC, ci)
			c.off += tbl.lens[ci]
			if c.i++; int(c.i) == len(m.refs) {
				h[0] = h[len(h)-1]
				h = h[:len(h)-1]
			}
			down(0)
		}
	}
	// next use of the same chunk, for each reference
	const never = math.MaxInt32
	next := make([]int32, len(seqC))
	last := scratch // last position of each chunk, from the end
	for _, c := range seqC {
		last[c] = never
	}
	for q := len(seqC) - 1; q >= 0; q-- {
		c := seqC[q]
		next[q] = last[c]
		last[c] = int32(q)
	}
	// Belady's MIN with a byte budget: keep a read's bytes while its next use is
	// among the nearest; evict the farthest next use first.
	kept := scratch // reuse: read kept for each chunk, or -1
	for _, c := range seqC {
		kept[c] = -1
	}
	defer func() {
		for _, c := range p.reads {
			kept[c] = -1
		}
	}()
	keptNext := make(map[uint32]int32)
	var far wholeFar
	var used int64
	for q, c := range seqC {
		r := kept[c]
		if r < 0 {
			r = int32(len(p.reads))
			p.reads = append(p.reads, c)
			p.uses = append(p.uses, 0)
		}
		p.seqR = append(p.seqR, r)
		p.uses[r]++
		nu := next[q]
		switch {
		case nu == never:
			if kept[c] >= 0 {
				kept[c] = -1
				delete(keptNext, c)
				used -= tbl.lens[c]
			}
		case kept[c] >= 0:
			keptNext[c] = nu
			heap.Push(&far, wholeFarEnt{nu, c})
		case tbl.lens[c] <= budget:
			kept[c] = r
			keptNext[c] = nu
			used += tbl.lens[c]
			heap.Push(&far, wholeFarEnt{nu, c})
			for used > budget {
				e := heap.Pop(&far).(wholeFarEnt)
				if kept[e.c] < 0 || keptNext[e.c] != e.next {
					continue // stale
				}
				kept[e.c] = -1
				delete(keptNext, e.c)
				used -= tbl.lens[e.c]
			}
			p.peak = max(p.peak, used)
		}
	}
	return p
}
