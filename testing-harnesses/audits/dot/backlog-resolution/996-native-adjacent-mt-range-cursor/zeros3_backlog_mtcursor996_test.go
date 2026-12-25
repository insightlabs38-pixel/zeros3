package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func (g *srcSeg) stockRead996(p []byte, pos int64, states srcStates) error {
	if g.kind == srcLiteral {
		copy(p, g.lit[pos:])
		return nil
	}
	unit := int64(8) // what one step of the filler writes
	switch {
	case g.kind == srcTable:
		unit = int64(len(g.lit))
	case g.gen == srcPhilox:
		unit = 32
	}
	// Whole units go straight to p; a partial one at either end goes through a scratch unit.
	fill := func(p []byte, i int64) error {
		switch {
		case g.kind == srcTable:
			g.table(p, i)
		case g.gen == srcMT19937:
			if err := g.twister(p, i, states); err != nil {
				return err
			}
		default:
			g.words(p, i)
		}
		if g.kind == srcRandom {
			g.shape(p)
		}
		return nil
	}
	i, skip := pos/unit, pos%unit
	if skip != 0 || int64(len(p)) < unit {
		tmp := make([]byte, unit)
		if err := fill(tmp, i); err != nil {
			return err
		}
		n := copy(p, tmp[skip:])
		p, i = p[n:], i+1
	}
	whole := int64(len(p)) / unit * unit
	if whole > 0 {
		if err := fill(p[:whole], i); err != nil {
			return err
		}
	}
	if p = p[whole:]; len(p) > 0 {
		tmp := make([]byte, unit)
		if err := fill(tmp, i+whole/unit); err != nil {
			return err
		}
		copy(p, tmp)
	}
	return nil
}

func cpu996() int64 {
	var q syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &q)
	return q.Utime.Nano() + q.Stime.Nano()
}
func TestBacklogMTCursor996(t *testing.T) {
	size := 16 << 20
	if os.Getenv("ZEROS3_996_RACE_SMALL") != "" {
		size = 4 << 20
	}
	m := new([srcMTWords]uint32)
	m[0] = 5489
	for i := 1; i < srcMTWords; i++ {
		x := m[i-1]
		m[i] = 1812433253*(x^(x>>30)) + uint32(i)
	}
	r := rand.New(rand.NewSource(996))
	for _, mtPos := range []int{0, 1, 623, 624} {
		for _, out := range []byte{srcRaw, srcF4, srcF8} {
			g := srcSeg{kind: srcRandom, gen: srcMT19937, out: out, n: int64(size), mt: m, mtPos: mtPos, scale: 2.5, low: -1.25}
			recipe := srcRecipe{segs: []srcSeg{g}, size: int64(size)}
			var parts [][]byte
			if e := recipe.checkpoints(func() error { return nil }, func(p []byte) error { parts = append(parts, slices.Clone(p)); return nil }); e != nil {
				t.Fatal(e)
			}
			readState := func(first int, k int64, st *[srcMTWords]uint32) error {
				return srcLoadState(parts[first+int(k/srcMTPerPart)], k%srcMTPerPart, st)
			}
			full := make([]byte, size)
			if e := g.stockRead996(full, 0, readState); e != nil {
				t.Fatal(e)
			}
			// Exact random ranges and explicit twist/checkpoint boundaries.
			var ranges [][2]int
			for i := 0; i < 384; i++ {
				n := 1 + r.Intn(8192)
				off := r.Intn(size - n)
				ranges = append(ranges, [2]int{off, n})
			}
			for _, o := range []int{0, 1, 7, 8, 2496, 524160, 1048320, size - 8192} {
				for delta := -9; delta <= 9; delta++ {
					off := o + delta
					if off >= 0 && off+4111 <= size {
						ranges = append(ranges, [2]int{off, 4111})
					}
				}
			}
			for _, rg := range ranges {
				a, b := make([]byte, rg[1]), make([]byte, rg[1])
				var calls1, calls2 []int64
				one := func(first int, k int64, st *[srcMTWords]uint32) error {
					calls1 = append(calls1, k)
					return readState(first, k, st)
				}
				two := func(first int, k int64, st *[srcMTWords]uint32) error {
					calls2 = append(calls2, k)
					return readState(first, k, st)
				}
				if e := g.stockRead996(a, int64(rg[0]), one); e != nil {
					t.Fatal(e)
				}
				if e := g.read(b, int64(rg[0]), two); e != nil || !bytes.Equal(a, b) || !bytes.Equal(b, full[rg[0]:rg[0]+rg[1]]) || !slices.Equal(calls1, calls2) {
					t.Fatal("exact output/checkpoint calls", mtPos, out, rg, e, calls1, calls2)
				}
			}
			// For repeat callbacks that return alternate owned state, preserve original
			// result rather than silently substituting cursor continuation.
			for _, off := range []int64{524160 + 125, 1048320 + 3} {
				a, b := make([]byte, 4101), make([]byte, 4101)
				varying := func() srcStates {
					n := 0
					return func(first int, k int64, st *[srcMTWords]uint32) error {
						if e := readState(first, k, st); e != nil {
							return e
						}
						n++
						st[1] ^= uint32(n)
						return nil
					}
				}
				if e := g.stockRead996(a, off, varying()); e != nil {
					t.Fatal(e)
				}
				if e := g.read(b, off, varying()); e != nil || !bytes.Equal(a, b) {
					t.Fatal("independent returned-state consistency", e)
				}
				err995 := fmt.Errorf("owned fixture state interruption")
				failing := func() srcStates {
					n := 0
					return func(first int, k int64, st *[srcMTWords]uint32) error {
						n++
						if n == 2 {
							return err995
						}
						return readState(first, k, st)
					}
				}
				e1, e2 := g.stockRead996(a, off, failing()), g.read(b, off, failing())
				if e1 != e2 || !bytes.Equal(a, b) {
					t.Fatal("checkpoint callback result", e1, e2)
				}
			}
			// One seed position for repeated rotated timing; all three output shapes.
			if mtPos != 623 || os.Getenv("ZEROS3_996_RACE_SMALL") != "" {
				continue
			}
			for _, n := range []int{4096, 65536} {
				for _, unaligned := range []bool{false, true} {
					offs := make([]int64, 128)
					for i := range offs {
						o := int64(r.Intn(size - n - 8))
						offs[i] = o / 8 * 8
						if unaligned {
							offs[i]++
						}
					}
					b := make([]byte, n)
					methods := []func([]byte, int64, srcStates) error{g.stockRead996, g.read}
					for trial := 0; trial < 4; trial++ {
						for j := range 2 {
							arm := (trial + j) % 2
							runtime.GC()
							var ma, mb runtime.MemStats
							runtime.ReadMemStats(&ma)
							cpu, at := cpu996(), time.Now()
							h := sha256.New()
							for _, off := range offs {
								if e := methods[arm](b, off, readState); e != nil {
									t.Fatal(e)
								}
								h.Write(b)
								if !bytes.Equal(b, full[off:off+int64(n)]) {
									t.Fatal("timed exact")
								}
							}
							c, w := cpu996()-cpu, time.Since(at)
							runtime.ReadMemStats(&mb)
							t.Logf("cursor996 out=%d size=%d unaligned=%v trial=%d arm=%d cpu_ns=%d wall_ns=%d alloc=%d hash=%x", out, n, unaligned, trial, arm, c, w.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, h.Sum(nil))
						}
					}
				}
			}
		}
	}
}
