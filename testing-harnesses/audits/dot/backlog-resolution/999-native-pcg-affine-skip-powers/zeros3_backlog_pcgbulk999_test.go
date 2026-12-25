package main

import (
	"crypto/sha256"
	"math/rand/v2"
	"runtime"
	"testing"
	"time"
)

func TestBacklogPCGBulk999(t *testing.T) {
	r := rand.New(rand.NewPCG(999, 1004))
	for _, gen := range []byte{srcPCG64, srcPCG64DXSM, srcPCGGo} {
		for _, out := range []byte{srcRaw, srcF4, srcF8} {
			g := srcSeg{kind: srcRandom, gen: gen, out: out, n: 5 << 30, state: [6]uint64{r.Uint64(), r.Uint64(), r.Uint64(), r.Uint64() | 1}, low: -1.25, scale: 2.5}
			for _, unaligned := range []bool{false, true} {
				b := make([]byte, 4096)
				offs := make([]int64, 1024)
				for i := range offs {
					offs[i] = int64(r.Uint64N(uint64(g.n)-4096)) / 8 * 8
					if unaligned {
						offs[i]++
					}
				}
				methods := []func([]byte, int64, srcStates) error{g.stockRead999, g.read}
				var want [32]byte
				first := true
				for trial := 0; trial < 12; trial++ {
					for j := range 4 {
						// Two paired A/B and A/A arms per trial; rotate position independent of data.
						slot := (trial + j) % 4
						pair := 0
						arm := 0
						if slot >= 2 {
							pair = 1
						} else if slot == 1 {
							arm = 1
						}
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
						var got [32]byte
						copy(got[:], h.Sum(nil))
						if first {
							want = got
							first = false
						} else if got != want {
							t.Fatal("exact bulk control")
						}
						t.Logf("bulk999 gen=%d out=%d unaligned=%v trial=%d pair=%d slot=%d arm=%d cpu_ns=%d wall_ns=%d alloc=%d", gen, out, unaligned, trial, pair, slot, arm, c, w.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc)
					}
				}
			}
		}
	}
}
