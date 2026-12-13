package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

func (h *wholeFar) pushTyped(e wholeFarEnt) {
	p := *h
	p = append(p, e)
	for j := len(p) - 1; j > 0; {
		i := (j - 1) / 2
		if p[i].next >= p[j].next {
			break
		}
		p[i], p[j] = p[j], p[i]
		j = i
	}
	*h = p
}
func (h *wholeFar) popTyped() wholeFarEnt {
	p := *h
	top := p[0]
	p[0] = p[len(p)-1]
	p = p[:len(p)-1]
	for i := 0; 2*i+1 < len(p); {
		j := 2*i + 1
		if j+1 < len(p) && p[j+1].next > p[j].next {
			j++
		}
		if p[i].next >= p[j].next {
			break
		}
		p[i], p[j] = p[j], p[i]
		i = j
	}
	*h = p
	return top
}

type indexFar struct {
	h  []wholeFarEnt
	at map[uint32]int
}

func (h *indexFar) swap(i, j int) {
	h.h[i], h.h[j] = h.h[j], h.h[i]
	h.at[h.h[i].c] = i
	h.at[h.h[j].c] = j
}
func (h *indexFar) up(j int) {
	for j > 0 {
		i := (j - 1) / 2
		if h.h[i].next >= h.h[j].next {
			return
		}
		h.swap(i, j)
		j = i
	}
}
func (h *indexFar) down(i int) {
	for 2*i+1 < len(h.h) {
		j := 2*i + 1
		if j+1 < len(h.h) && h.h[j+1].next > h.h[j].next {
			j++
		}
		if h.h[i].next >= h.h[j].next {
			return
		}
		h.swap(i, j)
		i = j
	}
}
func (h *indexFar) push(e wholeFarEnt) {
	h.at[e.c] = len(h.h)
	h.h = append(h.h, e)
	h.up(len(h.h) - 1)
}
func (h *indexFar) remove(i int) wholeFarEnt {
	e := h.h[i]
	last := len(h.h) - 1
	if i != last {
		h.swap(i, last)
	}
	h.h = h.h[:last]
	delete(h.at, e.c)
	if i < last {
		if i > 0 && h.h[i].next > h.h[(i-1)/2].next {
			h.up(i)
		} else {
			h.down(i)
		}
	}
	return e
}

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
		{"stock", stockWhole}, {"reap", reapedWhole}, {"index", indexedWhole},
	}
}
func planSame(a, b *wholePlan) bool {
	return a.peak == b.peak && slices.Equal(a.seqM, b.seqM) && slices.Equal(a.seqR, b.seqR) && slices.Equal(a.reads, b.reads) && slices.Equal(a.uses, b.uses)
}
func TestMA2698ExactNextUseTraces(t *testing.T) {
	for name, in := range ma2698Fixture(t) {
		for _, budget := range []int64{0, 16 << 10, 64 << 10, 1 << 20, 20 << 20} {
			scratch := make([]int32, len(in.tbl.lens))
			want := stockWhole(in.tbl, in.members, in.groups, budget, scratch)
			for _, arm := range ma2698Arms()[1:] {
				got := arm.fn(in.tbl, in.members, in.groups, budget, scratch)
				if !planSame(got, want) {
					t.Fatal(name, arm.name, budget)
				}
				t.Logf("MA2698 %s bytes=%d arm=%s exact reads=%d heap_stock=%d heap_new=%d", name, budget, arm.name, len(got.reads), want.heapPeak, got.heapPeak)
			}
		}
	}
}

var ma2698Plan *wholePlan

func BenchmarkMA2698NextUsePlan(b *testing.B) {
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
