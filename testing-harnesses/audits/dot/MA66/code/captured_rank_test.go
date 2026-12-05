package main

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkMA66CapturedRank(b *testing.B) {
	root := os.Getenv("MA66_CAPTURE")
	if root == "" {
		b.Skip("explicit LR40 captured feature root")
	}
	for _, fam := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		f, l := ma66Capture(b, filepath.Join(root, fam, "frames"))
		x := newRSIndex(rsDefaultParams(), f, l)
		stride := max(1, len(f)/37)
		s := make([][]int32, len(f))
		for i, q := range f {
			s[i] = make([]int32, len(q))
			for k := range q {
				s[i][k] = int32(1 + i%6)
			}
		}
		b.Run(fam, func(b *testing.B) {
			b.ReportAllocs()
			v := 0
			for b.Loop() {
				for i := 0; i < len(f); i += stride {
					q := x.rank(int32(i), 1<<20, func(j int32) bool { return int(j) != i }, nil, s[i])
					v += len(q)
				}
			}
			ma66sinkN = v
			b.ReportMetric(float64((len(f)+stride-1)/stride), "targets/op")
		})
	}
}
