package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestMA2086ExactOperationSlab(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus required")
	}
	files := lr651Tar(t, paths[3])
	var names []string
	for k, data := range files {
		if len(data) >= 64<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("need native text fixture")
	}
	sample := files[names[0]]
	const nFrame, litN, copyN = 512, 32 << 10, 256
	src := [][]byte{slices.Clone(sample[:copyN])}
	all := make([]byte, 0, nFrame*(litN+copyN))
	var ops []xdOp
	for i := range nFrame {
		ops = append(ops, xdOp{base: 0, tpos: int64(len(all)), n: copyN})
		all = append(all, src[0]...)
		lit := slices.Clone(sample[(i%2)*litN : (i%2+1)*litN])
		lit[0] ^= byte(i)
		ops = append(ops, xdOp{base: -1, tpos: int64(len(all)), n: litN, lit: lit})
		all = append(all, lit...)
	}
	options := xdEncOpts{span: litN + copyN, coding: true}
	blob, refs, e := xdEncodeOpsPol(df16Srcs(src), ops, all, sha256.Sum256(all), options)
	if e != nil || len(refs) != 1 {
		t.Fatal("valid one-base test", e)
	}
	restored, e := df16EngineDecode(blob, src)
	if e != nil || !bytes.Equal(restored, all) {
		t.Fatal("exact full native restore", e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more || len(h.frames) != nFrame {
		t.Fatal("complete framed envelope required", len(h.frames), e)
	}
	type cache struct {
		fifo             []int
		book, heap, peak int64
		evicts           int
	}
	old, new := cache{}, cache{}
	book, heap := make([]int64, len(h.frames)), make([]int64, len(h.frames))
	packed := make([]int64, len(h.frames))
	slab := make([]int64, len(h.frames))
	insert := func(c *cache, i int, charge []int64) {
		for len(c.fifo) >= 16 && c.book+charge[i] > authServedFrameBytes {
			ev := c.fifo[0]
			c.fifo = c.fifo[1:]
			c.book -= charge[ev]
			c.heap -= heap[ev]
			c.evicts++
		}
		c.fifo = append(c.fifo, i)
		c.book += charge[i]
		c.heap += heap[i]
		c.peak = max(c.peak, c.heap)
	}
	ma2074Count.Store(true)
	defer ma2074Count.Store(false)
	for i, f := range h.frames {
		c := ma2074Codec(f.mode)
		b := ma2074Raw[c][2].Load()
		op, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], nil)
		if e != nil || len(op) == 0 {
			t.Fatal("frame decode", e)
		}
		heap[i] = ma2074Raw[c][2].Load() - b
		book[i] = xdFrameBytes(f, op)
		p := xdCompile(f, op)
		if p == nil {
			t.Fatal("valid program did not compile")
		}
		got := p.ops(nil, f.tpos, f.tpos+f.span, len(op)+1)
		if !reflect.DeepEqual(got, op) {
			t.Fatal("compiled materialization did not preserve operations")
		}
		packed[i] = p.size()
		charged := int64(cap(op)) * 80
		for _, x := range op {
			charged += int64(len(x.lit) + len(x.res))
		}
		slab[i] = heap[i]
		if heap[i]*4 >= charged*5 {
			slab[i] = charged
		}

		if heap[i] <= 0 {
			t.Fatal("must count decoded allocation")
		}
		insert(&old, i, book)
		insert(&new, i, heap)
	}
	t.Logf("MA2086 ledger file=%q frames=%d target=%d envelope=%d budget=%d stock_charge=%d stock_estimated_held=%d stock_evictions=%d stock_peak=%d exact_charge=%d exact_estimated_held=%d exact_evictions=%d exact_peak=%d", names[0], len(h.frames), len(all), len(blob), authServedFrameBytes, old.book, old.heap, old.evicts, old.peak, new.book, new.heap, new.evicts, new.peak)
	type trace struct {
		name  string
		order []int
	}
	var once, both, striped []int
	for i := range h.frames {
		once = append(once, i)
	}
	both = append(both, once...)
	for i := len(h.frames) - 1; i >= 0; i-- {
		both = append(both, i)
	}
	for lo := 0; lo < len(h.frames); lo += 64 {
		for range 3 {
			for i := lo; i < min(lo+64, len(h.frames)); i++ {
				striped = append(striped, i)
			}
		}
	}
	ma2074Count.Store(false)
	type mode struct {
		name           string
		charge, actual []int64
		compact, slab  bool
	}
	modes := []mode{{"compressed-guess", book, heap, false, false}, {"decoded-capacity", heap, heap, false, false}, {"compiled-local-bound", packed, packed, true, false}, {"slab-local-bound", slab, slab, false, true}}
	for _, tape := range []trace{{"forward", once}, {"reverse-repeat", both}, {"striped", striped}} {
		for rep := range 4 {
			for j := range modes {
				m := modes[(rep+j)%len(modes)]
				runtime.GC()
				type entry struct {
					raw []xdOp
					p   *xdProg
				}
				active := map[int]entry{}
				var q []int
				var n, actual, peak int64
				hits, evictions := 0, 0
				base := []authBody{bytes.NewReader(src[0])}
				var x authExecState
				var scratch []xdOp
				buf := make([]byte, 4096)
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				c, start := ma2086CPU(t), time.Now()
				for _, i := range tape.order {
					f := h.frames[i]
					item, ok := active[i]
					if ok {
						hits++
					} else {
						for len(q) >= 16 && n+m.charge[i] > authServedFrameBytes {
							k := q[0]
							q = q[1:]
							delete(active, k)
							n -= m.charge[k]
							actual -= m.actual[k]
							evictions++
						}
						raw, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], nil)
						if e != nil {
							t.Fatal("actual re-decode", e)
						}
						if m.compact {
							item.p = xdCompile(f, raw)
							if item.p == nil {
								t.Fatal("compiled frame")
							}
						} else {
							if m.slab && slab[i] < heap[i] {
								ma2086CompactOps(raw)
							}
							item.raw = raw
						}
						active[i] = item
						q = append(q, i)
						n += m.charge[i]
						actual += m.actual[i]
						peak = max(peak, actual)
					}
					off := f.tpos + 64
					op := item.raw
					if item.p != nil {
						scratch = item.p.ops(scratch[:0], off, off+int64(len(buf)), 32)
						op = scratch
					}
					count, e := x.exec(op, base, buf, off)
					if e != nil || count != len(buf) || !bytes.Equal(buf, all[off:off+int64(len(buf))]) {
						t.Fatalf("executed 4KiB frame %d %d %v", i, count, e)
					}
					clear(scratch)
				}
				cpu, wall := ma2086CPU(t)-c, time.Since(start)
				runtime.ReadMemStats(&b)
				t.Logf("MA2086 row trace=%s policy=%s rep=%d reads=%d hits=%d evictions=%d estimated_peak=%d allocated=%d cpu=%d wall=%d", tape.name, m.name, rep, len(tape.order), hits, evictions, peak, b.TotalAlloc-a.TotalAlloc, cpu, wall.Nanoseconds())
			}
		}
	}

	if old.peak <= authServedFrameBytes || new.peak > authServedFrameBytes || new.evicts == 0 {
		t.Fatal("expected genuine accounting pressure without weakening minimum frame retention")
	}
}

func ma2086CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}

// Re-home data only when its measured retained capacity substantially
// exceeds the exact bytes. The decoded operation array and format stay intact.
func ma2086CompactOps(ops []xdOp) {
	n := 0
	for _, o := range ops {
		n += len(o.lit) + len(o.res)
	}
	d := make([]byte, n)
	at := 0
	for i := range ops {
		o := &ops[i]
		if len(o.lit) > 0 {
			next := at + copy(d[at:], o.lit)
			o.lit = d[at:next:next]
			at = next
		}
		if len(o.res) > 0 {
			next := at + copy(d[at:], o.res)
			o.res = d[at:next:next]
			at = next
		}
	}
}
