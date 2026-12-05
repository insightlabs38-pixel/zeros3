package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestMA83WindowProfile(t *testing.T) {
	types := map[int]int{}
	unsafe := 0
	for _, f := range ma83Manifest(t) {
		w := ma83Read(t, f.wire)
		_, r, _, e := hcLz4z3AnalyzeFrames(w, hcLz4z3Limits{})
		if e != nil {
			t.Fatal(e)
		}
		rd := hcLz4z3_rd{b: r}
		if b, e := rd.take(1); e != nil || b[0] != 1 {
			t.Fatalf("not a frame recipe %s", f.wire)
		}
		hl, e := rd.uv(64)
		if e != nil {
			t.Fatal(e)
		}
		hd, e := rd.take(hl)
		if e != nil {
			t.Fatal(e)
		}
		d, e := hcLz4z3_parseDescriptor(hd)
		if e != nil {
			t.Fatal(e)
		}
		lim := (hcLz4z3Limits{}).norm()
		nb, e := rd.uv(uint64(lim.MaxBlocks))
		if e != nil {
			t.Fatal(e)
		}
		id, acc, last, ok := hcLz4z3_fastWindowProfile(rd, nb, d, lim)
		if ok {
			types[id]++
		} else {
			unsafe++
		}
		fmt.Printf("profile\t%s\teligible=%t\tid=%d\taccel=%d\tlast=%d\n", f.wire, ok, id, acc, last)
	}
	if types[hcLz4z3PredLinkPrefix]+types[hcLz4z3PredLinkExt] == 0 {
		t.Fatal("no native fast linked profile was proven")
	}
	fmt.Println("eligible type counts", types, "baseline fallbacks", unsafe)
}
func TestMA83NativeAbsoluteWindow(t *testing.T) {
	checks := 0
	for _, key := range []string{"checker.plain", "sqlite.plain", "mapdata.plain"} {
		p := ma83Read(t, key)
		for _, step := range []int{532, 25093, 63391, 65537, 183301} {
			for _, ext := range []bool{false, true} {
				for _, ac := range []int{1, 4, 32} {
					a, b := hcLz4z3Linked{Ext: ext, Accel: ac}, hcLz4z3Linked{Ext: ext, Accel: ac}
					for at := 0; at < len(p); at += step {
						end := min(at+step, len(p))
						orig := max(0, at-(1<<16))
						full, ok := a.Next(p, end)
						bounded, ok2 := b.nextWindow(p[orig:end], orig, end)
						if ok != ok2 || !slices.Equal(full, bounded) || a.tab != b.tab || a.pos != b.pos || a.prev != b.prev {
							t.Fatalf("%s step=%d ext=%t acc=%d at=%d native absolute state differs", key, step, ext, ac, at)
						}
						checks++
					}
				}
			}
		}
	}
	fmt.Println("compared native block/state transitions", checks)
}
