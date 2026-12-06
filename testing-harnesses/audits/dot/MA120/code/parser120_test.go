package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func sameParse120(a, b *repCLFile) bool {
	if a.Valid != b.Valid || a.HeapSizes != b.HeapSizes || a.HasPtr != b.HasPtr || a.TabData != b.TabData || a.TabEnd != b.TabEnd ||
		a.tabW != b.tabW || a.codedW != b.codedW || a.strW != b.strW || a.guidW != b.guidW || a.blobW != b.blobW {
		return false
	}
	for i, u := range a.Tables {
		v := b.Tables[i]
		if u.Off != v.Off || u.Rows != v.Rows || u.RowSize != v.RowSize || !slices.Equal(u.Cols, v.Cols) || (u.Cols == nil) != (v.Cols == nil) || cap(u.Cols) != cap(v.Cols) {
			return false
		}
	}
	return true
}
func TestMA120ParserExact(t *testing.T) {
	r := rand.New(rand.NewPCG(120, 335))
	sample := []uint32{0, 1, 2047, 2048, 4095, 4096, 8191, 8192, 16383, 16384, 32767, 32768, 65535, 65536, 131071}
	cases := 0
	for h := 0; h < 8; h++ {
		for k := 0; k < 600; k++ {
			var mask uint64
			var ns [repCLNumTables]uint32
			for j := 0; j < k%12; j++ {
				i := r.IntN(repCLNumTables)
				mask |= 1 << uint(i)
				ns[i] = sample[r.IntN(len(sample))]
			}
			header := make([]byte, 24)
			header[6] = byte(h)
			binary.LittleEndian.PutUint64(header[8:], mask)
			for i, n := range ns {
				if mask>>uint(i)&1 != 0 {
					header = binary.LittleEndian.AppendUint32(header, n)
				}
			}
			declared := int64(1 << 28)
			switch k % 5 {
			case 1:
				declared = int64(len(header))
			case 2:
				declared = int64(len(header)) - 1
			case 3:
				header = header[:len(header)-1]
			}
			a, b := repCLFile{Size: declared, Tab: repCLStream{Size: declared}}, repCLFile{Size: declared, Tab: repCLStream{Size: declared}}
			lim := repCLLimits{MaxRows: 1 << 24}
			if k%7 == 0 {
				lim.MaxRows = 4096
			}
			e1 := a.parseTablesBefore120(bytes.NewReader(header), lim, make([]byte, 1024))
			e2 := b.parseTables(bytes.NewReader(header), lim, make([]byte, 1024))
			if fmt.Sprint(e1) != fmt.Sprint(e2) {
				t.Fatal(h, k, "table error unequal", e1, e2)
			}
			if e1 == nil && !sameParse120(&a, &b) {
				t.Fatal("table geometry or column capacity changed", h, k)
			}
			cases++
		}
	}
	test := 0
	for c, d := range repCLcoded {
		cap := uint32(math.MaxUint32) >> uint(d.bits)
		for tb := -5; tb < repCLNumTables+5; tb++ {
			for _, row := range []uint32{0, 1, 2047, 2048, 65535, 65536, cap - 1, cap, cap + 1, math.MaxUint32} {
				a, e := repCLEncodeCodedBefore120(c, tb, row)
				b, f := repCLEncodeCoded(c, tb, row)
				if a != b || e != f {
					t.Fatal("reverse tag", c, tb, row, a, e, b, f)
				}
				a1, b1, c1 := repCLDecodeCodedBefore120(c, a)
				a2, b2, c2 := repCLDecodeCoded(c, a)
				if a1 != a2 || b1 != b2 || c1 != c2 {
					t.Fatal("forward", c, a)
				}
				test++
			}
		}
	}
	t.Logf("PARSER120\t%d\t%d", cases, test)
}
func TestMA120NativeParserShape(t *testing.T) {
	n := 0
	for _, x := range assets116(t) {
		a := repCLFile{Size: x.f.Size, Tab: x.f.Tab}
		var lim repCLLimits
		lim.fill()
		e := a.parseTablesBefore120(bytes.NewReader(x.buf), lim, make([]byte, 1024))
		if e != nil || !sameParse120(&a, x.f) {
			t.Fatal(x.name, e)
		}
		n++
	}
	t.Logf("PARSER120_NATIVE\t%d", n)
}
