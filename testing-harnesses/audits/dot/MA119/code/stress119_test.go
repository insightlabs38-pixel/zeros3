package main

import "testing"

func synthetic119(s string) (*repCLCtx, []repCLSlot) {
	n, count, stride := 65536, 2048, 3
	switch s {
	case "near-cap-sparse":
		n, count, stride = 1<<20, 4, 32771
	case "above-cap":
		n, count, stride = (1<<20)+1, 2048, 157
	case "small-dense":
		n, count, stride = 16384, 4096, 13
	case "empty":
		n, count, stride = 65536, 4096, 1
	case "repeat":
		n, count, stride = 419152, 65536, 0
	case "near-cap-thick":
		n, count, stride = 1<<20, 131072, 9
	}
	b := make([]byte, n)
	for i := range b {
		if s != "empty" && i%9 != 0 {
			b[i] = 'x'
		}
	}
	q := make([]repCLSlot, count)
	for i := range q {
		q[i] = repCLSlot{Sp: repCLSpStr, Val: uint32((2 + i*stride) % n)}
	}
	return &repCLCtx{str: b}, q
}
func TestMA119Stress(t *testing.T) {
	for _, s := range []string{"near-cap-sparse", "above-cap", "small-dense", "empty", "repeat", "near-cap-thick"} {
		c, q := synthetic119(s)
		want, e := repCLstrExtra(c, q)
		if e != nil {
			t.Fatal(e)
		}
		for _, f := range []census119{hybrid119, adaptive119, dense119, map119, sparse119, sort119} {
			got, e := f(c, q)
			if e != nil || len(got) != len(want) || (got == nil) != (want == nil) {
				t.Fatal(s, e)
			}
			for i, v := range got {
				if v != want[i] {
					t.Fatal(s, i, v, want[i])
				}
			}
		}
		t.Logf("STRESS119\t%s\t%d\t%d\t%d", s, len(c.str), len(q), len(want))
	}
}
func BenchmarkMA119Stress(b *testing.B) {
	for _, s := range []string{"near-cap-sparse", "above-cap", "small-dense", "empty", "repeat", "near-cap-thick"} {
		c, q := synthetic119(s)
		for _, z := range []struct {
			k string
			f census119
		}{{"stock", repCLstrExtra}, {"dense", dense119}, {"adaptive", adaptive119}, {"hybrid", hybrid119}, {"map32", map119}} {
			b.Run(s+"/"+z.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					o, e := z.f(c, q)
					if e != nil {
						b.Fatal(e)
					}
					out119 = o
				}
			})
		}
	}
}
