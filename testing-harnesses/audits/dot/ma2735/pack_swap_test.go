package main

import (
	"context"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"
)

func ma2735Stock(st *packState, retiring map[[2]string]*retireEnt, doomed []packUsage) []int32 {
	var idx []int32
	for _, u := range doomed {
		e := retiring[[2]string{u.Tier, u.ID}]
		if e == nil {
			continue
		}
		for i, p := range st.packs {
			if p.tier == u.tier && p.id == u.ID && !st.isGone(uint32(i)) {
				idx = append(idx, int32(i))
			}
		}
		e.swapped = true
	}
	return idx
}

func ma2735Fixture(n, m int, seed int64) (*packState, []packUsage, map[[2]string]*retireEnt) {
	r := rand.New(rand.NewSource(seed))
	st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
	for i := range st.packs {
		// Moved indices, synthetic duplicate identities within and across tiers,
		// and already invisible rows are all covered.
		st.packs[i] = packInfo{id: fmt.Sprintf("%064x", r.Intn(max(1, n-n/5))), tier: tier(r.Intn(int(numTiers)))}
		if r.Intn(9) == 0 {
			st.gone[i/64] |= 1 << uint(i%64)
		}
	}
	pending := map[[2]string]*retireEnt{}
	for i := 0; i < 10; i++ {
		pending[[2]string{"hot", fmt.Sprintf("unrelated-%d", i)}] = &retireEnt{size: int64(i), swapped: i%2 == 0}
	}
	var d []packUsage
	for i := 0; i < m; i++ {
		if n == 0 {
			break
		}
		x := r.Intn(n)
		p := st.packs[x]
		d = append(d, packUsage{idx: int32((x + 7) % n), tier: p.tier, Tier: p.tier.String(), ID: p.id})
		if i%11 == 0 {
			delete(pending, [2]string{p.tier.String(), p.id})
		} else {
			pending[[2]string{p.tier.String(), p.id}] = &retireEnt{size: int64(i), swapped: i%7 == 0}
		}
	}
	return st, d, pending
}

func TestMA2735ExactSwapBitmap(t *testing.T) {
	rnd := rand.New(rand.NewSource(2735))
	for i := 0; i < 700; i++ {
		n, m := rnd.Intn(1542), rnd.Intn(180)
		if i%3 == 0 {
			n, m = rnd.Intn(36), rnd.Intn(12)
		}
		st, d, pending := ma2735Fixture(n, m, int64(i))
		other := maps.Clone(pending)
		for k, v := range pending {
			w := *v
			other[k] = &w
		}
		a, b := ma2735Stock(st, pending, d), markSwapPackIndices(st, other, d)
		x, y := st.withoutPacks(a), st.withoutPacks(b)
		if !slices.Equal(x.gone, y.gone) || !maps.EqualFunc(pending, other, func(p, q *retireEnt) bool { return *p == *q }) {
			t.Fatal("swap changed", i, n, m, len(a), len(b))
		}
	}
}

func TestMA2735OnlineWideRetirement(t *testing.T) {
	g1CDCSpecific(t, "controlled packed-maintenance accounting and chunk layout")
	old := b4FixturePackBytes
	b4FixturePackBytes = 24 << 10
	defer func() { b4FixturePackBytes = old }()
	dir, want := b4Fixture(t, 72, 48<<10)
	s := b4OpenMaint(t, dir)
	defer s.Close()
	for i := 0; i < 72; i++ {
		if i%3 == 0 {
			continue
		}
		key := fmt.Sprintf("k%03d", i)
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	b4Prune(t, s)
	before := s.packSnap()
	o := b4Opts()
	o.TargetBytes = 128 << 10
	rep, e := s.maintainOnline(context.Background(), o)
	mustOK(t, e)
	if rep.PacksRetired < 16 {
		t.Fatal("wide path not exercised", len(before.packs), rep.PacksRetired, rep.Deferred)
	}
	b4Check(t, s, want)
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
	t.Logf("MA2735 original_pack_rows=%d retired=%d survivors=%d swap_us=%d freeze_us=%d", len(before.packs), rep.PacksRetired, len(want), rep.SwapMicros, rep.FreezeMicros)
}

var ma2735SwapRows []int32

func BenchmarkMA2735SwapPackIndices(b *testing.B) {
	for _, v := range [][2]int{{256, 4}, {4096, 16}, {32768, 256}, {65536, 2048}} {
		st, d, retire := ma2735Fixture(v[0], v[1], 2735)
		for _, fast := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%d/fast_%v", v[0], v[1], fast), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if fast {
						ma2735SwapRows = markSwapPackIndices(st, retire, d)
					} else {
						ma2735SwapRows = ma2735Stock(st, retire, d)
					}
				}
			})
		}
	}
}
