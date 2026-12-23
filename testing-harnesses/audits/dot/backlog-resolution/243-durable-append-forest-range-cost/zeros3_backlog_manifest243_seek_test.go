package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

type forest243Row struct {
	sum         [32]byte
	size, inner uint64
}
type forest243Query struct {
	root int
	off  uint64
}
type forest243Read struct {
	s           *Store
	nodes       map[[32]byte][]byte
	used, bytes int64
	calls       int
}

func (r *forest243Read) get(id [32]byte) ([]byte, error) {
	if b, ok := r.nodes[id]; ok {
		return b, nil
	}
	b, e := r.s.casRead(id)
	if e != nil {
		return nil, e
	}
	r.calls++
	r.bytes += int64(len(b))
	if r.nodes != nil && r.used+int64(len(b)) <= 256<<10 {
		r.nodes[id] = b
		r.used += int64(len(b))
	}
	return b, nil
}
func forest243Seek(p *backlog192Store, r backlog192Root, off uint64) (forest243Row, error) {
	if off >= r.size {
		return forest243Row{}, fmt.Errorf("outside root")
	}
	var link backlog192Link
	found := false
	for _, ls := range [][]backlog192Link{r.sealed, r.tail} {
		for _, x := range ls {
			if off < x.size {
				link = x
				found = true
				break
			}
			off -= x.size
		}
		if found {
			break
		}
	}
	if !found {
		return forest243Row{}, fmt.Errorf("root coverage")
	}
	for link.level > 0 {
		b, e := p.load(link)
		if e != nil {
			return forest243Row{}, e
		}
		a, c, e := p.children(link, b)
		if e != nil {
			return forest243Row{}, e
		}
		if off < a.size {
			link = a
		} else {
			off -= a.size
			link = c
		}
	}
	raw, e := p.load(link)
	if e != nil {
		return forest243Row{}, e
	}
	if len(raw) < 3 || raw[0] != 'L' {
		return forest243Row{}, fmt.Errorf("leaf")
	}
	n := int(binary.LittleEndian.Uint16(raw[1:3]))
	if n <= 0 || n > r.width || uint64(n) != link.rows || len(raw) != 3+36*n {
		return forest243Row{}, fmt.Errorf("leaf geometry")
	}
	var total uint64
	var out forest243Row
	found = false
	// All lengths in the leaf are checked, not just the selected row.
	for i := 0; i < n; i++ {
		q := raw[3+36*i:]
		sz := uint64(binary.LittleEndian.Uint32(q[32:]))
		if total > math.MaxInt64-sz {
			return forest243Row{}, fmt.Errorf("leaf overflow")
		}
		if !found && off >= total && off-total < sz {
			copy(out.sum[:], q[:32])
			out.size = sz
			out.inner = off - total
			found = true
		}
		total += sz
	}
	if !found || total != link.size {
		return forest243Row{}, fmt.Errorf("leaf aggregate")
	}
	return out, nil
}
func forest243Stock(sm *servedManifest, off uint64) (forest243Row, error) {
	if off >= uint64(sm.man.TotalLength) {
		return forest243Row{}, fmt.Errorf("outside manifest")
	}
	i := sm.locate(int64(off))
	if i >= sm.chunkCount() {
		return forest243Row{}, fmt.Errorf("stock coverage")
	}
	return forest243Row{sm.sum(i), uint64(sm.length(i)), off - uint64(sm.start(i))}, nil
}
func forest243ReadPanel(t *testing.T, stock, forest *Store, receipts []forest243Receipt, size int, fam string) {
	t.Helper()
	rng := rand.New(rand.NewPCG(243, 23))
	for _, warm := range []bool{false, true} {
		qs := make([]forest243Query, 128)
		for i := range qs {
			idx := rng.IntN(len(receipts))
			if warm {
				idx = len(receipts) - 1
			}
			qs[i] = forest243Query{idx, rng.Uint64N(uint64(size))}
		}
		oracle := make([]forest243Row, len(qs))
		for i, q := range qs {
			rec := receipts[q.root]
			raw, e := stock.casRead(rec.Manifest)
			if e != nil {
				t.Fatal(e)
			}
			sm, e := parseServedManifest(raw, "reference", rec.Manifest)
			if e != nil {
				t.Fatal(e)
			}
			oracle[i], e = forest243Stock(sm, q.off)
			if e != nil {
				t.Fatal(e)
			}
		}
		for rep := 0; rep < 4; rep++ {
			for _, isForest := range []bool{rep%2 == 1, rep%2 == 0} {
				read := &forest243Read{s: stock}
				if isForest {
					read.s = forest
				}
				var p backlog192Store
				p.durableLoad = read.get
				var hotStock *servedManifest
				var hotForest backlog192Root
				if warm {
					rec := receipts[len(receipts)-1]
					if isForest {
						read.nodes = make(map[[32]byte][]byte)
						raw, e := read.get(rec.Root)
						if e != nil {
							t.Fatal(e)
						}
						hotForest, e = backlog192DecodeRoot(raw, rec.Root)
						if e != nil {
							t.Fatal(e)
						}
						for i, q := range qs {
							got, e := forest243Seek(&p, hotForest, q.off)
							if e != nil || got != oracle[i] {
								t.Fatal("warm forest", e)
							}
						}
					} else {
						raw, e := read.get(rec.Manifest)
						if e != nil {
							t.Fatal(e)
						}
						hotStock, e = parseServedManifest(raw, "reference", rec.Manifest)
						if e != nil {
							t.Fatal(e)
						}
					}
				}
				read.calls, read.bytes = 0, 0
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for i, q := range qs {
					rec := receipts[q.root]
					var got forest243Row
					var e error
					if isForest {
						r := hotForest
						if !warm {
							raw, e := read.get(rec.Root)
							if e != nil {
								t.Fatal(e)
							}
							r, e = backlog192DecodeRoot(raw, rec.Root)
							if e != nil {
								t.Fatal(e)
							}
						}
						got, e = forest243Seek(&p, r, q.off)
					} else {
						sm := hotStock
						if !warm {
							raw, e := read.get(rec.Manifest)
							if e != nil {
								t.Fatal(e)
							}
							sm, e = parseServedManifest(raw, "reference", rec.Manifest)
							if e != nil {
								t.Fatal(e)
							}
						}
						got, e = forest243Stock(sm, q.off)
					}
					if e != nil || got != oracle[i] {
						t.Fatal("exact row", i, e)
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				retained := read.used
				if warm && !isForest {
					retained = hotStock.cost
				}
				t.Logf("family=%s size=%d rep=%d forest=%t warm=%t queries=%d calls=%d requested_bytes=%d retained=%d wall=%s alloc=%d", fam, size, rep, isForest, warm, len(qs), read.calls, read.bytes, retained, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
