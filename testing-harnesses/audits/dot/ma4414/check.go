package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA4414PlacementRoster(t *testing.T) {
	for _, n := range []int{16, 4096, 32768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			st := &packState{packs: make([]packInfo, n+1)}
			order := make([]int32, n)
			cls := make(map[int32]packClass, n)
			for j := range n + 1 {
				st.packs[j] = packInfo{id: fmt.Sprint(j), tier: tierHot}
				if j < n {
					order[j] = int32(j)
					cls[int32(j)] = packClass{keep: 1, keepStored: int64(j)}
				}
			}
			g := newLiveGraph(0)
			g.flipP = map[[32]byte]struct{}{}
			s := &Store{graph: g}
			tg := &tierTargets{g: g}
			reset := func() { s.place = &placeCache{g: g, st: st, cls: cls, roster: order} }
			compare := func(label string, x []int32, altered func()) {
				reset()
				altered()
				var a PlacementReport
				wa := s.ma4414PlaceClassesStock(st, x, tg, &a)
				reset()
				altered()
				var b PlacementReport
				wb := s.placeClasses(st, x, tg, &b)
				if a.Classified != b.Classified || !reflect.DeepEqual(wa, wb) {
					t.Fatal("selection mismatch", label, len(wa), len(wb))
				}
				tg.tr = nil
			}
			compare("same", order, func() {})
			other := append([]int32(nil), order...)
			other[n-1] = int32(n)
			compare("changed-final", other, func() {})
			compare("missing-class", order, func() {
				x := make(map[int32]packClass, n)
				for k, v := range cls {
					if k != 0 {
						x[k] = v
					}
				}
				s.place.cls = x
			})
			compare("new-transient", order, func() { tg.tr = map[[32]byte]tier{{0xaa}: tierCold} })
			compare("previous-transient", order, func() { s.place.tr = map[[32]byte]tier{{0xaa}: tierCold} })
			compare("unknown-flips", order, func() { g.flipP = nil })
			g.flipP = map[[32]byte]struct{}{}
			for r := range 6 {
				for j := range 2 {
					arm := (r + j) % 2
					reset()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var got map[int32]packClass
					var pr PlacementReport
					for range 8 {
						if arm == 0 {
							got = s.ma4414PlaceClassesStock(st, order, tg, &pr)
						} else {
							got = s.placeClasses(st, order, tg, &pr)
						}
					}
					timeNS := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(got, cls) || pr.Classified != 0 {
						t.Fatal("warm roster changed", n, arm)
					}
					t.Logf("MA4414 roster=%d round=%d arm=%d alloc=%d wall_ns=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, timeNS)
				}
			}
		})
	}
}
