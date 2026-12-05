package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

type ma35Shape struct {
	levels, digests, manifestEvery int
	retire, copies                 bool
}

func ma35Sum(k int) [32]byte {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(k))
	return sha256.Sum256(b[:])
}

func ma35Fixture(sh ma35Shape) (*packState, [][32]byte) {
	const packsPerLevel = 16
	st := &packState{packs: make([]packInfo, sh.levels*packsPerLevel)}
	sums := make([][32]byte, sh.digests)
	for i := range sums {
		sums[i] = ma35Sum(i)
	}
	var dead []int32
	for level := 0; level < sh.levels; level++ {
		var recs []locRec
		for local := 0; local < packsPerLevel; local++ {
			p := level*packsPerLevel + local
			st.packs[p] = packInfo{id: fmt.Sprintf("p%d", p), tier: tier((local + level) % 3), size: packFixedBytes, open: local == 15 && level != 0}
			if sh.retire && local == 3 {
				dead = append(dead, int32(p))
			}
		}
		add := func(i, local int) {
			p := uint32(level*packsPerLevel + local)
			pack := &st.packs[p]
			st := uint32(30 + i%176)
			codec := byte(packCodecRaw)
			if i%29 == 4 {
				codec = packCodecNative
			}
			if i%281 == 9 {
				codec = packCodecDict
			}
			e := packEntry{sha: sums[i], off: uint64(pack.size) + packRecordHeaderSize, stored: st, logical: 400, codec: codec}
			pack.count(&e)
			pack.records++
			pack.size += int64(st) + packRecordBytes
			recs = append(recs, mkLocRec(&e, p, pack.tier))
		}
		for i := range sums {
			if i%sh.levels == level || sh.copies && (i/7+1)%sh.levels == level && i%7 < 2 {
				add(i, i%packsPerLevel)
				if sh.copies && i%13 == 0 {
					add(i, (i+1)%packsPerLevel)
				}
			}
		}
		st.levels = append(st.levels, buildLocIndexF(recs, func(a, b *locRec) { panic("unintended length clash") }, sh.levels > 1))
	}
	if len(dead) > 0 {
		st = st.withoutPacks(dead)
	}
	return st, sums
}

func ma35Live(sums [][32]byte, stride, manifestEvery int) *liveSet {
	n := len(sums) / max(1, stride)
	l := &liveSet{newDigestTable(n), newDigestTable(n / max(1, manifestEvery))}
	if stride == 0 {
		return l
	}
	for i := 0; i < len(sums); i += stride {
		if manifestEvery > 0 && i/stride%manifestEvery == 0 {
			l.manifests.put(sums[i], 0)
			if i/stride%2 == 1 {
				continue
			} // both overlap and manifest-only
		}
		l.chunks.put(sums[i], 400)
	}
	for i := 0; i < n/19; i++ {
		l.chunks.put(ma35Sum(len(sums)+i), 400)
	} // truly loose / absent equivalents
	return l
}

var ma35UsageSink []packUsage
var ma35Variants = []struct {
	name string
	fn   func(*packState, *liveSet) []packUsage
}{
	{"baseline", ma35Reference}, {"production", packUsagesForState}, {"sparse", ma35Sparse}, {"probe", ma35Probe},
	{"merge", ma35Merge}, {"bounded", ma35Bounded}, {"combo", ma35Combo}, {"forcedLookup", ma35AlwaysProbe},
}

func ma35Selected(us []packUsage, cap int64) ([]packUsage, [3]int64) {
	var selected []packUsage
	for _, u := range us {
		if u.fullyDead() || u.partiallyDead() && u.Utilization*100 < 50 {
			selected = append(selected, u)
		}
	}
	r := MaintReport{}
	selected = selectMaintRewriteBytes(selected, cap, &r)
	return selected, [3]int64{r.RewriteSourceBytes, r.DeadSourceBytes, r.DeferredSourceBytes}
}

func ma35Assert(t testing.TB, st *packState, live *liveSet) {
	t.Helper()
	want := ma35Reference(st, live)
	for _, v := range ma35Variants[1:] {
		got := v.fn(st, live)
		if !slices.Equal(got, want) {
			for i := range min(len(want), len(got)) {
				if got[i] != want[i] {
					t.Fatalf("%s pack %d got=%+v want=%+v", v.name, i, got[i], want[i])
				}
			}
			t.Fatalf("%s length changed %d != %d", v.name, len(got), len(want))
		}
		for _, cap := range []int64{1, 4 << 20, 64 << 20} {
			a, x := ma35Selected(got, cap)
			b, y := ma35Selected(want, cap)
			if x != y || !slices.Equal(a, b) {
				t.Fatalf("%s budget %d changed selection: %v %v", v.name, cap, x, y)
			}
		}
	}
}

func TestMA35PackUsageExact(t *testing.T) {
	cases := 0
	for _, n := range []int{17, 4097, 19200} {
		for _, levels := range []int{1, 3, 6} {
			for _, copies := range []bool{false, true} {
				sh := ma35Shape{levels: levels, digests: n, copies: copies, retire: copies}
				st, sums := ma35Fixture(sh)
				for _, dense := range []int{0, 1, 2, 8, 64, 257} {
					for _, m := range []int{0, 5} {
						ma35Assert(t, st, ma35Live(sums, dense, m))
						cases++
					}
				}
			}
		}
	}
	t.Logf("MA35 exact fixture cells=%d, complete usage and fixed budget ordering", cases)
}

func BenchmarkMA35PackUsage(b *testing.B) {
	for _, levels := range []int{1, 4} {
		st, sums := ma35Fixture(ma35Shape{levels: levels, digests: 131072, copies: levels > 1, retire: levels > 1})
		for _, stride := range []int{1, 8, 32, 128, 256, 1024} {
			for _, me := range []int{0, 7} {
				live := ma35Live(sums, stride, me)
				for _, v := range ma35Variants {
					if v.name == "production" || v.name == "bounded" || v.name == "combo" {
						continue
					}
					b.Run(fmt.Sprintf("levels%d/stride%d/man%d/%s", levels, stride, me, v.name), func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							ma35UsageSink = v.fn(st, live)
						}
					})
				}
			}
		}
	}
}
