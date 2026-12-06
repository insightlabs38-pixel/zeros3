package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func TestMA118NativeStringState(t *testing.T) {
	r := rand.New(rand.NewSource(1188))
	var nPrep, nCalls int
	for i := 0; i < 224; i++ {
		n := i * i % 3971
		if i > 216 {
			n = (1 << 18) + i - 220
		}
		x := make([]byte, n)
		if i < 217 {
			for j := range x {
				if r.Intn(1+i%51) > 0 {
					x[j] = byte(1 + r.Intn(255))
				}
			}
		} else if i%2 == 0 {
			x[n-1] = 255
		}
		for _, limit := range []int64{0, 1, 17, 63, 8192} {
			// Seed a preexisting slice so a cap failure must not publish a
			// partial result. Success owns a fresh exact-sized NUL array.
			a := &repCLCtx{str: x, workLimit: limit, strEnds: []uint32{777}}
			b := &repCLCtx{str: x, workLimit: limit, strEnds: []uint32{777}}
			e, f := a.legacy118_prepareStringBounds(), b.prepareStringBounds()
			nPrep++
			if fmt.Sprint(e) != fmt.Sprint(f) || !slices.Equal(a.strEnds, b.strEnds) || cap(a.strEnds) != cap(b.strEnds) {
				t.Fatal(i, limit, e, f, len(a.strEnds), len(b.strEnds))
			}
			if e != nil {
				continue
			}
			for j := 0; j < 65; j++ {
				off := uint32(r.Intn(max(1, len(x))))
				if j%17 == 0 {
					off = uint32(len(x))
				}
				if j%19 == 0 {
					off = 0
				}
				if j%23 == 0 {
					off = ^uint32(0)
				}
				// Exercise both clean entry and sticky error independently.
				if j%3 == 0 {
					a.err, b.err = nil, nil
				}
				p, q := a.legacy118_strAt(off), b.strAt(off)
				if len(p) > 0 && len(q) > 0 && &p[0] != &q[0] {
					t.Fatal(i, off, "borrowed view changed")
				}
				nCalls++
				if !bytes.Equal(p, q) || (p == nil) != (q == nil) || a.workUsed != b.workUsed || fmt.Sprint(a.err) != fmt.Sprint(b.err) {
					t.Fatalf("case %d limit %d off %d got %v/%v wanted %v/%v", i, limit, off, q, b.err, p, a.err)
				}
			}
		}
	}
	t.Logf("state118 native exact: %d prepares, %d accepted/rejected lookups", nPrep, nCalls)
}
