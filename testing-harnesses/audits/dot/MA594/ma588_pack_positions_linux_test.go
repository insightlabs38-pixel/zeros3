package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func ma588Table(n int) *packState {
	st := &packState{packs: make([]packInfo, n)}
	for i := range st.packs {
		st.packs[i].id = fmt.Sprintf("%016x", i)
		st.packs[i].tier = tier(i % 3)
	}
	return st
}
func ma588Oracle(before, after *packState) bool {
	now := map[[2]string]bool{}
	for i, p := range after.packs {
		if !after.isGone(uint32(i)) {
			now[[2]string{p.tier.String(), p.id}] = true
		}
	}
	for i, p := range before.packs {
		if !before.isGone(uint32(i)) && !now[[2]string{p.tier.String(), p.id}] {
			return true
		}
	}
	return false
}
func TestMA588ExactPackMembership(t *testing.T) {
	for _, n := range []int{0, 1, 16, 127, 1024} {
		original := ma588Table(n)
		g := liveGraph{packs: graphPackSet(original)}
		rng := rand.New(rand.NewSource(588))
		for round := range 512 {
			now := &packState{packs: slices.Clone(original.packs)}
			if n > 0 {
				i := rng.Intn(n)
				if round&1 != 0 {
					j := rng.Intn(n)
					now.packs[i], now.packs[j] = now.packs[j], now.packs[i]
				}
				if round&2 != 0 {
					now.gone = make([]uint64, (n+63)/64)
					now.gone[i>>6] |= 1 << uint(i&63)
				}
				if round&4 != 0 {
					now.packs = append(now.packs, now.packs[i])
				}
				if round&8 != 0 {
					now.packs[i].tier = tier((int(now.packs[i].tier) + 1) % 3)
				}
				if round&16 != 0 {
					now.packs = append(now.packs[:i], now.packs[i+1:]...)
					now.gone = nil
				}
			}
			if w, given := ma588Oracle(original, now), g.packsLost(now); w != given {
				t.Fatalf("different exact pack presence: len=%d round=%d got=%t want=%t", n, round, given, w)
			}
		}
	}
}

var ma588Lost bool

func BenchmarkMA588NativePackIdentity(b *testing.B) {
	for _, n := range []int{16, 256, 2048} {
		old := ma588Table(n)
		g := liveGraph{packs: graphPackSet(old)}
		for _, mode := range []string{"identical", "append", "permuted", "retired", "four-retired", "small-reorder", "five-retired", "retired-but-duplicate"} {
			st := &packState{packs: slices.Clone(old.packs)}
			switch mode {
			case "append":
				next := packInfo{id: "added", tier: tierWarm}
				st.packs = append(st.packs, next)
			case "permuted":
				slices.Reverse(st.packs)
			case "retired":
				st.gone = []uint64{1}
			case "four-retired":
				st.gone = []uint64{1<<0 | 1<<3 | 1<<7 | 1<<11}
			case "five-retired":
				st.gone = []uint64{1<<0 | 1<<3 | 1<<7 | 1<<11 | 1<<13}
			case "small-reorder":
				st.packs[1], st.packs[n-2] = st.packs[n-2], st.packs[1]
			case "retired-but-duplicate":
				st.packs = append(st.packs, st.packs[0])
				st.gone = []uint64{1}
			}
			want := ma588Oracle(old, st)
			b.Run(fmt.Sprintf("%d/%s", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					ma588Lost = g.packsLost(st)
				}
				if ma588Lost != want {
					b.Fatal("exact benchmark oracle checksum differs")
				}
			})
		}
	}
}
