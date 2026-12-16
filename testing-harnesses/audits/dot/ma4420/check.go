package main

import (
	"cmp"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func planOrder4420(st *packState, known map[[2]string]bool, chosen map[int32]bool) []int32 {
	var order []int32
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) && !chosen[int32(i)] && known[[2]string{p.tier.String(), p.id}] {
			order = append(order, int32(i))
		}
	}
	slices.SortFunc(order, func(a, b int32) int {
		return cmp.Or(cmp.Compare(st.packs[a].tier, st.packs[b].tier), cmp.Compare(st.packs[a].id, st.packs[b].id))
	})
	return order
}

type cache4420 struct {
	st        *packState
	sorted    []int32
	ambiguous bool
}

func (s *cache4420) order(st *packState, known map[[2]string]bool, chosen map[int32]bool) []int32 {
	if s.st != st {
		s.st = st
		s.sorted = nil
		s.ambiguous = false
		for i, p := range st.packs {
			if !p.open && !st.isGone(uint32(i)) {
				s.sorted = append(s.sorted, int32(i))
			}
		}
		cmpIdx := func(a, b int32) int {
			return cmp.Or(cmp.Compare(st.packs[a].tier, st.packs[b].tier), cmp.Compare(st.packs[a].id, st.packs[b].id))
		}
		slices.SortFunc(s.sorted, cmpIdx)
		for i := 1; i < len(s.sorted); i++ {
			if cmpIdx(s.sorted[i-1], s.sorted[i]) == 0 {
				s.ambiguous = true
				s.sorted = nil
				break
			}
		}
	}
	if s.ambiguous {
		return planOrder4420(st, known, chosen)
	}
	var out []int32
	borrowed := true
	for j, idx := range s.sorted {
		p := &st.packs[idx]
		if known[[2]string{p.tier.String(), p.id}] && !chosen[idx] {
			if !borrowed {
				out = append(out, idx)
			}
		} else if borrowed {
			borrowed = false
			if j > 0 {
				out = append(out, s.sorted[:j]...)
			}
		}
	}
	if borrowed {
		return s.sorted
	}
	return out
}
func TestMA4420StablePlacementOrder(t *testing.T) {
	for _, n := range []int{32, 4096, 32768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
			known := map[[2]string]bool{}
			for j := range n {
				p := packInfo{id: fmt.Sprintf("%064x", (j*571+359)%n), tier: tier(j % 3), open: j%37 == 1}
				st.packs[j] = p
				if j%71 == 2 {
					st.gone[j>>6] |= 1 << uint(j&63)
				}
				known[[2]string{p.tier.String(), p.id}] = true
			}
			for _, drop := range []int{0, 16, 50, 100} {
				ks := map[[2]string]bool{}
				chosen := map[int32]bool{}
				for j, p := range st.packs {
					if drop != 100 && j%100 >= drop/2 {
						ks[[2]string{p.tier.String(), p.id}] = true
					}
					if (j*13+3)%100 < drop/2 {
						chosen[int32(j)] = true
					}
				}
				cs := new(cache4420)
				ref := planOrder4420(st, ks, chosen)
				if got := cs.order(st, ks, chosen); !reflect.DeepEqual(ref, got) {
					t.Fatal("first order changed", drop, len(ref), len(got))
				}
				for r := range 5 {
					for j := range 2 {
						arm := (r + j) % 2
						var g, h runtime.MemStats
						runtime.ReadMemStats(&g)
						var got []int32
						begin := time.Now()
						for range 10 {
							if arm == 0 {
								got = planOrder4420(st, ks, chosen)
							} else {
								got = cs.order(st, ks, chosen)
							}
						}
						elapsed := time.Since(begin).Nanoseconds()
						runtime.ReadMemStats(&h)
						if !reflect.DeepEqual(ref, got) {
							t.Fatal("warm order changed", drop, len(ref), len(got))
						}
						t.Logf("MA4420 n=%d drop=%d arm=%d round=%d alloc=%d wall=%d", n, drop, arm, r, h.TotalAlloc-g.TotalAlloc, elapsed)
					}
				}
			}
			next := &packState{packs: slices.Clone(st.packs), gone: st.gone}
			next.packs[3] = next.packs[0]
			c := new(cache4420)
			c.order(st, known, nil)
			x, y := c.order(next, known, nil), planOrder4420(next, known, nil)
			if !c.ambiguous || !reflect.DeepEqual(x, y) {
				t.Fatal("duplicate changed ordering", n)
			}
		})
	}
}
