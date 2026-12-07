package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

func TestMA277WideExactGearBoundary(t *testing.T) {
	src, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	corpus := [][]byte{make([]byte, 2<<20), make([]byte, 2<<20), src[:2<<20], make([]byte, 2<<20)}
	r := rand.New(rand.NewPCG(9017, 361))
	for i := range corpus[0] {
		corpus[0][i] = byte(r.Uint32())
		corpus[3][i] = byte((i>>14)%3 + i%5)
	}
	for n := range 32000 {
		buf := corpus[(n/7)%len(corpus)]
		off := r.IntN(len(buf) - cdcMaxChunkSize)
		width := r.IntN(cdcMaxChunkSize + 1)
		d := buf[off : off+width]
		a := findCDCBoundary(d, n%2 == 0)
		if boundary8277(d, n%2 == 0) != a || boundary16277(d, n%2 == 0) != a {
			t.Fatal(n, off, width, a)
		}
	}
	for f, b := range corpus {
		for _, n := range []int{64 << 10, 1 << 20, 2 << 20} {
			want := int64(0)
			for i := 0; i < n; {
				z := findCDCBoundary(b[i:n], true)
				want += int64(i + z)
				i += z
			}
			for rr := range 9 {
				for j := range 4 {
					mode := (rr + j) % 4
					read := findCDCBoundary
					if mode == 1 {
						read = boundary8277
					}
					if mode == 2 {
						read = boundary16277
					}
					nCycles := 8
					start := time.Now()
					var sig int64
					for range nCycles {
						for i := 0; i < n; {
							z := read(b[i:n], true)
							sig += int64(i + z)
							i += z
						}
					}
					ns := time.Since(start).Nanoseconds()
					if sig != want*int64(nCycles) {
						t.Fatal(f, n, mode, sig, want)
					}
					fmt.Printf("MA277 %d %d %d %d %d\n", f, n, rr, mode, ns)
				}
			}
		}
	}
}
