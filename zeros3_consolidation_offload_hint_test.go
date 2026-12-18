// Research control: establish real mixed-pack topology before inferring a
// stale advisory scheduling hint. Not a production regression until proven.
package main

import (
	"bytes"
	"fmt"
	os "os"
	"testing"
	"time"
)

func TestConsolidationOffloadHintAfterRootRemoval(t *testing.T) {
	for _, pin := range []bool{true, false} {
		t.Run(fmt.Sprintf("snapshot=%t", pin), func(t *testing.T) { auditOffloadHold(t, pin) })
	}
}
func auditOffloadHold(t *testing.T, pin bool) {
	g1CDCSpecific(t, "layout")
	if remoteBundleHold != 24*time.Hour {
		t.Fatal("expected real production hold")
	}
	wantDue := true
	r := newDF22Remote(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	body := b4Body(4312, 12<<10)
	old, err := s.PutObject("b", "old", body, "application/octet-stream", nil)
	mustOK(t, err)
	s.sealSegments()
	st := s.packSnap()
	loc, ok := st.lookup(old.manifestSHA256)
	if !ok || st.packs[loc.pack].open {
		s.Close()
		t.Fatal("fixture needs a sealed pack carrying the original manifest")
	}
	id, tier := st.packs[loc.pack].id, st.packs[loc.pack].tier
	snapID := ""
	if pin {
		snapID = newUUIDv7()
		entries, err := s.captureSnapshotEntries("b", "")
		mustOK(t, err)
		mustOK(t, s.publishSnapshot(snapshotDescriptorV1{
			SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapID,
			CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries,
		}))
	}
	_, err = s.PutObject("b", "kept", body, "application/octet-stream", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	_, err = tierMove(dir, tierMoveOptions{From: tier, To: tierCold, IDs: []string{id}, Apply: true})
	mustOK(t, err)
	df22Init(t, dir, r, "audit/kept-scheduler")
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	counts := func() (live, manifests int) {
		t.Helper()
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		if !rr.OK() {
			t.Fatalf("audit fixture reachability: %+v", rr.Issues)
		}
		for _, u := range s.packUsagesLive(rr.liveSet()) {
			if u.ID == id {
				return u.LiveRecords, u.LiveManifestRecords
			}
		}
		t.Fatal("unchanged pack disappeared")
		return 0, 0
	}
	initial, meta := counts()
	if meta == 0 || initial <= meta {
		t.Fatalf("not a mixed pack: %d/%d", initial, meta)
	}
	opts := DefaultRemoteOffloadOptions()
	opts.Apply, opts.online, opts.IDs = true, true, []string{id}
	rep, err := s.remoteOffload(opts)
	mustOK(t, err)
	if rep.Packs != 0 || rep.KeptMetadata != 1 || !s.offloadKept[id] {
		t.Fatalf("not retained by initial verified offload: %+v", rep)
	}
	// Hot history removal does not expire the hint for this cold pack.
	df118Age(t, dir, remoteBundleHold+time.Hour)
	_, err = s.PutObject("b", "unrelated", body, "application/octet-stream", nil)
	mustOK(t, err)
	_, err = s.PutObject("b", "unrelated", body, "application/octet-stream", map[string]string{"ver": "new"})
	mustOK(t, err)
	keepNone := 0
	hot := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", Key: "unrelated", KeepLast: &keepNone})
	if len(hot.Versions) != 1 {
		t.Fatal("need one actual hot root to prune")
	}
	mustOK(t, s.ApplyHistoryPrune(&hot))
	if due, wake := s.offloadCandidates(); due || !wake.IsZero() {
		t.Fatal("hot history expired the cold metadata hint")
	}
	mustOK(t, s.DeleteObject("b", "old"))
	zero := 0
	prune := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, s.ApplyHistoryPrune(&prune))
	if pin {
		snap, err := s.readSnapshot(snapID)
		mustOK(t, err)
		if len(snap.Entries) != 1 {
			t.Fatal("positive snapshot control is empty")
		}
		if l, m := counts(); l < 2 || m != 1 {
			t.Fatalf("protected snapshot: live=%d metadata=%d", l, m)
		}
		man, err := s.readVerifiedManifest(snap.Entries[0].ManifestUUID, old.manifestSHA256)
		mustOK(t, err)
		got, err := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
		mustOK(t, err)
		if !bytes.Equal(got, body) {
			t.Fatal("protected snapshot bytes changed")
		}
		protected, err := s.remoteOffload(opts)
		mustOK(t, err)
		if protected.Packs != 0 || protected.KeptMetadata != 1 {
			t.Fatalf("full verified path did not protect the snapshot: %+v", protected)
		}
		mustOK(t, s.deleteSnapshot(snapID))
	}
	if l, m := counts(); l == 0 || m != 0 {
		t.Fatalf("target needs live data but no live manifests: %d/%d", l, m)
	}
	targetNow := time.Now().Add(-time.Hour)
	for _, pack := range s.packSnap().packs {
		if pack.id == id && pack.tier == tierCold {
			mustOK(t, os.Chtimes(pack.path, targetNow, targetNow))
		}
	}
	early, wake := s.offloadCandidates()
	if early || (!wake.IsZero()) != wantDue {
		t.Fatalf("early due=%t wake=%v", early, wake)
	}
	df118Age(t, dir, remoteBundleHold+time.Hour)
	due, _ := s.offloadCandidates()
	if due != wantDue {
		t.Fatalf("aged due=%t want=%t", due, wantDue)
	}
	rep, err = s.remoteOffload(opts)
	mustOK(t, err)
	if rep.Packs != 1 || rep.VerifyBytes == 0 {
		t.Fatalf("fresh verified control didn't offload: %+v", rep)
	}
	_, got, err := s.GetObject("b", "kept")
	mustOK(t, err)
	if !bytes.Equal(got, body) {
		t.Fatal("retained object bytes changed")
	}
	df22ReadAll(t, s, map[string][]byte{"kept": body, "unrelated": body})
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("deep proof: %+v", v.Issues)
	}
	t.Logf("after final snapshot removal: scheduler due=%t forced verified offload=%d bytes=%d", due, rep.Packs, rep.VerifyBytes)
}
