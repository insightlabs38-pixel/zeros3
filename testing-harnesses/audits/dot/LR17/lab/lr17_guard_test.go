package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestLR17Guard(t *testing.T) {
	for _, n := range []int{8191, 8192, 65539, 524288} {
		for _, shape := range lr17Shapes {
			src := lr17Fixture(n, shape, 671)
			want, e := planBundleChunks(slices.Clone(src))
			if e != nil {
				t.Fatal(e)
			}
			lr17Guard(src)
			got, e := lr17Compact(src)
			if e != nil || !slices.Equal(got, want) {
				t.Fatalf("guard %d %s", n, shape)
			}
		}
	}
}
func BenchmarkLR17Guard(b *testing.B) {
	for _, n := range []int{8192, 65536, 524288} {
		for _, shape := range lr17Shapes {
			b.Run(fmt.Sprintf("%d/%s", n, shape), func(b *testing.B) {
				src := lr17Fixture(n, shape, 673)
				for _, a := range []string{"stock", "guard", "adaptive"} {
					b.Run(a, func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							x := slices.Clone(src)
							if a == "guard" {
								lr17Guard(x)
								if _, e := lr17Compact(x); e != nil {
									b.Fatal(e)
								}
							} else if _, e := lr17Plan(x, a); e != nil {
								b.Fatal(e)
							}
						}
					})
				}
			})
		}
	}
}
