package main

import (
	"os"
	"testing"
)

func BenchmarkMA79AppliedSizing(b *testing.B) {
	for _, m := range []string{"clean", "wide-program"} {
		b.Run(m, func(b *testing.B) {
			tmp := b.TempDir()
			b.ReportAllocs()
			var calls int64
			for b.Loop() {
				b.StopTimer()
				dir, e := os.MkdirTemp(tmp, "local-store-")
				if e != nil {
					b.Fatal(e)
				}
				s, _, target := ma79Fixture(b, dir, m, 0)
				ma79Encodes.Store(0)
				b.StartTimer()
				report, e := s.AuthorityMigrate(AuthPolicy{MinSaving: 0.001, MaxDepth: 4, MaxBases: 3, MaxReadAmp: -1, AllowDelta: true, Apply: true, CompactNumericBases: true, Order: "oldest", Workers: 1})
				b.StopTimer()
				if e != nil {
					b.Fatal(e)
				}
				calls += ma79Encodes.Load()
				if p := ma79Find(b, report, target); p.Reason != "zn7" {
					b.Fatal("numeric candidate not admitted", p)
				}
				s.Close()
				if e = os.RemoveAll(dir); e != nil {
					b.Fatal(e)
				}
				b.StartTimer()
			}
			b.ReportMetric(float64(calls)/float64(b.N), "encodes/op")
		})
	}
}
