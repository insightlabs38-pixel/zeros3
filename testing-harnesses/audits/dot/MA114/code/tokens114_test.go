package main

import "testing"

func TestMA114TokenSets(t *testing.T) {
	cells := 0
	for s := 0; s < 256; s++ {
		for table := -2; table < 258; table++ {
			for _, r := range []uint32{0, 1, 123, 0xffff, 0xffffff, 0x1000000, 0xffffffff} {
				a, ak := val114Reference(uint8(s), table, r)
				b, bk := repCLValOf(uint8(s), table, r)
				if a != b || ak != bk {
					t.Fatal("val", s, table, r, a, b, ak, bk)
				}
				cells++
				if table < 0 || table > 255 || r > 0xffffff {
					continue
				}
				v := uint32(table)<<24 | r
				x, y, z := row114Reference(uint8(s), v)
				u, w, o := repCLRowOf(uint8(s), v)
				if x != u || y != w || z != o {
					t.Fatal("row", s, v, x, y, z, u, w, o)
				}
				cells++
			}
		}
	}
	t.Logf("tokens114\t%d direct/coded/token/null and unsupported membership controls", cells)
}
