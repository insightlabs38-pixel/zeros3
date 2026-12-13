package main

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func ma2709Input(n int) (*digestTable, []wholeMember, []packLoc) {
	tbl := &digestTable{keys: make([][32]byte, n), lens: make([]int64, n)}
	var ms []wholeMember
	var at []packLoc
	for group := 0; group < 56; group++ {
		for part := 0; part < 3; part++ {
			r := make([]uint32, 960)
			for i := range r {
				// Separate groups. The three nearby versions share most of a run,
				// using varying positions in the large reachability table.
				idx := (group*1901 + i*57 + part*57) % n
				if n > 128000 {
					idx = group*2000 + i + part*37
				}
				r[i] = uint32(idx)
				tbl.lens[idx] = int64(16384 + idx%11*4096)
			}
			ms = append(ms, wholeMember{refs: r})
			at = append(at, packLoc{pack: int32(group % 7), off: uint64(len(r)) * uint64(56-group)})
		}
	}
	return tbl, ms, at
}
func ma2709Stock(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) ([][]int32, *wholePlan) {
	g := ma2709StockWholeGroups(tbl, ms, at)
	p := planWholeGroups(tbl, ms, g, budget, wholeScratch(tbl))
	return g, p
}
func ma2709Reused(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) ([][]int32, *wholePlan) {
	scratch := make([]int32, tbl.len())
	g := wholeGroupsInto(ms, at, scratch)
	p := planWholeGroups(tbl, ms, g, budget, scratch)
	return g, p
}
func TestMA2709GroupingScratchExact(t *testing.T) {
	for _, n := range []int{2048, 262144, 1048576} {
		tbl, ms, at := ma2709Input(n)
		for _, budget := range []int64{0, 8 << 20, 64 << 20} {
			ag, a := ma2709Stock(tbl, ms, at, budget)
			bg, b := ma2709Reused(tbl, ms, at, budget)
			if !reflect.DeepEqual(ag, bg) || a.peak != b.peak || !slices.Equal(a.seqM, b.seqM) || !slices.Equal(a.seqR, b.seqR) || !slices.Equal(a.reads, b.reads) || !slices.Equal(a.uses, b.uses) {
				t.Fatal("group or schedule differs", n, budget)
			}
			t.Logf("MA2709 table=%d groups=%d refs=%d reads=%d budget=%d exact", n, len(ag), len(a.seqR), len(a.reads), budget)
		}
	}
}

var ma2709Plan *wholePlan

func BenchmarkMA2709GroupAndPlan(b *testing.B) {
	for _, n := range []int{262144, 1048576} {
		tab, ms, at := ma2709Input(n)
		for _, v := range []struct {
			name string
			fn   func(*digestTable, []wholeMember, []packLoc, int64) ([][]int32, *wholePlan)
		}{{"stock", ma2709Stock}, {"reused", ma2709Reused}} {
			b.Run(fmt.Sprintf("%d/%s", n, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_, ma2709Plan = v.fn(tab, ms, at, 64<<20)
				}
			})
		}
	}
}
