package main

import (
	"fmt"
	"testing"
)

func BenchmarkMA45ProgramCacheTrace(b *testing.B) {
	for _, n := range []int{16, 128, 768} {
		for _, shape := range []string{"pair", "pair-mix", "rotating", "fanout"} {
			b.Run(fmt.Sprintf("%s/%d", shape, n), func(b *testing.B) {
				var w authWinBody
				size := authWinProgBytes / int64(n)
				pr := authWinProg{size: size}
				fill := func() (authWinProg, error) { return pr, nil }
				for i := 0; i < n; i++ {
					w.cached(authProgKey{int32(i / 2), int32(i % 2)}, true, fill)
				}
				var i int
				b.ReportAllocs()
				for b.Loop() {
					j := n - 2 + i%2
					switch shape {
					case "pair-mix":
						if i%11 == 7 {
							j = (i * 481) % n
						}
					case "rotating":
						j = n - 8 + i%8
					case "fanout":
						j = (i * 481) % n
					}
					if _, e := w.cached(authProgKey{int32(j / 2), int32(j % 2)}, true, fill); e != nil {
						b.Fatal(e)
					}
					i++
				}
			})
		}
	}
}
