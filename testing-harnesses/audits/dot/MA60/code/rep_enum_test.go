package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestMA60RepresentationEnumeration(t *testing.T) {
	for _, staged := range []bool{false, true} {
		t.Run(fmt.Sprint("staged=", staged), func(t *testing.T) {
			l := newAuthLab(t)
			for _, o := range repFixtures(t) {
				l.put(o.name, o.data)
			}
			// Distinct compressed byte sequences built from an identical, eligible source.
			raw := b5Text(98123, 212<<10)
			for i := range 5 {
				l.put(fmt.Sprintf("codec/%d", i), df3Gzip(t, raw, fmt.Sprintf("version-%d", i)))
			}
			p := OptimizePolicy{Profile: "archive", StageReps: staged,
				AuthPolicy: AuthPolicy{AllowRep: true, CodecReplay: true, MinRepGroup: 1, MinObject: 1, NoReadCost: true}, noPlanCache: true}.norm()
			var baseline [][33]byte
			for _, estimate := range []int64{-1, 3 << 30, 12 << 30} {
				g, e := l.s.rgBuild(t.Context(), p)
				mustOK(t, e)
				m := &authMigrator{ctx: t.Context(), s: l.s, pol: p.AuthPolicy, refs: map[[32]byte]int{},
					phys: map[[32]byte]int64{}, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{},
					wc: newAuthWinCache(authPlanWinCacheMax)}
				var eligible []int32
				// Keep the actual source/codec/CAS bytes small. Change only the
				// precomputed price of original CDC chunks used by the native graph.
				for i, n := range g.nodes {
					if !n.live || n.obj == nil {
						continue
					}
					eligible = append(eligible, int32(i))
					if estimate >= 0 {
						for _, c := range n.obj.man.Chunks {
							sum, e := decodeHexSHA256(c.SHA256)
							mustOK(t, e)
							m.phys[sum] = estimate
						}
					}
				}
				mustOK(t, g.repOpts(t.Context(), m, eligible))
				matches := make([][33]byte, 0)
				for _, n := range g.nodes {
					for _, o := range n.opts {
						if o.kind != rgRep || o.rep == nil {
							continue
						}
						if o.rep.root == nil || len(o.comps) == 0 {
							t.Fatal("incomplete representation escaped native proof")
						}
						var k [33]byte
						copy(k[:32], n.sha[:])
						k[32] = byte(o.rep.kind)
						matches = append(matches, k)
					}
				}
				var maximum int64
				for _, x := range m.groups {
					maximum = max(maximum, x.CDCBytes)
				}
				t.Logf("MA60REP staged=%v per_chunk_modeled_bytes=%d largest_group_cdc_bytes=%d options=%d", staged, estimate, maximum, len(matches))
				g.close()
				if estimate < 0 {
					baseline = matches
					if len(baseline) == 0 {
						t.Fatal("control produced no real structural representations")
					}
				} else {
					if maximum < 9<<30 {
						t.Fatal("price control did not cross the signed conversion boundary")
					}
					if !slices.Equal(matches, baseline) {
						t.Errorf("modeled price suppressed valid native representation candidates: %d/%d", len(matches), len(baseline))
					}
				}
			}
			l.exact("representation enumeration did not change stored objects")
		})
	}
}
