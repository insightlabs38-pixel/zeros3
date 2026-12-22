package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
	"time"
)

// The real locator and live-graph types are used; this is a controlled
// in-memory selection-cost lane, not a claim about device I/O.
func TestBacklogUsageRetirement58(t *testing.T) {
	for _, n := range []int{10000, 100000, 1000000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			const per = 128
			g := newLiveGraph(n)
			g.flipC = map[[32]byte]bool{}
			g.flipM = map[[32]byte]bool{}
			l := &liveSet{g: g, chunks: newDigestTable(0), manifests: newDigestTable(0)}
			packs := make([]packInfo, (n+per-1)/per+1)
			for i := range packs {
				packs[i] = packInfo{id: fmt.Sprintf("%064x", i+1), tier: tierWarm}
			}
			packs[0].tier = tierHot
			recs := make([]locRec, 0, n+per)
			var first []packEntry
			for i := 0; i < n; i++ {
				var x [8]byte
				binary.LittleEndian.PutUint64(x[:], uint64(i))
				sum := sha256.Sum256(x[:])
				e := packEntry{sha: sum, logical: 4096, stored: 4096, codec: packCodecRaw, off: uint64(64 + (i%per)*4136)}
				p := uint32(i / per)
				packs[p].records++
				var r locRec
				r.set(&e, p, packs[p].tier)
				recs = append(recs, r)
				// All live records in the retiring pack already have a verified
				// alternate logical location, like a successful carry.
				if p == 0 {
					first = append(first, e)
					var alt locRec
					last := uint32(len(packs) - 1)
					alt.set(&e, last, packs[last].tier)
					recs = append(recs, alt)
					packs[last].records++
				}
				if i%7 != 0 {
					j := g.chunks.slot(sum)
					g.chunks.lens[j] = 4096
					if !g.chunks.add(j, 1) {
						t.Fatal("add")
					}
				}
			}
			st := &packState{packs: packs, levels: []*locIndex{buildLocIndex(recs, nil)}}
			next := st.withoutPacks([]int32{0})
			base := usageCountsFull(st, l)
			oracle := usageCountsFull(next, l)
			s := &Store{graph: g, usage: &usageCache{g: g, st: st, tr: l, counts: slices.Clone(base)}}
			if _, ok := s.usageDelta(next, l); ok {
				t.Fatal("unproven retirement admitted")
			}
			for trial := 0; trial < 12; trial++ {
				s.usage = &usageCache{g: g, st: st, tr: l, counts: slices.Clone(base)}
				s.usage.rememberRetired(packUsage{ID: packs[0].id, Tier: packs[0].tier.String()}, first)
				var got, full []usageCount
				var ok bool
				var td, tf time.Duration
				d := func() { a := time.Now(); got, ok = s.usageDelta(next, l); td = time.Since(a) }
				f := func() { a := time.Now(); full = usageCountsFull(next, l); tf = time.Since(a) }
				if trial%2 == 0 {
					f()
					d()
				} else {
					d()
					f()
				}
				if !ok || !slices.Equal(got, oracle) || !slices.Equal(full, oracle) {
					t.Fatal("changed-primary counts differ")
				}
				t.Logf("trial=%d records=%d retired=%d full=%s delta=%s", trial, n, len(first), tf, td)
			}
		})
	}
}
