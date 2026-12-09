package main

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"testing"
)

// df63N reads ZEROS3_DF63_N (records), default def.
func df63N(def int) int {
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF63_N")); err == nil && v > 0 {
		return v
	}
	return def
}

// df63Entries is n index entries of one pack with uniform random digests;
// every dupEvery-th one repeats a digest of universe (a copy in another pack).
func df63Entries(rng *rand.Rand, n, dupEvery int, universe [][32]byte) []packEntry {
	es := make([]packEntry, n)
	off := uint64(packHeaderSize + packRecordHeaderSizeV2)
	for i := range es {
		e := &es[i]
		if dupEvery > 0 && i%dupEvery == dupEvery-1 && len(universe) > 0 {
			e.sha = universe[rng.Intn(len(universe))]
		} else {
			rng.Read(e.sha[:])
		}
		e.stored, e.logical, e.codec, e.v2 = 512, 512, packCodecRaw, true
		e.off = off
		off += 512 + packRecordHeaderSizeV2
	}
	return es
}

// df63Recs is the records of packs packs of n/packs entries each, in pack
// order (as a reload produces them), with a duplicate every dupEvery records.
func df63Recs(seed int64, n, packs, dupEvery int) []locRec {
	rng := rand.New(rand.NewSource(seed))
	recs := make([]locRec, 0, n)
	var universe [][32]byte
	per := n / packs
	for p := range packs {
		es := df63Entries(rng, per, dupEvery, universe)
		for i := range es {
			recs = append(recs, mkLocRec(&es[i], uint32(p), tierHot))
			if i%64 == 0 {
				universe = append(universe, es[i].sha)
			}
		}
	}
	return recs
}

// BenchmarkDF63Build times buildLocIndexF (group, sort, dedupe, table and
// filter) over ZEROS3_DF63_N records of 5 packs, 1/64 of them repeats.
func BenchmarkDF63Build(b *testing.B) {
	n := df63N(400000)
	src := df63Recs(1, n, 5, 64)
	recs := make([]locRec, n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		recs = append(recs[:0], src...)
		b.StartTimer()
		buildLocIndexF(recs, func(_, _ *locRec) {}, true)
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*n), "ns/rec")
}

// df63State is a resident snapshot: one base level of n records (an open),
// then pubs published packs of per records each (settled as publishes are).
func df63State(tb testing.TB, n, pubs, per int) (*packState, [][32]byte) {
	rng := rand.New(rand.NewSource(7))
	st := &packState{}
	var members [][32]byte
	base := df63Entries(rng, n, 64, nil)
	var err error
	if st, err = st.withPack(packInfo{id: "base", tier: tierHot}, base); err != nil {
		tb.Fatal(err)
	}
	for i := range base {
		members = append(members, base[i].sha)
	}
	for p := range pubs {
		es := df63Entries(rng, per, 64, members)
		if st, err = st.withPack(packInfo{id: fmt.Sprint("p", p), tier: tierHot}, es); err != nil {
			tb.Fatal(err)
		}
		for i := range es {
			members = append(members, es[i].sha)
		}
	}
	return st, members
}

// df63Probes is m digests, a fraction hit/100 of them members.
func df63Probes(seed int64, members [][32]byte, m, hit int) [][32]byte {
	rng := rand.New(rand.NewSource(seed))
	out := make([][32]byte, m)
	for i := range out {
		if rng.Intn(100) < hit {
			out[i] = members[rng.Intn(len(members))]
		} else {
			rng.Read(out[i][:])
		}
	}
	return out
}

// BenchmarkDF63Lookup times best and bestMany on a resident snapshot of
// ZEROS3_DF63_N base records plus 23 published packs of 1024 records.
func BenchmarkDF63Lookup(b *testing.B) {
	n := df63N(400000)
	st, members := df63State(b, n, 23, 1024)
	b.Logf("levels=%d sizes=%v", len(st.levels), func() (s []int) {
		for _, ix := range st.levels {
			s = append(s, ix.size())
		}
		return
	}())
	for _, hit := range []int{0, 30, 100} {
		probes := df63Probes(int64(hit), members, 1<<16, hit)
		b.Run(fmt.Sprintf("best/hit%d", hit), func(b *testing.B) {
			found := 0
			for i := 0; i < b.N; i++ {
				if st.best(&probes[i&(len(probes)-1)]) != nil {
					found++
				}
			}
		})
		b.Run(fmt.Sprintf("bestMany/hit%d", hit), func(b *testing.B) {
			out := make([]*locRec, 64)
			for i := 0; i < b.N; i += 64 {
				k := i & (len(probes) - 1)
				st.bestMany(probes[k:k+64], out)
			}
		})
	}
}

var _ = binary.BigEndian
