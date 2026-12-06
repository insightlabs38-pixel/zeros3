package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"path/filepath"
	"testing"
)

func ma111Bodies(t testing.TB, p string) []repCLBodyInfo {
	t.Helper()
	d, f, _ := ma111File(t, p)
	s := &repCLclrSource{r: bytes.NewReader(d), size: f.Size, lo: -1}
	c, e := repCLnewCtxAt(f, s, 3)
	if e != nil {
		t.Fatal(e)
	}
	x, e := repCLcompactFindBodiesAt(f, s, true)
	if e != nil {
		t.Fatal(e)
	}
	repCLvalidateBodiesAt(f, s, c.HV, x)
	return x
}
func TestMA111Count(t *testing.T) {
	for _, p := range ma111Paths(t) {
		x := ma111Bodies(t, p)
		n, e := repCLcompactBodySlotCount(x, 2<<20)
		if e != nil {
			t.Fatal(e)
		}
		back, eq, op := 0, 0, 0
		last := int64(-1)
		for _, b := range x {
			if b.Opaque {
				op++
				continue
			}
			if b.Body.Off < last {
				back++
			}
			if b.Body.Off == last {
				eq++
			}
			last = b.Body.Off
		}
		t.Logf("count111\t%s\t%d\t%d\t%d\t%d\t%d", filepath.Base(p), len(x), n, back, eq, op)
	}
}
func TestMA111CountControls(t *testing.T) {
	rng := rand.New(rand.NewSource(111))
	h := sha256.New()
	checks := 0
	for mode := range 8 {
		for n := range 180 {
			x := make([]repCLBodyInfo, n)
			for i := range x {
				off := int64(i) - 25
				switch mode {
				case 1:
					off /= 3
				case 2:
					off = -off
				case 3:
					off = int64(rng.Intn(11)) - 4
				case 4:
					if i > n/2 {
						off = -off
					}
				case 5:
					if i%7 == 0 {
						off -= 3
					}
				case 6:
					off = 7
				case 7:
					off = 1<<61 | int64(i%42)
				}
				var b repCLBody
				b.Off = off
				b.Toks = make([]repCLTokSlot, (3*i+n)%7)
				if i%3 == 0 {
					b.LocalOff = 1
				}
				if i%4 == 0 {
					b.Clauses = []repCLClause{{TokOff: 5}, {TokOff: 0}, {TokOff: 20}}
				}
				x[i] = repCLBodyInfo{Row: uint32(i + 1), Body: b, Opaque: (i+n)%5 == 0}
			}
			for _, budget := range []int{-1, 0, 1, 4, n * 2, n * 4, n * 8, 2 << 20} {
				c, e := repCLcompactBodySlotCount(x, budget)
				fmt.Fprintf(h, "%d %v\n", c, e)
				checks++
			}
		}
	}
	t.Logf("aliases111\t%d\t%x", checks, h.Sum(nil))
}

var ma111Count int

func BenchmarkMA111Count(b *testing.B) {
	for _, p := range ma111Paths(b) {
		x := ma111Bodies(b, p)
		b.Run(filepath.Base(p), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				var e error
				ma111Count, e = repCLcompactBodySlotCount(x, 2<<20)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
