package main

import "testing"

func TestDF141Geometry(t *testing.T) {
	local := &protectConfig{K: 16, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn}
	single := &protectConfig{K: 16, M: 1, Slice: protDefaultSlice, Column: protDefaultColumn}
	doms := &protectConfig{K: 4, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, 6)}
	last := 0.0
	for _, size := range []int64{packFixedBytes, 4096, 5000, 40 << 10, 300 << 10, 1 << 20, 3<<20 + 1, 8 << 20, 32 << 20, 64<<20 - 1, 300 << 20} {
		for _, c := range []*protectConfig{single, local, doms} {
			g := c.geom(size)
			var sum int64
			for j := range g.k {
				sum += g.colBytes(j)
			}
			if !g.valid() || sum != size || g.m != c.M || g.k > c.K {
				t.Fatalf("size %d: %+v covers %d bytes", size, g, sum)
			}
			if c.local() {
				// A run of mL less a slice touches at most m columns of any row, and m >= k columns are the pack.
				if g.k > g.m && g.colLen() < c.Column {
					t.Fatalf("size %d: %+v has columns of %d bytes, promised %d", size, g, g.colLen(), c.Column)
				}
				if c == local && size > 1<<20 {
					o := float64(g.allocated(true)) / float64(size)
					if last > 0 && o > last+0.01 {
						t.Fatalf("size %d costs %.3f, more than a smaller pack's %.3f", size, o, last)
					}
					last = o
				}
			}
		}
	}
	for _, c := range []protectConfig{
		{FormatVersion: 1, K: 17, M: 2, Slice: 16384, Column: 4096}, {FormatVersion: 1, K: 4, M: 0, Slice: 16384, Column: 4096},
		{FormatVersion: 1, K: 4, M: 5, Slice: 16384, Column: 4096}, {FormatVersion: 1, K: 4, M: 2, Slice: 1000, Column: 4096},
		{FormatVersion: 2, K: 4, M: 2, Slice: 16384, Column: 4096},
	} {
		if c.validate() == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}
