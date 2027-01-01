package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
	"time"
)

func usageLiveFirst5340(st *packState, l *liveSet, batch bool) []usageCount {
	counts := make([]usageCount, len(st.packs))
	var keys [128][32]byte
	var refs [128]*locRec
	var man [128]bool
	n := 0
	add := func(r *locRec, isMan bool) {
		if r == nil {
			return
		}
		p := r.loc()
		if isPackDict(p.codec) {
			return
		}
		c := &counts[p.pack]
		c.rec++
		c.stored += int64(p.stored)
		c.logical += int64(p.logical)
		if isMan {
			c.manRec++
			c.manLogical += int64(p.logical)
		}
	}
	flush := func() {
		if n == 0 {
			return
		}
		if batch {
			st.bestMany(keys[:n], refs[:n])
			for i := 0; i < n; i++ {
				add(refs[i], man[i])
			}
		} else {
			for i := 0; i < n; i++ {
				add(st.best(&keys[i]), man[i])
			}
		}
		n = 0
	}
	emit := func(k [32]byte, m bool) {
		keys[n] = k
		man[n] = m
		n++
		if n == len(keys) {
			flush()
		}
	}
	if l.g != nil && l.shared {
		l.g.mu.RLock()
		defer l.g.mu.RUnlock()
	}
	manifest := func(k [32]byte) bool { return l.manifests.has(k) || l.g != nil && l.g.mans.has(k) }
	for _, k := range l.manifests.keys {
		emit(k, true)
	}
	if l.g != nil {
		for i, k := range l.g.mans.keys {
			if i < len(l.g.mans.cnt) && l.g.mans.cnt[i] > 0 && !l.manifests.has(k) {
				emit(k, true)
			}
		}
	}
	for _, k := range l.chunks.keys {
		if !manifest(k) {
			emit(k, false)
		}
	}
	if l.g != nil {
		for i, k := range l.g.chunks.keys {
			if i < len(l.g.chunks.cnt) && l.g.chunks.cnt[i] > 0 && !l.chunks.has(k) && !manifest(k) {
				emit(k, false)
			}
		}
	}
	flush()
	return counts
}
func must5340(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestLiveFirstPackUsage5340(t *testing.T) {
	r := os.Getenv("ZS_ROOT5157")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(r, "studies/5328/out/source.json"))
	must5340(t, e)
	must5340(t, json.Unmarshal(b, &inv))
	var bodies [][]byte
	for _, v := range inv {
		p, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", v.Name))
		must5340(t, e)
		h := sha256.Sum256(p)
		if len(p) != v.Bytes || hex.EncodeToString(h[:]) != v.SHA256 {
			t.Fatal("source", v.Name)
		}
		bodies = append(bodies, p)
	}
	s, e := openStoreWith(t.TempDir(), true, nsCheckpointDefault(), true)
	must5340(t, e)
	defer s.Close()
	root, e := s.RecordsCreate("actual live-first usage cohort")
	must5340(t, e)
	ops := make([]RecordOp, 0, len(bodies))
	for i, p := range bodies {
		ops = append(ops, RecordOp{Op: "put", Key: fmt.Sprintf("row/%04d", i), Value: p})
	}
	res, e := s.RecordsCommit(root.ID, &RecordBatch{Expect: root.Gen, Ops: ops})
	must5340(t, e)
	root = res.Root
	must5340(t, s.CreateBucket("live-first-overlap"))
	for i := 0; i < 4; i++ {
		_, e = s.PutObject("live-first-overlap", fmt.Sprintf("obj-%d", i), bodies[i], "application/octet-stream", nil)
		must5340(t, e)
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must5340(t, e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	opt := defaultCompactOptions()
	opt.TargetBytes = 1 << 20
	opt.MinBytes = 0
	opt.Compress = false
	opt.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), opt)
	must5340(t, e)
	s.sealSegments()
	initial := s.packSnap()
	remaining := len(bodies)
	for _, keep := range []int{len(bodies), len(bodies) / 2, len(bodies) / 10, len(bodies) / 100, 4} {
		if keep < remaining {
			var ops []RecordOp
			for i := keep; i < remaining; i++ {
				ops = append(ops, RecordOp{Op: "delete", Key: fmt.Sprintf("row/%04d", i)})
			}
			res, e = s.RecordsCommit(root.ID, &RecordBatch{Expect: root.Gen, Ops: ops})
			must5340(t, e)
			root = res.Root
			_, e = s.RecordsRetain(root.ID, 1)
			must5340(t, e)
			remaining = keep
		}
		// Current full reachability and graph-reuse mark are independent controls.
		rr, e := s.reachabilityScan(false, nil)
		must5340(t, e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		current := s.packSnap()
		if len(current.packs) < len(initial.packs) {
			t.Fatal("physical pack removal")
		}
		rep, e := s.maintainOnline(context.Background(), MaintOptions{TargetBytes: 1 << 20, Wait: time.Second, reuse: true})
		must5340(t, e)
		if !rep.LiveSetOK || rep.PacksWritten != 0 || rep.BytesReclaimed != 0 {
			t.Fatal("mark-only")
		}
		current = s.packSnap()
		if s.usage == nil || s.usage.tr == nil {
			t.Fatal("graph count cache absent")
		}
		for _, arm := range []struct {
			label string
			live  *liveSet
		}{{"full", rr.liveSet()}, {"graph", s.usage.tr}} {
			if arm.live == nil {
				t.Fatal("live set unavailable")
			}
			want := usageCountsFull(current, arm.live)
			scalar := usageLiveFirst5340(current, arm.live, false)
			batch := usageLiveFirst5340(current, arm.live, true)
			if !slices.Equal(want, scalar) || !slices.Equal(want, batch) || !slices.Equal(usagesFromCounts(current, want), packUsagesForState(current, arm.live)) {
				t.Fatal("usage identity", keep, arm.label)
			}
			var physical, live int64
			for _, u := range usagesFromCounts(current, want) {
				physical += int64(u.Records)
				live += int64(u.LiveRecords)
			}
			funcs := []func() []usageCount{func() []usageCount { return usageCountsFull(current, arm.live) }, func() []usageCount { return usageLiveFirst5340(current, arm.live, false) }, func() []usageCount { return usageLiveFirst5340(current, arm.live, true) }}
			timings := make([][]float64, 3)
			for rep := 0; rep < 8; rep++ {
				for j := 0; j < 3; j++ {
					k := (rep + j) % 3
					start := time.Now()
					for n := 0; n < 16; n++ {
						_ = funcs[k]()
					}
					timings[k] = append(timings[k], float64(time.Since(start).Nanoseconds())/16)
				}
			}
			for _, v := range timings {
				sort.Float64s(v)
			}
			slots, fixed := 0, false
			for _, ix := range current.levels {
				slots += ix.primaryCount()
				fixed = fixed || ix.fixed()
			}
			visited := arm.live.chunks.len() + arm.live.manifests.len()
			estimate := visited
			if g := arm.live.g; g != nil {
				visited += len(g.chunks.keys) + len(g.mans.keys)
				estimate += g.chunks.live + g.mans.live
			}
			selected := !fixed && slots > 0 && estimate <= slots/8 && visited <= 2*slots
			got := want
			if selected {
				got = usageLiveFirst5340(current, arm.live, false)
			}
			if !slices.Equal(got, want) {
				t.Fatal("selector identity")
			}
			native, allowed := usageCountsSparse(current, arm.live)
			if allowed != selected || allowed && !slices.Equal(native, want) {
				t.Fatal("native sparse choice/count", keep, arm.label, allowed, selected)
			}
			// Force cold maintenance count fallback on the real native mark, after independent full/graph comparisons.
			// This only invalidates the test's derived usage cache; no liveness authority or pack data is modified.
			if arm.label == "graph" {
				s.usage = nil
				actual := s.maintPackUsages(current, arm.live)
				if !slices.Equal(actual, packUsagesForState(current, arm.live)) {
					t.Fatal("native maintenance graph count", keep)
				}
			} else {
				actual := s.maintPackUsages(current, arm.live)
				if !slices.Equal(actual, packUsagesForState(current, arm.live)) {
					t.Fatal("native maintenance full count", keep)
				}
			}

			t.Logf("remaining=%d %s packs=%d primary_records=%d live=%d slots=%d visited=%d live_estimate=%d fixed=%t selected=%t full_ns=%.1f scalar_ns=%.1f batch_ns=%.1f exact=true", keep, arm.label, len(current.packs), physical, live, slots, visited, estimate, fixed, selected, timings[0][4], timings[1][4], timings[2][4])
		}
	}
}

func TestSparseUsageControls5340(t *testing.T) {
	// Independent locator fixture with deterministic actual digest values:
	// overlap across tiers, retired primary, dictionary, open pack, missing live key,
	// and count-zero retained entries. No physical pack or data is changed.
	keys := make([][32]byte, 2048)
	entries := make([]packEntry, len(keys))
	for i := range keys {
		keys[i] = sha256.Sum256([]byte(fmt.Sprintf("sparse-usage-control/%d", i)))
		entries[i] = packEntry{sha: keys[i], off: uint64(i*128 + 128), stored: 32, logical: 32, codec: packCodecRaw}
	}
	st := &packState{}
	var e error
	p := newPackInfo("control-cold", "", 1<<20, entries)
	p.tier = tierCold
	st, e = st.withPack(p, entries)
	must5340(t, e)
	copies := append([]packEntry(nil), entries[:32]...)
	p = newPackInfo("control-hot", "", 1<<16, copies)
	p.tier = tierHot
	st, e = st.withPack(p, copies)
	must5340(t, e)
	dk := sha256.Sum256([]byte("dict-only"))
	dict := packEntry{sha: dk, off: 128, stored: 32, logical: 32, codec: packCodecDict}
	openEntries := append([]packEntry{dict}, entries[32:64]...)
	p = newPackInfo("control-open", "", 1<<16, openEntries)
	p.open = true
	st, e = st.withPack(p, openEntries)
	must5340(t, e)
	gone := &packState{packs: st.packs, levels: st.levels, gone: []uint64{2}}
	l := &liveSet{chunks: newDigestTable(8), manifests: newDigestTable(8)}
	l.chunks.put(keys[1], 32)
	l.chunks.put(keys[32], 32)
	l.chunks.put(keys[900], 32)
	l.chunks.put(dk, 32)
	missing := sha256.Sum256([]byte("not indexed"))
	l.chunks.put(missing, 12)
	l.manifests.put(keys[1], 32)
	l.manifests.put(keys[100], 32)
	g := &liveGraph{chunks: newRCTable(16, false), mans: newRCTable(16, true)}
	for _, k := range [][32]byte{keys[1], keys[2], keys[32], keys[900], keys[901], missing} {
		if !g.chunks.add(g.chunks.slot(k), 1) {
			t.Fatal("graph add")
		}
	}
	for _, k := range [][32]byte{keys[1], keys[2], keys[100], keys[101], dk} {
		if !g.mans.add(g.mans.slot(k), 1) {
			t.Fatal("manifest add")
		}
	}
	for _, k := range keys[1000:1300] {
		g.chunks.slot(k)
	} // occupied zero-count graph slots
	for _, state := range []*packState{st, gone} {
		for _, arm := range []*liveSet{l, {chunks: l.chunks, manifests: l.manifests, g: g}, {chunks: l.chunks, manifests: l.manifests, g: g, shared: true}} {
			want := usageCountsFull(state, arm)
			got, ok := usageCountsSparse(state, arm)
			if !ok || !slices.Equal(got, want) || !slices.Equal(usagesFromCounts(state, got), packUsagesForState(state, arm)) {
				t.Fatal("controlled sparse equivalence", ok)
			}
		}
	}
	// Dense, excessive graph slots, and fixed locator arm must retain full path.
	dense := &liveSet{chunks: newDigestTable(len(keys)), manifests: newDigestTable(0)}
	for _, k := range keys {
		dense.chunks.put(k, 32)
	}
	if _, ok := usageCountsSparse(st, dense); ok {
		t.Fatal("dense admitted")
	}
	fixed := &packState{levels: []*locIndex{{disk: &locatorTagLevel{}}}}
	if _, ok := usageCountsSparse(fixed, l); ok {
		t.Fatal("fixed admitted")
	}
	for i := 0; i < 6000; i++ {
		g.chunks.slot(sha256.Sum256([]byte(fmt.Sprintf("dead-%d", i))))
	}
	if _, ok := usageCountsSparse(st, &liveSet{chunks: l.chunks, manifests: l.manifests, g: g, shared: true}); ok {
		t.Fatal("dead-slot oversized graph admitted")
	}
}
