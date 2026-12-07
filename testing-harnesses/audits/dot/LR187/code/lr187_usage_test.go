package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lr187Usage(st *packState, live *liveSet, mode string) []packUsage {
	us := make([]packUsage, len(st.packs))
	for i, p := range st.packs {
		us[i] = packUsage{idx: int32(i), tier: p.tier, Tier: p.tier.String(), ID: p.id, Size: p.size, Records: p.records - p.dicts, CompressedRecs: p.deflated, LogicalBytes: p.logical - p.dictBytes,
			overhead: p.dictBytes + int64(p.dicts)*packRecordBytes}
	}
	tally := func(loc packLoc, manifest bool) {
		u := &us[loc.pack]
		u.LiveRecords++
		u.LiveBytes += int64(loc.stored)
		u.LiveLogicalBytes += int64(loc.logical)
		if manifest {
			u.LiveManifestRecords++
			u.LiveManifestLogicalBytes += int64(loc.logical)
		}
	}
	allowed := func(loc packLoc) bool {
		return !st.packs[loc.pack].open && loc.codec != packCodecDict && loc.codec != packCodecNativeDict
	}
	switch mode {
	case "sparse":
		for _, sum := range live.manifests.keys {
			if loc, ok := st.lookup(sum); ok && allowed(loc) {
				tally(loc, true)
			}
		}
		for _, sum := range live.chunks.keys {
			if live.hasManifest(sum) {
				continue
			}
			if loc, ok := st.lookup(sum); ok && allowed(loc) {
				tally(loc, false)
			}
		}
	case "fused":
		for sum, loc := range st.primaries() {
			if !allowed(loc) {
				continue
			}
			manifest := live.hasManifest(*sum)
			if manifest || live.chunks.has(*sum) {
				tally(loc, manifest)
			}
		}
	default:
		panic(mode)
	}

	for i := range us {
		u := &us[i]
		if st.packs[i].open {
			continue // never a candidate: maintenance seals open segments first
		}
		u.DeadRecords = u.Records - u.LiveRecords
		u.DeadBytes = u.Size - packFixedBytes - int64(u.Records)*packRecordBytes - u.overhead - u.LiveBytes
		if u.Size > 0 {
			u.Utilization = float64(u.livePhysical()) / float64(u.Size)
		}
		u.Reclaimable = u.Size - u.livePhysical()
	}
	if st.gone != nil {
		us = slices.DeleteFunc(us, func(u packUsage) bool { return st.isGone(uint32(u.idx)) })
	}
	return us
}

func lr187Fixture(n, levels, density, absent, dup int, seed uint64) (*packState, *liveSet) {
	const packs = 64
	st := &packState{packs: make([]packInfo, packs)}
	for i := range st.packs {
		st.packs[i] = packInfo{id: fmt.Sprintf("pack%02d", i), tier: tier(i % 3), size: packFixedBytes, open: i == 0}
	}
	digests := make([][32]byte, n)
	bins := make([][]locRec, levels)
	r := rand.New(rand.NewPCG(seed, 31))
	emit := func(j, k, l int, d [32]byte, codec byte) {
		p := &st.packs[k]
		logical := uint32(29 + j%211)
		stored := logical
		if codec != packCodecRaw {
			stored = logical / 2
		}
		e := packEntry{sha: d, logical: logical, stored: stored, codec: codec, off: uint64(p.size)}
		bins[l] = append(bins[l], mkLocRec(&e, uint32(k), p.tier))
		p.size += int64(stored) + packRecordBytes
		p.records++
		p.count(&e)
	}
	for j := range digests {
		digests[j] = sha256.Sum256(binary.AppendUvarint(nil, uint64(j)))
		codec := byte(packCodecRaw)
		if j%53 == 0 {
			codec = packCodecDict
		}
		if j%7 == 0 && codec == packCodecRaw {
			codec = packCodecDeflate
		}
		k := r.IntN(packs)
		l := r.IntN(levels)
		emit(j, k, l, digests[j], codec)
		if dup > 0 && j%dup == 0 {
			emit(j, (k+1)%packs, (l+1)%levels, digests[j], codec)
		}
	}
	for _, bin := range bins {
		if len(bin) > 0 {
			st.levels = append(st.levels, buildLocIndex(bin, nil))
		}
	}
	idx := r.Perm(n)
	d := n * density / 10000
	chunks, mans := newDigestTable(d), newDigestTable(d/3)
	for j, k := range idx[:d] {
		sum := digests[k]
		if absent > 0 && j%absent == 0 {
			sum = sha256.Sum256(binary.AppendUvarint(nil, uint64(n+k)))
		}
		if j%3 == 0 {
			mans.put(sum, 0)
		}
		if j%3 != 0 || j%9 == 0 {
			chunks.put(sum, 1)
		}
	}
	return st, &liveSet{chunks: chunks, manifests: mans}
}
func TestLR187PackCensusExact(t *testing.T) {
	for _, levels := range []int{1, 2, 4} {
		for _, density := range []int{0, 10, 100, 325, 2000, 10000} {
			for _, abs := range []int{0, 2} {
				for _, retire := range []bool{false, true} {
					st, l := lr187Fixture(4096, levels, density, abs, 11, 362)
					if retire {
						st.gone = []uint64{(1 << 1) | (1 << 32) | (1 << 63)}
					}
					want := packUsagesForState(st, l)
					for _, arm := range []string{"fused", "sparse"} {
						if got := lr187Usage(st, l, arm); !slices.Equal(want, got) {
							for i, p := range want {
								if p != got[i] {
									t.Fatalf("arm %s levels %d density %d loose %d retired %t %v %v", arm, levels, density, abs, retire, p, got[i])
								}
							}
							t.Fatal("length")
						}
					}
				}
			}
		}
	}
}

