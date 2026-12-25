package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func stockPCGJump999(hi, lo, mh, ml, ih, il, n uint64) (uint64, uint64) {
	ah, al, ph, pl := uint64(0), uint64(1), uint64(0), uint64(0)
	for ; n > 0; n >>= 1 {
		if n&1 != 0 {
			ah, al = srcMul128(ah, al, mh, ml)
			ph, pl = srcMul128(ph, pl, mh, ml)
			ph, pl = srcAdd128(ph, pl, ih, il)
		}
		th, tl := srcAdd128(mh, ml, 0, 1)
		ih, il = srcMul128(th, tl, ih, il)
		mh, ml = srcMul128(mh, ml, mh, ml)
	}
	hi, lo = srcMul128(ah, al, hi, lo)
	return srcAdd128(hi, lo, ph, pl)
}

// words writes the generator's words from output unit i (a 64-bit word; a block of four for Philox).
func (g *srcSeg) stockWords999(p []byte, i int64) {
	switch s := &g.state; g.gen {
	case srcPCG64:
		hi, lo := stockPCGJump999(s[0], s[1], srcPCGMulHi, srcPCGMulLo, s[2], s[3], uint64(i))
		for ; len(p) >= 8; p = p[8:] {
			hi, lo = srcMul128(hi, lo, srcPCGMulHi, srcPCGMulLo)
			hi, lo = srcAdd128(hi, lo, s[2], s[3])
			binary.LittleEndian.PutUint64(p, bits.RotateLeft64(hi^lo, -int(hi>>58)))
		}
	case srcPCG64DXSM:
		hi, lo := stockPCGJump999(s[0], s[1], 0, srcPCGCheap, s[2], s[3], uint64(i))
		for ; len(p) >= 8; p = p[8:] {
			binary.LittleEndian.PutUint64(p, srcDXSM(hi, lo))
			hi, lo = srcMul128(hi, lo, 0, srcPCGCheap)
			hi, lo = srcAdd128(hi, lo, s[2], s[3])
		}
	case srcPCGGo:
		hi, lo := stockPCGJump999(s[0], s[1], srcPCGMulHi, srcPCGMulLo, s[2], s[3], uint64(i))
		for ; len(p) >= 8; p = p[8:] {
			hi, lo = srcMul128(hi, lo, srcPCGMulHi, srcPCGMulLo)
			hi, lo = srcAdd128(hi, lo, s[2], s[3])
			binary.LittleEndian.PutUint64(p, srcDXSM(hi, lo))
		}
	case srcPhilox:
		c := [4]uint64{s[0], s[1], s[2], s[3]}
		var k uint64
		c[0], k = bits.Add64(c[0], uint64(i), 0)
		c[1], k = bits.Add64(c[1], 0, k)
		c[2], k = bits.Add64(c[2], 0, k)
		c[3] += k
		for ; len(p) >= 32; p = p[32:] {
			srcPhiloxBlock(p[:32], &c, s[4], s[5])
			for j := range c {
				if c[j]++; c[j] != 0 {
					break
				}
			}
		}
	case srcSplitMix:
		z := s[0] + uint64(i)*s[1]
		for ; len(p) >= 8; p = p[8:] {
			z += s[1]
			v := (z ^ z>>30) * 0xbf58476d1ce4e5b9
			v = (v ^ v>>27) * 0x94d049bb133111eb
			binary.LittleEndian.PutUint64(p, v^v>>31)
		}
	}
}

func (g *srcSeg) stockRead999(p []byte, pos int64, states srcStates) error {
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
			g.stockWords999(p, i)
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

func cpu999() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogPCGJump999(t *testing.T) {
	r := rand.New(rand.NewPCG(999, 42))
	for _, mul := range [][2]uint64{{srcPCGMulHi, srcPCGMulLo}, {0, srcPCGCheap}, {7, 19}} {
		offs := []uint64{0, 1, 2, 63, 64, 65, 1 << 31, 1 << 63, ^uint64(0)}
		for i := 0; i < 16384; i++ {
			offs = append(offs, r.Uint64())
		}
		for _, n := range offs {
			hi, lo, ih, il := r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64()
			a, b := stockPCGJump999(hi, lo, mul[0], mul[1], ih, il, n)
			x, y := srcPCGJump(hi, lo, mul[0], mul[1], ih, il, n)
			if a != x || b != y {
				t.Fatal("exact modulo state", mul, n)
			}
		}
	}
	for _, gen := range []byte{srcPCG64, srcPCG64DXSM, srcPCGGo} {
		for _, out := range []byte{srcRaw, srcF4, srcF8} {
			g := srcSeg{kind: srcRandom, gen: gen, out: out, n: 5 << 30, state: [6]uint64{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64() | 1}, low: -1.25, scale: 2.5}
			for _, n := range []int{8, 64, 4096, 65536} {
				count := 512
				if n < 128 {
					count = 8192
				}
				offs := make([]int64, count)
				for i := range offs {
					offs[i] = int64(r.Uint64N(uint64(g.n) - uint64(n)))
				}
				for _, unaligned := range []bool{false, true} {
					b := make([]byte, n)
					a := make([]byte, n)
					for i := range offs {
						offs[i] = offs[i] / 8 * 8
						if unaligned {
							offs[i]++
						}
					}
					methods := []func([]byte, int64, srcStates) error{g.stockRead999, g.read}
					var want [32]byte
					trials := 4
					if os.Getenv("ZEROS3_999_RACE_SMALL") != "" {
						offs = offs[:32]
						trials = 1
					}
					for trial := 0; trial < trials; trial++ {
						for j := range 2 {
							arm := (trial + j) % 2
							runtime.GC()
							var ma, mb runtime.MemStats
							runtime.ReadMemStats(&ma)
							cpu, at := cpu999(), time.Now()
							h := sha256.New()
							for _, off := range offs {
								if e := methods[arm](b, off, nil); e != nil {
									t.Fatal(e)
								}
								h.Write(b)
							}
							c, w := cpu999()-cpu, time.Since(at)
							runtime.ReadMemStats(&mb)
							var sum [32]byte
							copy(sum[:], h.Sum(nil))
							if trial == 0 && j == 0 {
								want = sum
							} else if sum != want {
								t.Fatal("exact timed output", gen, out, n, unaligned)
							}
							t.Logf("jump999 gen=%d out=%d size=%d unaligned=%v trial=%d arm=%d requests=%d cpu_ns=%d wall_ns=%d alloc=%d hash=%x", gen, out, n, unaligned, trial, arm, len(offs), c, w.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, sum)
						}
					}
					for _, off := range offs[:16] {
						e := g.stockRead999(a, off, nil)
						if e != nil {
							t.Fatal(e)
						}
						e = g.read(b, off, nil)
						if e != nil || !bytes.Equal(a, b) {
							t.Fatal("exact full range", e)
						}
					}
				}
			}
		}
	}
}
