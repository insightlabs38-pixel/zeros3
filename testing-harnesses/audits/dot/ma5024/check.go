package ma5024

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func names(t tier) string { return [...]string{"hot", "warm", "cold"}[t] }

func fixture(n, candidates int, seed uint64, adversarial bool) (*packState, []packUsage, map[[2]string]*retireEnt) {
	r := rand.New(rand.NewPCG(seed, 47))
	st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
	d := make([]packUsage, 0, candidates)
	p := make(map[[2]string]*retireEnt, candidates+13)
	for i := range st.packs {
		// A fixed-width prefix forces the comparators to read more than
		// the first handful of bytes, like many unrelated hex digests.
		x := fmt.Sprintf("%064x", r.Uint64())
		if i > 0 && i%19 == 0 {
			x = st.packs[i-1].id // legitimate across tiers; also stress exact duplicate ordinal sets
		}
		st.packs[i] = packInfo{id: x, tier: tier(r.IntN(3))}
		if i%13 == 0 {
			st.gone[i>>6] |= 1 << (uint(i) & 63)
		}
	}
	for i := range candidates {
		j := r.IntN(n)
		item := st.packs[j]
		id := item.id
		if adversarial && i%17 == 0 {
			id = strings.Repeat("a", 64) // pending key with no current descriptor
		}
		nm := names(item.tier)
		if adversarial && i%23 == 0 {
			nm = names((item.tier + 1) % 3) // ledger key vs typed physical match
		}
		d = append(d, packUsage{idx: int32(n - j - 1), tier: item.tier, Tier: nm, ID: id})
		if i%11 != 0 {
			p[[2]string{nm, id}] = &retireEnt{swapped: i%10 == 0}
		}
	}
	for i := range min(13, n) {
		p[[2]string{"ghost", st.packs[i].id}] = &retireEnt{swapped: true}
	}
	return st, d, p
}
func clone(p map[[2]string]*retireEnt) map[[2]string]*retireEnt {
	next := make(map[[2]string]*retireEnt, len(p))
	for k, v := range p {
		c := *v
		next[k] = &c
	}
	return next
}

func TestAllSwapOrdinalEffects(t *testing.T) {
	total := 0
	for _, n := range []int{10, 63, 64, 257, 8192} {
		for _, d := range []int{0, 1, 8, 15, 16, 17, 48, 256} {
			for seed := uint64(1); seed <= 9; seed++ {
				st, doom, ledger := fixture(n, d, seed, seed%2 == 1)
				a, b := clone(ledger), clone(ledger)
				stock, scan := stockSwapOrdinals(st, doom, a), collectSwapOrdinals(st, doom, b)
				slices.Sort(stock)
				slices.Sort(scan)
				// withoutPacks consumes a set. Duplicate writes are idempotent.
				if !slices.Equal(slices.Compact(stock), slices.Compact(scan)) {
					t.Fatalf("ordinals changed n=%d d=%d seed=%d", n, d, seed)
				}
				for k, before := range a {
					if *before != *b[k] {
						t.Fatalf("ledger entry changed: %+v", k)
					}
				}
				total++
			}
		}
	}
	t.Logf("%d layouts; exact ordinal bits and retirement ledger", total)
}

var ordinalSink []int32

func BenchmarkSwapOrdinals(b *testing.B) {
	for _, fixtureCount := range [][2]int{{64, 16}, {256, 8}, {256, 16}, {4096, 16}, {4096, 32}, {16384, 128}, {65536, 256}} {
		packs, candidates := fixtureCount[0], fixtureCount[1]
		st, d, p := fixture(packs, candidates, uint64(packs), false)
		for _, item := range []struct {
			name string
			f    func(*packState, []packUsage, map[[2]string]*retireEnt) []int32
		}{
			{"stock", stockSwapOrdinals}, {"scan", collectSwapOrdinals},
		} {
			b.Run(fmt.Sprintf("P%d_D%d/%s", packs, candidates, item.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ordinalSink = item.f(st, d, p)
				}
			})
		}
	}
}
