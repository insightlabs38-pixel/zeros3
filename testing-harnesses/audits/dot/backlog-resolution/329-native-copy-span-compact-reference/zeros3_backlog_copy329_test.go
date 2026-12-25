package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

type c329small struct{ pos, n, off, base uint32 }
type c329option struct {
	o     *rgOpt
	small []c329small
	size  int64
	wide  bool
}

func c329make(cs []rgCopy) []c329small {
	if len(cs) < 8 {
		return nil
	}
	for _, p := range cs {
		if p.tpos < 0 || p.n < 0 || p.off < 0 || p.base < 0 || p.tpos > math.MaxUint32 || p.n > math.MaxUint32 || p.off > math.MaxUint32 {
			return nil
		}
	}
	out := make([]c329small, len(cs))
	for i, p := range cs {
		out[i] = c329small{uint32(p.tpos), uint32(p.n), uint32(p.off), uint32(p.base)}
	}
	return out
}
func c329wide(p c329small) rgCopy {
	return rgCopy{int64(p.pos), int64(p.n), int64(p.off), int32(p.base)}
}
func c329first(cs []c329small, a int64) int {
	lo, hi := 0, len(cs)
	for lo < hi {
		m := (lo + hi) / 2
		if int64(cs[m].pos)+int64(cs[m].n) <= a {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}
func c329from(cs []c329small, a int64, h int) int {
	if h > len(cs) || h > 0 && int64(cs[h-1].pos)+int64(cs[h-1].n) > a {
		return c329first(cs, a)
	}
	for i := h; i < min(h+8, len(cs)); i++ {
		if int64(cs[i].pos)+int64(cs[i].n) > a {
			return i
		}
	}
	return h + c329first(cs[h:], a)
}

type c329result struct {
	first, n int
	sum      uint64
}

func c329add(r *c329result, p rgCopy, a, b int64) {
	lo, hi := max(a, p.tpos), min(b, p.tpos+p.n)
	r.n++
	r.sum = r.sum*1099511628211 + uint64(lo) + uint64(hi)<<1 + uint64(p.off+lo-p.tpos)<<2 + uint64(p.base)
}
func c329query(o c329option, a, b int64, h int, compact bool) c329result {
	var r c329result
	if compact && o.small != nil {
		r.first = c329from(o.small, a, h)
		for i := r.first; i < len(o.small) && int64(o.small[i].pos) < b; i++ {
			c329add(&r, c329wide(o.small[i]), a, b)
		}
		return r
	}
	r.first = rgFirstCopyFrom(o.o.copies, a, h)
	for i := r.first; i < len(o.o.copies) && o.o.copies[i].tpos < b; i++ {
		c329add(&r, o.o.copies[i], a, b)
	}
	return r
}
func c329panel(t *testing.T, name string, bodies [][]byte) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i, b := range bodies {
		if _, e = seal199Put(s, "b", fmt.Sprintf("v/%03d", i), b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		t.Logf("family=%s member=%d bytes=%d sha=%x", name, i, len(b), sha256.Sum256(b))
	}
	var graph *rgGraph
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
	report, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || report.Failed != 0 || graph == nil {
		t.Fatal("native planning", e)
	}
	var options []c329option
	var rows, qualRows, qualOpts, totalOpts int
	var original, narrow int64
	var widest int64
	for _, nd := range graph.nodes {
		for _, o := range nd.opts {
			totalOpts++
			if len(o.copies) == 0 {
				continue
			}
			small := c329make(o.copies)
			rows += len(o.copies)
			original += int64(cap(o.copies)) * int64(unsafe.Sizeof(rgCopy{}))
			if small != nil {
				qualOpts++
				qualRows += len(small)
				narrow += int64(cap(small)) * int64(unsafe.Sizeof(c329small{}))
				clone := *o
				clone.copies = make([]rgCopy, len(small))
				for i, c := range small {
					clone.copies[i] = c329wide(c)
					if clone.copies[i] != o.copies[i] {
						t.Fatal("exact span")
					}
				}
				var a, b rgPW
				a.layout(o)
				b.layout(&clone)
				if !bytes.Equal(a.b, b.b) {
					t.Fatal("native option layout serialization changed")
				}
			} else {
				narrow += int64(cap(o.copies)) * int64(unsafe.Sizeof(rgCopy{}))
			}
			widest = max(widest, nd.size)
			options = append(options, c329option{o, small, nd.size, small == nil})
		}
	}
	if len(options) == 0 || qualOpts == 0 {
		t.Fatal("no actual qualifying native copy arrays", name)
	}
	t.Logf("family=%s native_nodes=%d native_options=%d copied_options=%d compact_options=%d copy_rows=%d compact_rows=%d widest=%d original_array_bytes=%d exact_compact_array_bytes=%d hypothetical_extra_slice_bytes=%d plan=%d", name, len(graph.nodes), totalOpts, len(options), qualOpts, rows, qualRows, widest, original, narrow, int64(totalOpts)*int64(unsafe.Sizeof([]c329small{})), report.Planned.Bytes)
	for _, o := range options {
		for i := 0; i < 128; i++ {
			a := int64(i) * max(1, o.size/128)
			if i%2 != 0 {
				a = (int64(i) * 7919 * 131071) % o.size
			}
			length := int64(4096)
			if i%3 == 0 {
				length = 65536
			}
			b := min(o.size, a+length)
			hint := i % (len(o.o.copies) + 1)
			x := c329query(o, a, b, hint, false)
			y := c329query(o, a, b, hint, true)
			if x != y {
				t.Fatal("actual overlap geometry", name, i, x, y)
			}
		}
	}
	for round := 0; round < 3; round++ {
		for arm := 0; arm < 2; arm++ {
			compact := (arm+round)%2 != 0
			at := time.Now()
			var checksum uint64
			for rep := 0; rep < 256; rep++ {
				for _, o := range options {
					h := 0
					for i := 0; i < 128; i++ {
						a := int64(i) * max(1, o.size/128)
						if i%2 != 0 {
							a = (int64(i) * 7919 * 131071) % o.size
						}
						b := min(o.size, a+4096)
						r := c329query(o, a, b, h, compact)
						h = r.first
						checksum += r.sum + uint64(r.n)
					}
				}
			}
			t.Logf("family=%s round=%d compact=%t wall=%s checksum=%x", name, round, compact, time.Since(at), checksum)
		}
	}
	for i, b := range bodies {
		ent, m, e := s.headServed("b", fmt.Sprintf("v/%03d", i))
		if e != nil {
			t.Fatal(e)
		}
		out, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(out, b) {
			t.Fatal("exact native original")
		}
	}
	q, e := s.Verify(true)
	if e != nil || !q.OK() {
		t.Fatal("native deep", e, q.Issues)
	}
}
func TestBacklogCopy329(t *testing.T) {
	r := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(r, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	t.Run("source", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "8ac0aa78d7a14b41367e2120a29530ae62e2fdc3"} {
			b = append(b, read("wholetrace47/corpus/"+id+".go.txt"))
		}
		c329panel(t, "source", b)
	})
	t.Run("elf", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"6a8f18084021014b79f5b379c56c77554baa746e", "f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185"} {
			p := read("exe71/" + id + "/zeros3")
			b = append(b, bytes.Clone(p[1<<20:9<<20]))
		}
		c329panel(t, "elf", b)
	})
	t.Run("crd", func(t *testing.T) {
		var b [][]byte
		for _, id := range []string{"01", "02", "03", "05"} {
			b = append(b, p316Dir(t, filepath.Join(r, "ref72-structured/gateway-crd", id), ".yaml"))
		}
		c329panel(t, "crd", b)
	})
}
