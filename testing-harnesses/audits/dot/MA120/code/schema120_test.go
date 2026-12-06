package main

import (
	"bytes"
	"encoding/gob"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type coded120 struct {
	shift   uint8
	mask    uint8
	tags    [32]int8
	reverse [repCLNumTables + 1]uint8
}

var plan120 = func() [repCLNumCoded]coded120 {
	var z [repCLNumCoded]coded120
	for i, g := range repCLcoded {
		p := &z[i]
		p.shift = uint8(g.bits)
		p.mask = uint8(1<<p.shift) - 1
		for j := range p.tags {
			p.tags[j] = -1
		}
		for j, t := range g.tabs {
			p.tags[j] = int8(t)
			if idx := t + 1; idx >= 0 && idx < len(p.reverse) && p.reverse[idx] == 0 {
				p.reverse[idx] = uint8(j + 1)
			}
		}
	}
	return z
}()

func directEncode120(c, table int, row uint32) (uint32, bool) {
	d := &plan120[c]
	i := table + 1
	if uint(i) >= uint(len(d.reverse)) || row > math.MaxUint32>>d.shift {
		return 0, false
	}
	z := d.reverse[i]
	if z == 0 {
		return 0, false
	}
	return row<<d.shift | uint32(z-1), true
}
func directDecode120(c int, v uint32) (int, uint32, bool) {
	d := &plan120[c]
	table := int(d.tags[uint8(v)&d.mask])
	row := v >> d.shift
	return table, row, table >= 0
}

type sets120 struct {
	n    [256]uint8
	tabs [256][repCLNumTables]uint8
}

var knownSets120 = func() sets120 {
	var z sets120
	for i := 0; i < 256; i++ {
		q := repCLSetTables(uint8(i))
		if len(q) > repCLNumTables {
			panic("schema route width")
		}
		z.n[i] = uint8(len(q))
		for j, t := range q {
			z.tabs[i][j] = uint8(t)
		}
	}
	return z
}()

func getTables120(s uint8) []uint8 { return knownSets120.tabs[s][:knownSets120.n[s]] }

func widthCount120(f *repCLFile) {
	for c := range repCLcoded {
		g := &repCLcoded[c]
		floor := uint32(1) << uint(16-g.bits)
		f.codedW[c] = 2
		for _, i := range g.tabs {
			if i >= 0 && f.Tables[i].Rows >= floor {
				f.codedW[c] = 4
				break
			}
		}
	}
}

var masks120 = func() [repCLNumCoded]uint64 {
	var out [repCLNumCoded]uint64
	for i, g := range repCLcoded {
		for _, t := range g.tabs {
			if t >= 0 {
				out[i] |= 1 << uint(t)
			}
		}
	}
	return out
}()

func widthMask120(f *repCLFile) {
	var w [6]uint64
	for i, x := range f.Tables {
		if x.Rows >= 2048 {
			b := uint64(1) << uint(i)
			w[5] |= b
			if x.Rows >= 4096 {
				w[4] |= b
			}
			if x.Rows >= 8192 {
				w[3] |= b
			}
			if x.Rows >= 16384 {
				w[2] |= b
			}
			if x.Rows >= 32768 {
				w[1] |= b
			}
		}
	}
	for i, g := range repCLcoded {
		f.codedW[i] = 2
		if w[g.bits]&masks120[i] != 0 {
			f.codedW[i] = 4
		}
	}
}
func widthActual120(f *repCLFile) {
	for c := 0; c < repCLNumCoded; c++ {
		var mx uint32
		for _, tb := range repCLcoded[c].tabs {
			if tb >= 0 && f.Tables[tb].Rows > mx {
				mx = f.Tables[tb].Rows
			}
		}
		f.codedW[c] = 2
		if uint64(mx) >= 1<<uint(16-repCLcoded[c].bits) {
			f.codedW[c] = 4
		}
	}
}

const dim120 = 8 + repCLNumTables + repCLNumCoded

type planCols120 struct {
	tab   [repCLNumTables][]uint8
	total int
}

var selects120 = func() planCols120 {
	var p planCols120
	for i, shape := range repCLschema {
		p.total += len(shape)
		for _, col := range shape {
			n := 0
			switch col.K {
			case repCLKConst, repCLKRVA:
				n = col.W
			case repCLKStr:
				n = 5
			case repCLKGuid:
				n = 6
			case repCLKBlob:
				n = 7
			case repCLKTable, repCLKList:
				n = 8 + col.T
			case repCLKCoded:
				n = 8 + repCLNumTables + col.T
			}
			if n < 0 || n >= dim120 {
				panic("width selector")
			}
			p.tab[i] = append(p.tab[i], uint8(n))
		}
	}
	return p
}()

func shapeStock120(f *repCLFile) int {
	ncol := 0
	for _, s := range repCLschema {
		ncol += len(s)
	}
	cols := make([]repCLColLayout, ncol)
	sum := 0
	for i, g := range repCLschema {
		if len(g) > 0 {
			f.Tables[i].Cols = cols[:len(g):len(g)]
			cols = cols[len(g):]
		}
		at := 0
		for j, c := range g {
			w := f.colWidth(c)
			f.Tables[i].Cols[j] = repCLColLayout{at, w}
			at += w
		}
		f.Tables[i].RowSize = at
		sum += at
	}
	return sum
}
func shapeDirect120(f *repCLFile) int {
	var w [dim120]uint8
	for i := 0; i < 5; i++ {
		w[i] = uint8(i)
	}
	w[5], w[6], w[7] = uint8(f.strW), uint8(f.guidW), uint8(f.blobW)
	for i, x := range f.tabW {
		w[8+i] = uint8(x)
	}
	for i, x := range f.codedW {
		w[8+repCLNumTables+i] = uint8(x)
	}
	cols := make([]repCLColLayout, selects120.total)
	sum := 0
	for i, q := range selects120.tab {
		if len(q) > 0 {
			f.Tables[i].Cols = cols[:len(q):len(q)]
			cols = cols[len(q):]
		}
		at := 0
		for j, id := range q {
			n := int(w[id])
			f.Tables[i].Cols[j] = repCLColLayout{at, n}
			at += n
		}
		f.Tables[i].RowSize = at
		sum += at
	}
	return sum
}
func snapshots120(t testing.TB) []trace120 {
	t.Helper()
	gl := os.Getenv("MA120_TRACE")
	if gl == "" {
		t.Skip("set MA120_TRACE")
	}
	paths, e := filepath.Glob(gl)
	if e != nil || len(paths) == 0 {
		t.Fatal(gl, e)
	}
	_, bench := t.(*testing.B)
	var out []trace120
	for _, q := range paths {
		if bench && !strings.Contains(q, "CodeAnalysis.Common-4.14.0") && !strings.Contains(q, "Newtonsoft.Json-13.0.4") && !strings.Contains(q, "FSharp.Core-10.0.100") && !strings.Contains(q, "System.Private.CoreLib-R2R-10.0.4") {
			continue
		}
		b, e := os.ReadFile(q)
		if e != nil {
			t.Fatal(e)
		}
		var x trace120
		e = gob.NewDecoder(bytes.NewReader(b)).Decode(&x)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, x)
	}
	return out
}
func from120(x width120) repCLFile {
	f := repCLFile{Valid: x.Valid, HeapSizes: x.Heap}
	f.strW = 2 + int(x.Heap&1)*2
	f.guidW = 2 + int(x.Heap>>1&1)*2
	f.blobW = 2 + int(x.Heap>>2&1)*2
	for i, v := range x.Tables {
		f.Tables[i].Rows = v
		f.tabW[i] = int(x.Width[i])
	}
	for i, v := range x.Coded {
		f.codedW[i] = int(v)
	}
	return f
}
func TestMA120TaggedExact(t *testing.T) {
	tested, decoded, sets := 0, 0, 0
	for c, g := range repCLcoded {
		maxRow := uint32(math.MaxUint32) >> uint(g.bits)
		for tb := -5; tb < repCLNumTables+5; tb++ {
			for _, r := range []uint32{0, 1, 255, 256, 2047, 2048, 65535, 65536, maxRow - 1, maxRow, maxRow + 1, math.MaxUint32} {
				want, wok := repCLEncodeCoded(c, tb, r)
				got, gok := directEncode120(c, tb, r)
				if want != got || wok != gok {
					t.Fatal(c, tb, r, want, wok, got, gok)
				}
				tested++
			}
		}
		for _, r := range []uint32{0, 1, 2047, 2048, 65535, 65536, maxRow - 1, maxRow} {
			for tag := 0; tag < 1<<uint(g.bits); tag++ {
				v := r<<uint(g.bits) | uint32(tag)
				a, b, c0 := repCLDecodeCoded(c, v)
				d, e, f := directDecode120(c, v)
				if a != d || b != e || c0 != f {
					t.Fatal(c, v, a, b, c0, d, e, f)
				}
				decoded++
			}
		}
	}
	for i := 0; i < 256; i++ {
		want := repCLSetTables(uint8(i))
		got := getTables120(uint8(i))
		if len(want) != len(got) {
			t.Fatal("order count", i)
		}
		for j, a := range want {
			if int(got[j]) != a {
				t.Fatal("route changed", i, j)
			}
		}
		sets++
	}
	t.Logf("TAG120\t%d\t%d\t%d", tested, decoded, sets)
}
func TestMA120Observed(t *testing.T) {
	tc, dc, fc := 0, 0, 0
	for _, x := range snapshots120(t) {
		for _, q := range x.EncCalls {
			c, tb, r := int(q.C), int(q.T), q.N
			w, o := repCLEncodeCoded(c, tb, r)
			g, p := directEncode120(c, tb, r)
			if w != g || o != p {
				t.Fatal(x.Name, q)
			}
			tc++
		}
		for _, q := range x.DecCalls {
			c, v := int(q.C), q.N
			a, b, c0 := repCLDecodeCoded(c, v)
			d, e, f := directDecode120(c, v)
			if a != d || b != e || c0 != f {
				t.Fatal(x.Name, q)
			}
			dc++
		}
		for _, y := range x.Layouts {
			w, a, b, c := from120(y), from120(y), from120(y), from120(y)
			widthActual120(&w)
			widthCount120(&a)
			widthMask120(&b)
			if w.codedW != a.codedW || w.codedW != b.codedW || w.codedW != c.codedW {
				t.Fatal(x.Name, "coded width")
			}
			if shapeStock120(&w) != shapeDirect120(&a) {
				t.Fatal(x.Name, "column summary")
			}
			for i := range w.Tables {
				u, v := w.Tables[i], a.Tables[i]
				if u.RowSize != v.RowSize || !slices.Equal(u.Cols, v.Cols) || (u.Cols == nil) != (v.Cols == nil) {
					t.Fatal(x.Name, i)
				}
			}
			fc++
		}
	}
	t.Logf("OBS120\t%d\t%d\t%d", tc, dc, fc)
}

