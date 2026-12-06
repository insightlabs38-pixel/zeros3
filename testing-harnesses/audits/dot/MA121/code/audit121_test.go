package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"path/filepath"
	"slices"
	"testing"
)

var kinds121 = []byte{repCLBlobMethod, repCLBlobField, repCLBlobLocal, repCLBlobProp, repCLBlobType, repCLBlobInst}

func exact121(t testing.TB, k byte, b []byte, strict bool) {
	t.Helper()
	for _, count := range []bool{false, true} {
		var a, c [8]repCLSigSlot
		got, n, ok := repCLparseSigInto(k, b, strict, count, a[:0])
		want, m, valid := repCLparseSigIntoStock121(k, b, strict, count, c[:0])
		if n != m || ok != valid || (got == nil) != (want == nil) || !slices.Equal(got, want) {
			t.Fatalf("signature kind=%d input=%x strict=%v count=%v: %+v/%d/%v versus %+v/%d/%v", k, b, strict, count, got, n, ok, want, m, valid)
		}
	}
}

func TestMA121Parser(t *testing.T) {
	for _, e := range [][]byte{{0x12, 0x04}, {0x12, 0x80, 0x04}, {0x12, 0xc0, 0, 0, 4}, {0x12, 0}, {0x12, 7}, {0x1d, 0x08}, {0x15, 0x12, 8, 1, 0x08}, {0x14, 8, 1, 0, 0}, {0x1b, 0, 0, 1}, {0x01}, {0x16}} {
		for i, k := range kinds121 {
			var pre []byte
			switch i {
			case 0:
				pre = []byte{0, 0}
			case 1:
				pre = []byte{6}
			case 2:
				pre = []byte{7, 1}
			case 3:
				pre = []byte{8, 0}
			case 5:
				pre = []byte{10, 1}
			}
			b := append(slices.Clone(pre), e...)
			for cut := range len(b) + 1 {
				exact121(t, k, b[:cut], true)
				exact121(t, k, b[:cut], false)
			}
		}
	}
	for _, k := range []byte{repCLBlobField, repCLBlobType, repCLBlobMethod} {
		for i := range 256 {
			for j := range 256 {
				v := []byte{byte(i), byte(j)}
				if k == repCLBlobMethod {
					v = []byte{byte(i), 1, 1, byte(j)}
				}
				exact121(t, k, v, false)
			}
		}
	}
	r := rand.New(rand.NewSource(121))
	for range 20000 {
		a := make([]byte, r.Intn(95))
		r.Read(a)
		exact121(t, kinds121[r.Intn(len(kinds121))], a, r.Intn(2) == 1)
	}
	for n := 45; n <= 51; n++ {
		v := append(bytes.Repeat([]byte{0x10}, n), 0x08)
		exact121(t, repCLBlobType, v, true)
	}
}
func FuzzMA121Signature(f *testing.F) {
	for i, k := range kinds121 {
		f.Add(k, []byte{byte(i), 0x12, 0x04}, true)
		f.Add(k, []byte{0x12, 0xc0, 0, 0, 4}, false)
	}
	f.Fuzz(func(t *testing.T, k byte, b []byte, strict bool) {
		if len(b) > 8192 {
			t.Skip()
		}
		exact121(t, k, b, strict)
	})
}

func context121(t testing.TB, a asset116) (*repCLCtx, *repCLclrSource) {
	t.Helper()
	d := &repCLclrSource{r: bytes.NewReader(a.buf), size: int64(len(a.buf)), lo: -1}
	c, e := repCLnewCtxAt(a.f, d, 3)
	if e != nil {
		t.Fatal(a.name, e)
	}
	return c, d
}
func TestMA121Real(t *testing.T) {
	for _, a := range assets116(t) {
		c, d := context121(t, a)
		marks, refs := marked121(c)
		stock := repCLderiveMarksAtStock121(c)
		if !bytes.Equal(marks, stock) {
			t.Fatal(a.name, "marks")
		}
		bodies, e := repCLcompactFindBodiesAt(c.F, d, true)
		if e != nil {
			t.Fatal(e)
		}
		repCLvalidateBodiesAt(c.F, d, c.HV, bodies)
		n, e := counted121(c, d, marks, refs, bodies)
		m, d0 := repCLcountCompactSlotsAtStock121(c.F, d, c.blob, c.Blobs, stock, bodies)
		if n != m || fmt.Sprint(e) != fmt.Sprint(d0) {
			t.Fatal(a.name, "capacity", n, m, e, d0)
		}
		x := repCLcompactBlobSlotsAt(c.F, d, c.blob, c.Blobs, marks, nil)
		y := repCLcompactBlobSlotsAtStock121(c.F, d, c.blob, c.Blobs, stock, nil)
		if !slices.Equal(x, y) {
			t.Fatal(a.name, "slot collection")
		}
		var count, primitive, maxref int
		var lens, widths [5]int
		var family [16]int
		for i, k := range marks {
			if k == repCLBlobOpaque {
				continue
			}
			q := c.Blobs[i]
			b := c.blob[q.DataOff : q.DataOff+q.Len]
			exact121(t, k, b, true)
			exact121(t, k, b, false)
			sl, ok := repCLParseSigStock121(k, b, true)
			if !ok {
				t.Fatal("accepted mark failed")
			}
			family[k]++
			count++
			maxref = max(maxref, len(sl))
			switch {
			case len(sl) == 0:
				primitive++
				lens[0]++
			case len(sl) == 1:
				lens[1]++
			case len(sl) <= 4:
				lens[2]++
			case len(sl) <= 24:
				lens[3]++
			default:
				lens[4]++
			}
			for _, s := range sl {
				widths[s.Width]++
			}
		}
		fmt.Printf("SIG121\t%s\t%d\t%d\t%d\t%d\t%v\t%v\t%v\n", filepath.Base(a.name), len(c.Blobs), count, primitive, maxref, lens, widths, family)
	}
}

var stores121 []repCLSlot
var smarks121 []byte
var scount121 int

func BenchmarkMA121Stages(b *testing.B) {
	for _, a := range assets116(b) {
		c, d := context121(b, a)
		m, r := marked121(c)
		x := repCLcompactBlobSlotsAtStock121(c.F, d, c.blob, c.Blobs, m, nil)
		dst := make([]repCLSlot, 0, len(x))
		label := filepath.Base(a.name)
		b.Run(label+"/mark", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				smarks121, scount121 = marked121(c)
			}
		})
		b.Run(label+"/count", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				scount121, _ = counted121(c, d, m, r, nil)
			}
		})
		b.Run(label+"/collect", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				stores121 = repCLcompactBlobSlotsAt(c.F, d, c.blob, c.Blobs, m, dst[:0])
			}
		})
		b.Run(label+"/combined", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m, r := marked121(c)
				scount121, _ = counted121(c, d, m, r, nil)
				stores121 = repCLcompactBlobSlotsAt(c.F, d, c.blob, c.Blobs, m, dst[:0])
			}
		})
	}
}
