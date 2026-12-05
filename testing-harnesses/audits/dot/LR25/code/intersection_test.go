//go:build linux

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"iter"
	"slices"
	"testing"
)

type lr25Receipt struct{ primary, probes, rejected int64 }

// Neither filter nor sorted matcher controls iteration: every physical row
// still takes the engine's checked iterator. The four variants differ only
// in how they query the already-built authoritative liveness set.
func lr25Usage(st *packState, live *liveSet, mode string, count *lr25Receipt) []packUsage {
	us := make([]packUsage, len(st.packs))
	for i, p := range st.packs {
		us[i] = packUsage{idx: int32(i), tier: p.tier, Tier: p.tier.String(), ID: p.id, Size: p.size, Records: p.records - p.dicts, CompressedRecs: p.deflated, LogicalBytes: p.logical - p.dictBytes, overhead: p.dictBytes + int64(p.dicts)*packRecordBytes}
	}
	hasManifests := live.anyManifests()
	var prefix [1024]uint64
	var shift uint
	switch mode {
	case "prefix8":
		shift = 8
	case "prefix12":
		shift = 4
	case "prefix16":
		shift = 0
	}
	masked := mode == "prefix8" || mode == "prefix12" || mode == "prefix16"
	if masked {
		for _, keys := range [][][32]byte{live.chunks.keys, live.manifests.keys} {
			for i := range keys {
				v := binary.BigEndian.Uint16(keys[i][:2]) >> shift
				prefix[v>>6] |= uint64(1) << (v & 63)
			}
		}
	}
	var chunks, manifests [][32]byte
	if mode == "merge" {
		chunks = slices.Clone(live.chunks.keys)
		manifests = slices.Clone(live.manifests.keys)
		cmp := func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }
		slices.SortFunc(chunks, cmp)
		slices.SortFunc(manifests, cmp)
	}
	seq := st.primaries()
	if mode == "point" || mode == "sorted-point" {
		seq = lr25Points(st, live, mode == "sorted-point")
	}
	for sum, loc := range seq {
		if count != nil {
			count.primary++
		}
		if st.packs[loc.pack].open || loc.codec == packCodecDict || loc.codec == packCodecNativeDict {
			continue
		}
		if masked {
			v := binary.BigEndian.Uint16(sum[:2]) >> shift
			if prefix[v>>6]&(uint64(1)<<(v&63)) == 0 {
				if count != nil {
					count.rejected++
				}
				continue
			}
		}
		var kept, isManifest bool
		if mode == "merge" {
			for len(chunks) > 0 && bytes.Compare(chunks[0][:], sum[:]) < 0 {
				chunks = chunks[1:]
			}
			for len(manifests) > 0 && bytes.Compare(manifests[0][:], sum[:]) < 0 {
				manifests = manifests[1:]
			}
			isManifest = len(manifests) > 0 && manifests[0] == *sum
			kept = isManifest || len(chunks) > 0 && chunks[0] == *sum
		} else {
			if count != nil {
				count.probes++
			}
			kept = live.has(*sum)
			isManifest = kept && hasManifests && live.hasManifest(*sum)
		}
		if kept {
			u := &us[loc.pack]
			u.LiveRecords++
			u.LiveBytes += int64(loc.stored)
			u.LiveLogicalBytes += int64(loc.logical)
			if isManifest {
				u.LiveManifestRecords++
				u.LiveManifestLogicalBytes += int64(loc.logical)
			}
		}
	}
	for i := range us {
		u := &us[i]
		if st.packs[i].open {
			continue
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

var lr25Sink []packUsage
var lr25Modes = []string{"stock", "copied", "prefix8", "prefix12", "prefix16", "merge"}

func lr25Obtain(t *testing.T, n int) (*Store, *packState) {
	t.Helper()
	dir := t.TempDir()
	df18Fixture(t, dir, df18Spec{Records: n, PackRecords: 1024, DupPermille: 70, Seed: 2511})
	df21Resident(t, 2000)
	s := df21Open(t, dir)
	t.Cleanup(func() { s.Close() })
	st := s.packSnap()
	if s.LocatorStats().Runs == 0 {
		t.Fatal("no native runs")
	}
	found := false
	for _, ix := range st.levels {
		found = found || ix.run != nil
	}
	if !found {
		t.Fatal("valid streaming path not installed")
	}
	return s, st
}

func lr25Live(n, stride, man int) *liveSet {
	size := n / max(1, stride)
	l := &liveSet{newDigestTable(size), newDigestTable(size / max(1, man))}
	if stride == 0 {
		return l
	}
	for i := 0; i < n; i += stride {
		sum := df18Digest(i)
		if man > 0 && (i/stride)%man == 0 {
			l.manifests.put(sum, 0)
			if (i/stride)%2 == 1 {
				continue
			}
		}
		l.chunks.put(sum, 8)
	}
	for i := 0; i < size/17; i++ {
		l.chunks.put(df18Digest(n+i), 8)
	}
	return l
}

func lr25Equiv(t testing.TB, st *packState, l *liveSet, label string) {
	t.Helper()
	want := packUsagesForState(st, l)
	a := lr25Receipt{}
	lr25Usage(st, l, "copied", &a)
	for _, mode := range lr25Modes[1:] {
		b := lr25Receipt{}
		got := lr25Usage(st, l, mode, &b)
		if b.primary != a.primary || !slices.Equal(got, want) {
			t.Fatalf("%s %s changed verified iterator coverage or output %d != %d", label, mode, b.primary, a.primary)
		}
		t.Logf("LR25WORK %s mode=%s primaries=%d exactProbes=%d prefixRejects=%d", label, mode, b.primary, b.probes, b.rejected)
	}
}

func TestLR25NativeRunIntersection(t *testing.T) {
	n := df18Env("LR25_N", 131072)
	s, st := lr25Obtain(t, n)
	ls := s.LocatorStats()
	t.Logf("LR25RUNS unique=%d runs=%d levels=%d resident=%d", n, ls.Runs, len(st.levels), ls.ResidentRecords)
	for _, stride := range []int{0, 1, 8, 32, 128, 1024} {
		for _, man := range []int{0, 7} {
			live := lr25Live(n, stride, man)
			lr25Equiv(t, st, live, fmt.Sprintf("stride=%d man=%d chunks=%d manifests=%d", stride, man, live.chunks.len(), live.manifests.len()))
		}
	}
}

// For timing only. It is not equivalent to a full stream's verification:
// it cannot observe unrelated rows. Never install it on maintenance.
func lr25Points(st *packState, l *liveSet, order bool) iter.Seq2[*[32]byte, packLoc] {
	return func(yield func(*[32]byte, packLoc) bool) {
		point := func(k *[32]byte) bool {
			r := st.best(k)
			return r == nil || yield(k, r.loc())
		}
		if order {
			keys := append(slices.Clone(l.chunks.keys), l.manifests.keys...)
			slices.SortFunc(keys, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			for i := range slices.Compact(keys) {
				if !point(&keys[i]) {
					return
				}
			}
			return
		}
		for i := range l.chunks.keys {
			if !point(&l.chunks.keys[i]) {
				return
			}
		}
		for i := range l.manifests.keys {
			k := &l.manifests.keys[i]
			if !l.chunks.has(*k) && !point(k) {
				return
			}
		}
	}
}
