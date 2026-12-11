package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA1434DuplicateMemberInvalidation(t *testing.T) {
	g1CDCSpecific(t, "layout")
	df49Verify(t)
	oldLayout := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = oldLayout; ma1425On.Store(false) })
	ma1425On.Store(true)
	ma1425DeltaPass.Store(0)
	ma1425Invalidated.Store(0)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	type object struct {
		name string
		data []byte
		sha  [32]byte
	}
	var src [3][]object
	for group, n := range []int{96, 128, 96} {
		for i := range n {
			name := fmt.Sprintf("%d/%04d", group, i)
			seed := 17000 + group*2000 + i
			dat := b4Body(seed, 1024)
			if i%3 == 0 {
				dat = df72Text(seed, 1024)
			}
			_, e := s.PutObject("b", name, dat, "text/plain", nil)
			mustOK(t, e)
			src[group] = append(src[group], object{name, dat, sha256.Sum256(dat)})
		}
	}
	var packs [3]string
	for group := range src {
		dat := src[group]
		if group == 1 {
			dat = append(append([]object(nil), dat...), src[0][:24]...)
		}
		b, e := s.newPackBuilder(tierHot, nil, len(dat))
		mustOK(t, e)
		for _, r := range dat {
			b.Add(r.sha, r.data)
		}
		p, items, e := b.Finish()
		mustOK(t, e)
		info, e := s.publishPack(tierHot, p, items)
		mustOK(t, e)
		packs[group] = info.id
	}
	st := s.packSnap()
	var victim string
	remove := map[string]bool{}
	for _, r := range src[0][:24] {
		options := st.appendLocs(nil, r.sha)
		if len(options) != 2 {
			t.Fatal("need both valid physical locations", len(options))
		}
		best := st.best(&r.sha)
		if best == nil {
			t.Fatal("no primary")
		}
		for _, l := range options {
			if l.pack == best.loc().pack {
				continue
			}
			id := st.packs[l.pack].id
			if victim == "" {
				victim = id
			}
			if id == victim && len(remove) < 12 {
				remove[r.name] = true
			}
		}
	}
	if victim == "" || victim == packs[2] || len(remove) < 8 {
		t.Fatal("no common duplicate-only victim")
	}
	snapshot, e := s.captureSnapshotEntries("b", "0")
	mustOK(t, e)
	snapshot = slices.DeleteFunc(snapshot, func(e snapshotEntryV1) bool { return !remove[e.Key] })
	if len(snapshot) != len(remove) {
		t.Fatal("snapshot missing a duplicate reference")
	}
	snapID := "0190a000-0000-7000-8000-000000000012"
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", SourcePrefix: "0", Entries: snapshot}))
	for name := range remove {
		mustOK(t, s.DeleteObject("b", name))
	}
	zero := 0
	prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, e)
	mustOK(t, s.ApplyHistoryPrune(&prune))
	if prune.VersionsPruned != len(remove) {
		t.Fatal("snapshot should be the lone root of the removed history")
	}
	_, bootstrap := df49Mark(t, s, true)
	if !strings.HasPrefix(bootstrap.GraphMark, "rebuild:") {
		t.Fatalf("unexpected bootstrap: %s", bootstrap.GraphMark)
	}
	before, m0 := df49Mark(t, s, true)
	if m0.GraphMark != "delta" || s.usage == nil {
		t.Fatalf("the second mark failed to prime incremental usage: %s", m0.GraphMark)
	}
	if !before.OK() || m0.GraphMark == "" {
		t.Fatal("initial graph mark")
	}
	byID := func(rr reachabilityResult) map[string]packUsage {
		result := map[string]packUsage{}
		for _, p := range s.packUsagesLive(rr.liveSet()) {
			result[p.ID] = p
		}
		return result
	}
	key := func(u packUsage) [2]string { return [2]string{u.Tier, u.ID} }
	loads := byID(before)
	use := []packUsage{loads[packs[0]], loads[packs[1]], loads[packs[2]]}
	var first MaintReport
	_ = s.maintScreenRaw(s.packSnap(), before.liveSet(), use, 0, &first)
	if _, ok := s.maintRawSaving[key(loads[victim])]; !ok || first.RawProbeBytes == 0 {
		t.Fatal("no initial memo")
	}
	mustOK(t, s.deleteSnapshot(snapID))
	after, m1 := df49Mark(t, s, true)
	if !after.OK() || m1.GraphMark != "delta" || ma1425DeltaPass.Load() == 0 {
		t.Fatal("no incremental mark", m1.GraphMark)
	}
	heaps := byID(after)
	a, z := loads[victim], heaps[victim]
	if a.LiveRecords != z.LiveRecords || a.LiveBytes != z.LiveBytes || a.LiveLogicalBytes != z.LiveLogicalBytes {
		t.Fatal("the non-primary pack geometry was not held constant")
	}
	if _, ok := s.maintRawSaving[key(z)]; ok {
		t.Fatal("non-primary memo was not invalidated")
	}
	if _, ok := s.maintRawSaving[key(heaps[packs[2]])]; !ok {
		t.Fatal("unrelated pack was invalidated")
	}
	var honest MaintReport
	_ = s.maintScreenRaw(s.packSnap(), after.liveSet(), []packUsage{heaps[packs[2]], z}, 0, &honest)
	cached := s.maintRawSaving[key(z)].saving
	r := newRawSampler(s.packSnap(), after.liveSet(), 0)
	defer r.close()
	fresh, e := r.saving(z, rawPassSampleBytes)
	mustOK(t, e)
	if honest.RawProbeBytes == 0 || math.Float32bits(cached) != math.Float32bits(float32(fresh)) {
		t.Fatal("fresh reference mismatch")
	}
	for _, group := range src {
		for _, o := range group {
			_, data, e := s.GetObject("b", o.name)
			if remove[o.name] {
				if e == nil {
					t.Fatal("deleted object served", o.name)
				}
				continue
			}
			mustOK(t, e)
			if !bytes.Equal(data, o.data) {
				t.Fatal("retained object changed", o.name)
			}
		}
	}
	vr, e := s.Verify(true)
	mustOK(t, e)
	if !vr.OK() {
		t.Fatal("deep proof failed")
	}
	t.Logf("MA1434 shared_released=%d unchanged_primary_rows=%d invalidated=%d fresh_samples=%d", len(remove), z.LiveRecords, ma1425Invalidated.Load(), honest.RawProbeBytes)
}