var lr187Sink []packUsage

func BenchmarkLR187PackCensus(b *testing.B) {
	for _, n := range []int{4096, 65536, 524288} {
		for _, levels := range []int{1, 4} {
			for _, density := range []int{0, 10, 100, 325, 1000, 2000, 5000, 10000} {
				st, l := lr187Fixture(n, levels, density, 7, 11, 113)
				for _, arm := range []string{"stock", "fused", "sparse"} {
					b.Run(fmt.Sprintf("%d/%d/%d/%s", n, levels, density, arm), func(b *testing.B) {
						b.ReportAllocs()
						for b.Loop() {
							if arm == "stock" {
								lr187Sink = packUsagesForState(st, l)
							} else {
								lr187Sink = lr187Usage(st, l, arm)
							}
						}
					})
				}
			}
		}
	}
}

func TestLR187NativeCensus(t *testing.T) {
	dir := os.Getenv("LR187_STORED_FIXTURE")
	if dir == "" {
		t.Skip("generated fixture not supplied")
	}
	st, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if os.Getenv("LR187_PRUNE") == "1" {
		for i := 256; i < 32768; i++ {
			if err := st.DeleteObject("b", fmt.Sprintf("key-%08d", i)); err != nil {
				t.Fatal(i, err)
			}
		}
		k := 0
		p, err := st.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
		if err != nil || len(p.Versions) != 32768-256 {
			t.Fatal(err, len(p.Versions))
		}
		if err = st.ApplyHistoryPrune(&p); err != nil {
			t.Fatal(err)
		}
		return
	}
	rr, err := st.reachabilityScan(false, nil)
	peak := 32768
	if os.Getenv("LR187_PRUNED") == "1" {
		peak = 256
	}
	if err != nil || !rr.OK() || len(rr.ManifestSHA) != peak || rr.HistoricalRootCount != 0 {
		t.Fatal(err, len(rr.ManifestSHA), rr.HistoricalRootCount)
	}
	state := st.packSnap()
	live := rr.liveSet()
	want := packUsagesForState(state, live)
	for k := range 9 {
		for _, arm := range []string{"stock", "fused", "sparse"} {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			now := time.Now()
			for range 12 {
				if arm == "stock" {
					lr187Sink = packUsagesForState(state, live)
				} else {
					lr187Sink = lr187Usage(state, live, arm)
				}
			}
			wall := time.Since(now).Nanoseconds() / 12
			runtime.ReadMemStats(&b)
			if !slices.Equal(want, lr187Sink) {
				t.Fatal(arm, k, "pack report differs")
			}
			fmt.Printf("LR187 %d %d %d %s %d %d\n", peak, len(state.levels), len(state.packs), arm, wall, (b.TotalAlloc-a.TotalAlloc)/12)
		}
	}
}

func BenchmarkLR187ChunkOnlyCensus(b *testing.B) {
	for _, levels := range []int{1, 4} {
		for _, density := range []int{100, 2000, 10000} {
			st, l := lr187Fixture(65536, levels, density, 7, 11, 77113)
			for _, sum := range l.manifests.keys {
				l.chunks.put(sum, 1)
			}
			l.manifests = newDigestTable(0)
			for _, arm := range []string{"stock", "fused", "sparse"} {
				b.Run(fmt.Sprintf("%d/%d/%s", levels, density, arm), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if arm == "stock" {
							lr187Sink = packUsagesForState(st, l)
						} else {
							lr187Sink = lr187Usage(st, l, arm)
						}
					}
				})
			}
		}
	}
}

func TestLR187NativeCounts(t *testing.T) {
	dir := os.Getenv("LR187_STORED_FIXTURE")
	if dir == "" {
		t.Skip("generated fixture not supplied")
	}
	st, err := openStoreWith(dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rr, err := st.reachabilityScan(false, nil)
	if err != nil || !rr.OK() {
		t.Fatal(err)
	}
	ss := st.packSnap()
	live := rr.liveSet()
	s := summarizePacks(packUsagesForState(ss, live))
	if s.PackedLiveChunkCount <= 0 || s.PackedChunkCount < 32768 || len(ss.levels) != 1 || ss.levels[0].disk != nil || ss.levels[0].run != nil {
		t.Fatalf("must be a resident sealed packed census: %+v", s)
	}
	t.Logf("live chunk %d live manifest %d packed chunk %d reclaimable %d", s.PackedLiveChunkCount, s.PackedLiveManifestRecords, s.PackedChunkCount, s.PackRepackReclaimBytes)
}
