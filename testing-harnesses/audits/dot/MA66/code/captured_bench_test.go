package main

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkMA66Captured(b *testing.B) {
	root := os.Getenv("MA66_CAPTURE")
	if root == "" {
		b.Skip("explicit LR40 feature snapshot directory required")
	}
	for _, fam := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		f, l := ma66Capture(b, filepath.Join(root, fam, "frames"))
		cnt := 0
		for _, a := range f {
			cnt += len(a)
		}
		b.Run("build/"+fam, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma66sinkI = newRSIndex(rsDefaultParams(), f, l)
			}
			b.ReportMetric(float64(cnt), "postings/op")
			b.ReportMetric(float64(ma66sinkI.Bytes()), "resident_B")
		})
		x := newRSIndex(rsDefaultParams(), f, l)
		var queries []uint64
		for j, a := range f {
			if j%3 != 0 {
				continue
			}
			for n := 0; n < len(a); n += 67 {
				queries = append(queries, a[n].h, a[n].h^0x501)
			}
		}
		b.Run("lookup/"+fam, func(b *testing.B) {
			b.ReportAllocs()
			pv := 0
			for b.Loop() {
				for _, q := range queries {
					pv += len(x.postings(q))
				}
			}
			ma66sinkN = pv
			b.ReportMetric(float64(len(queries)), "queries/op")
		})
	}
}