var out120 int
var rows120 uint32

func BenchmarkMA120Routes(b *testing.B) {
	for _, x := range snapshots120(b) {
		for _, q := range []struct {
			k string
			f func(int, int, uint32) (uint32, bool)
		}{{"stock", repCLEncodeCoded}, {"fixed", directEncode120}} {
			b.Run(x.Name+"/encode-"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var acc uint32
					for _, c := range x.EncCalls {
						v, ok := q.f(int(c.C), int(c.T), c.N)
						if ok {
							acc += v
						}
					}
					rows120 = acc
				}
			})
		}
		for _, q := range []struct {
			k string
			f func(int, uint32) (int, uint32, bool)
		}{{"stock", repCLDecodeCoded}, {"fixed", directDecode120}} {
			b.Run(x.Name+"/decode-"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var acc uint32
					for _, c := range x.DecCalls {
						v, r, ok := q.f(int(c.C), c.N)
						if ok {
							acc += uint32(v) + r
						}
					}
					rows120 = acc
				}
			})
		}
		for _, mode := range []string{"stock", "byte"} {
			b.Run(x.Name+"/sets-"+mode, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					count := 0
					for s, n := range x.Sets {
						for i := uint64(0); i < n; i++ {
							if mode == "stock" {
								for _, z := range repCLSetTables(uint8(s)) {
									count += z
								}
							} else {
								for _, z := range getTables120(uint8(s)) {
									count += int(z)
								}
							}
						}
					}
					out120 = count
				}
			})
		}
	}
}
func BenchmarkMA120Layout(b *testing.B) {
	for _, x := range snapshots120(b) {
		f := from120(x.Layouts[0])
		for _, q := range []struct {
			k string
			f func(*repCLFile)
		}{{"stock", widthActual120}, {"early", widthCount120}, {"mask", widthMask120}} {
			b.Run(x.Name+"/width-"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					q.f(&f)
					out120 = f.codedW[0]
				}
			})
		}
		for _, q := range []struct {
			k string
			f func(*repCLFile) int
		}{{"stock", shapeStock120}, {"direct", shapeDirect120}} {
			b.Run(x.Name+"/shape-"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					out120 = q.f(&f)
				}
			})
		}
	}
}
