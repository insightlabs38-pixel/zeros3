package ma5024

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"
)

func guardData(packs, candidates, active int, sharedPrefix bool) (*packState, []packUsage, map[[2]string]*retireEnt) {
	st := &packState{packs: make([]packInfo, packs), gone: make([]uint64, (packs+63)/64)}
	var sample [16]byte
	binary.LittleEndian.PutUint64(sample[8:], 0x20947ef5172acbd9)
	for i := range st.packs {
		binary.LittleEndian.PutUint64(sample[:], uint64(i))
		dg := sha256.Sum256(sample[:])
		kind := tier(dg[26] % 3)
		if sharedPrefix {
			clear(dg[:24])
		}
		st.packs[i] = packInfo{id: hex.EncodeToString(dg[:]), tier: kind}
		if i%29 == 0 {
			st.gone[i>>6] |= 1 << (uint(i) & 63)
		}
	}
	list := make([]packUsage, candidates)
	pending := make(map[[2]string]*retireEnt, active)
	for j := range list {
		i := (j*32749 + 37) % packs
		p := st.packs[i]
		group := [...]string{"hot", "warm", "cold"}[p.tier]
		list[j] = packUsage{ID: p.id, Tier: group, tier: p.tier, idx: int32(packs - i - 1)}
		// Spread active entries across all requested candidates, not just the first.
		if (j*active)/candidates != ((j+1)*active)/candidates {
			pending[[2]string{group, p.id}] = &retireEnt{swapped: j%7 == 0}
		}
	}
	return st, list, pending
}
func cloneGuard(p map[[2]string]*retireEnt) map[[2]string]*retireEnt {
	m := make(map[[2]string]*retireEnt, len(p))
	for k, v := range p {
		x := *v
		m[k] = &x
	}
	return m
}

func TestMA5036ExactGuardBits(t *testing.T) {
	cases := 0
	for _, packs := range []int{4095, 4096, 8192} {
		for _, n := range []int{0, 1, 8, 31, 32, 33, 64, 128, 256} {
			for _, shared := range []bool{false, true} {
				st, doomed, m := guardData(packs, 256, n, shared)
				if len(m) != n {
					t.Fatalf("fixture has %d registered entries instead of %d", len(m), n)
				}
				l, r := cloneGuard(m), cloneGuard(m)
				a, b := stockSwapOrdinals(st, doomed, l), collectSwapOrdinals(st, doomed, r)
				slices.Sort(a)
				slices.Sort(b)
				if !slices.Equal(a, b) {
					t.Fatalf("actual retire bits changed p=%d active=%d", packs, n)
				}
				for k, x := range l {
					if x.swapped != r[k].swapped {
						t.Fatal("ledger state changed")
					}
				}
				cases++
			}
		}
	}
	t.Logf("MA5036 exact %d cutoff, cancelled and full digest controls", cases)
}

var keepMA5036 []int32

func BenchmarkMA5036Guard(b *testing.B) {
	for _, shape := range []struct{ p, d, a int }{
		{4095, 64, 64}, {4096, 256, 1}, {4096, 256, 31}, {4096, 256, 32}, {4096, 256, 64},
		{16384, 128, 128}, {65536, 256, 256},
	} {
		for _, prefix := range []bool{false, true} {
			st, rows, ledger := guardData(shape.p, shape.d, shape.a, prefix)
			label := "sha256"
			if prefix {
				label = "common-prefix"
			}
			for _, arm := range []struct {
				name string
				f    func(*packState, []packUsage, map[[2]string]*retireEnt) []int32
			}{
				{"stock", stockSwapOrdinals}, {"guard", collectSwapOrdinals},
			} {
				b.Run(fmt.Sprintf("%s/P%d_D%d_A%d/%s", label, shape.p, shape.d, shape.a, arm.name), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						keepMA5036 = arm.f(st, rows, ledger)
					}
				})
			}
		}
	}
}
