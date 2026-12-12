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

func TestLR676BatchCompactTier(t *testing.T) {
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
	t.Logf("LR676 ledger file=%q frames=%d target=%d envelope=%d budget=%d stock_charge=%d stock_estimated_held=%d stock_evictions=%d stock_peak=%d exact_charge=%d exact_estimated_held=%d exact_evictions=%d exact_peak=%d", names[0], len(h.frames), len(all), len(blob), authServedFrameBytes, old.book, old.heap, old.evicts, old.peak, new.book, new.heap, new.evicts, new.peak)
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
		name       string
		requireHit bool
		promote    bool
	}
	modes := []mode{{"exact-raw", false, false}, {"pressure-batch", false, true}, {"pressure-batch-prior-hit", true, true}}
	// The bounded working set sits between the raw and compact frame
	// capacities in the pressure fixture. Alternate direction to provide
	// observed repeat evidence instead of relying on perfect future knowledge.
	var bounded []int
	const set = 220
	for pass := range 4 {
		if pass%2 == 0 {
			for i := range set {
				bounded = append(bounded, i)
			}
		} else {
			for i := set - 1; i >= 0; i-- {
				bounded = append(bounded, i)
			}
		}
	}
	for _, tape := range []trace{{"forward", once}, {"reverse-repeat", both}, {"striped", striped}, {"bounded-repeat", bounded}} {
		for rep := range 4 {
			for j := range modes {
				m := modes[(rep+j)%len(modes)]
				runtime.GC()
				type entry struct {
					raw             []xdOp
					charge          int64
					used, compacted bool
				}
				var fifo []int
				active := map[int]entry{}
				hits, evicts, shrinks := 0, 0, 0
				var held, peak int64
				base := []authBody{bytes.NewReader(src[0])}
				var x authExecState
				out := make([]byte, 4096)
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu0, now := ma2086CPU(t), time.Now()
				for _, i := range tape.order {
					f := h.frames[i]
					item, ok := active[i]
					if ok {
						hits++
						item.used = true
						active[i] = item
					} else {
						for len(fifo) >= 16 && held+heap[i] > authServedFrameBytes {
							k := fifo[0]
							old := active[k]
							if m.promote {
								need := held + heap[i] - authServedFrameBytes
								var chosen [4]int
								count := 0
								gain := int64(0)
								for _, id := range fifo[:min(8, len(fifo))] {
									victim := active[id]
									if victim.compacted || m.requireHit && !victim.used || slab[id] >= victim.charge {
										continue
									}
									chosen[count] = id
									count++
									gain += victim.charge - slab[id]
									if gain >= need || count == len(chosen) {
										break
									}
								}
								if gain >= need {
									for _, id := range chosen[:count] {
										victim := active[id]
										ma2086CompactOps(victim.raw)
										held -= victim.charge - slab[id]
										victim.charge, victim.compacted = slab[id], true
										active[id] = victim
										shrinks++
									}
									break
								}
							}
							held -= old.charge
							fifo = fifo[1:]
							delete(active, k)
							evicts++
						}
						raw, e := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], nil)
						if e != nil {
							t.Fatal(e)
						}
						item = entry{raw: raw, charge: heap[i]}
						active[i] = item
						fifo = append(fifo, i)
						held += heap[i]
						peak = max(peak, held)
					}
					off := f.tpos + 64
					got, e := x.exec(item.raw, base, out, off)
					if e != nil || got != len(out) || !bytes.Equal(out, all[off:off+int64(len(out))]) {
						t.Fatal("verified signed-equivalent bytes", i, e)
					}
				}
				cpu, wall := ma2086CPU(t)-cpu0, time.Since(now)
				runtime.ReadMemStats(&b)
				t.Logf("LR676 row trace=%s mode=%s rep=%d reads=%d hits=%d evicts=%d compacted=%d peak=%d allocated=%d cpu=%d wall=%d", tape.name, m.name, rep, len(tape.order), hits, evicts, shrinks, peak, b.TotalAlloc-a.TotalAlloc, cpu, wall.Nanoseconds())
				if peak > authServedFrameBytes {
					t.Fatal("must stay in the same soft budget for these smaller frames", peak)
				}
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
