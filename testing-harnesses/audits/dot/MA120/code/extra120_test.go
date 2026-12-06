package main

import (
	"math"
	"slices"
	"testing"
)

type flatRoutes120 struct {
	begins [257]uint16
	data   []uint8
}

var flat120 = func() flatRoutes120 {
	p := flatRoutes120{data: make([]uint8, 0, 192)}
	for i := 0; i < 256; i++ {
		p.begins[i] = uint16(len(p.data))
		for _, v := range repCLSetTables(uint8(i)) {
			p.data = append(p.data, uint8(v))
		}
	}
	p.begins[256] = uint16(len(p.data))
	return p
}()

func flatSet120(i uint8) []uint8 {
	a, b := flat120.begins[int(i)], flat120.begins[int(i)+1]
	return flat120.data[a:b:b]
}

var narrowCols120 = func() struct {
	flat []repCLColLayout
	size [repCLNumTables]int
} {
	var a struct {
		flat []repCLColLayout
		size [repCLNumTables]int
	}
	for i, q := range repCLschema {
		n := 0
		for _, c := range q {
			w := 2
			if c.K == repCLKConst || c.K == repCLKRVA {
				w = c.W
			}
			a.flat = append(a.flat, repCLColLayout{n, w})
			n += w
		}
		a.size[i] = n
	}
	return a
}()

func shapeNarrow120(f *repCLFile) int {
	narrow := f.strW == 2 && f.guidW == 2 && f.blobW == 2
	for _, v := range f.tabW {
		narrow = narrow && v == 2
	}
	for _, v := range f.codedW {
		narrow = narrow && v == 2
	}
	if !narrow {
		return shapeStock120(f)
	}
	cols := slices.Clone(narrowCols120.flat)
	sum := 0
	for i, c := range repCLschema {
		if len(c) > 0 {
			f.Tables[i].Cols = cols[:len(c):len(c)]
			cols = cols[len(c):]
		}
		z := narrowCols120.size[i]
		f.Tables[i].RowSize = z
		sum += z
	}
	return sum
}

var denseReverse120 = func() [repCLNumCoded][repCLNumTables + 1]uint8 {
	var out [repCLNumCoded][repCLNumTables + 1]uint8
	for i, c := range repCLcoded {
		for k, t := range c.tabs {
			j := t + 1
			if out[i][j] == 0 {
				out[i][j] = uint8(c.bits)<<5 | uint8(k+1)
			}
		}
	}
	return out
}()

func packedEncode120(c, table int, v uint32) (uint32, bool) {
	r := &denseReverse120[c]
	k := table + 1
	if uint(k) >= uint(len(r)) {
		return 0, false
	}
	q := r[k]
	if q == 0 {
		return 0, false
	}
	shift := q >> 5
	if v > math.MaxUint32>>shift {
		return 0, false
	}
	return v<<shift | uint32(q&31-1), true
}
func TestMA120Additional(t *testing.T) {
	for s := 0; s < 256; s++ {
		q := flatSet120(uint8(s))
		w := repCLSetTables(uint8(s))
		if len(q) != len(w) {
			t.Fatal(s)
		}
		for i, j := range q {
			if int(j) != w[i] {
				t.Fatal(s, i, j, w[i])
			}
		}
	}
	for c, g := range repCLcoded {
		max := uint32(math.MaxUint32) >> uint(g.bits)
		for tb := -4; tb < repCLNumTables+3; tb++ {
			for _, n := range []uint32{0, 1, 100, 1023, 1024, 65535, 65536, max, max + 1, math.MaxUint32} {
				a, b := repCLEncodeCoded(c, tb, n)
				u, v := packedEncode120(c, tb, n)
				if a != u || b != v {
					t.Fatal(c, tb, n, a, b, u, v)
				}
			}
		}
	}
	narrow, wide := 0, 0
	for _, x := range snapshots120(t) {
		for _, s := range x.Layouts {
			a, b := from120(s), from120(s)
			shapeStock120(&a)
			shapeNarrow120(&b)
			for i := range a.Tables {
				if a.Tables[i].RowSize != b.Tables[i].RowSize || !slices.Equal(a.Tables[i].Cols, b.Tables[i].Cols) {
					t.Fatal(x.Name, i)
				}
			}
			v := b.Tables[0].Cols[0]
			b.Tables[0].Cols[0].W = 0
			c := from120(s)
			shapeNarrow120(&c)
			if c.Tables[0].Cols[0] != v || a.Tables[0].Cols[0] != v {
				t.Fatal("layout alias")
			}
			ok := s.Heap&7 == 0
			for _, v := range s.Width {
				ok = ok && v == 2
			}
			for _, v := range s.Coded {
				ok = ok && v == 2
			}
			if ok {
				narrow++
			} else {
				wide++
			}
		}
	}
	t.Logf("ADDITIONAL120\t%d\t%d\t%d", narrow, wide, len(flat120.data))
}
func BenchmarkMA120Extra(b *testing.B) {
	for _, x := range snapshots120(b) {
		for _, q := range []struct {
			k string
			f func(int, int, uint32) (uint32, bool)
		}{{"encode-stock", repCLEncodeCoded}, {"encode-packed", packedEncode120}} {
			b.Run(x.Name+"/"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var v uint32
					for _, a := range x.EncCalls {
						p, ok := q.f(int(a.C), int(a.T), a.N)
						if ok {
							v += p
						}
					}
					rows120 = v
				}
			})
		}
		for _, q := range []struct {
			k string
			f func(*repCLFile) int
		}{{"shape-stock", shapeStock120}, {"shape-narrow", shapeNarrow120}} {
			root := from120(x.Layouts[0])
			b.Run(x.Name+"/"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					out120 = q.f(&root)
				}
			})
		}
		for _, mode := range []string{"sets-stock", "sets-flat"} {
			b.Run(x.Name+"/"+mode, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					l := 0
					for s, n := range x.Sets {
						for i := uint64(0); i < n; i++ {
							if mode == "sets-stock" {
								for _, a := range repCLSetTables(uint8(s)) {
									l += a
								}
							} else {
								for _, a := range flatSet120(uint8(s)) {
									l += int(a)
								}
							}
						}
					}
					out120 = l
				}
			})
		}
	}
}
