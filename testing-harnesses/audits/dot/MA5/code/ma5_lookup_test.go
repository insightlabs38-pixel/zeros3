//go:build linux

package main

import (
	"fmt"
	"testing"
)

func TestMA5LookupValue(t *testing.T) {
	rs, st, files := ma4Runs(t, 16384, 256, 5300, true)
	_ = rs
	resident, err := loadPackInventory(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []*packState{st, st.withoutPacks([]int32{0, 1, 14}), resident, resident.withoutPacks([]int32{0, 1, 14})} {
		s := &Store{}
		s.packSt.Store(state)
		for i := range 20000 {
			sum := df14Digest(i)
			want := state.best(&sum)
			got, ok := s.packLookup(sum)
			if ok != (want != nil) || ok && want.loc() != got {
				t.Fatalf("lookup diverged at %d", i)
			}
		}
	}
}

var ma5PackSink packLoc

func BenchmarkMA5Lookup(b *testing.B) {
	for _, batch := range []int{20000, 120000} {
		_, st, files := ma4Runs(b, 65536, 256, batch, true)
		resident, err := loadPackInventory(files)
		if err != nil {
			b.Fatal(err)
		}
		for _, state := range []*packState{st, resident} {
			label := fmt.Sprintf("runs-%d", len(state.levels))
			if state == resident {
				if batch == 120000 {
					continue
				}
				label = "resident"
			}
			for _, hit := range []bool{false, true} {
				b.Run(fmt.Sprintf("%s/hit-%t", label, hit), func(b *testing.B) {
					s := &Store{}
					s.packSt.Store(state)
					var q [16384][32]byte
					for i := range q {
						id := i*3 + 7
						if !hit {
							id += 65536
						}
						q[i] = df14Digest(id)
						if _, ok := s.packLookup(q[i]); ok != hit {
							b.Fatal("unexpected fixture result")
						}
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := range b.N {
						ma5PackSink, _ = s.packLookup(q[i&(len(q)-1)])
					}
				})
			}
		}
	}
}
