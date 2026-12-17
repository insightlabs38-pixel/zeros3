package main

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA5002CoalesceIdenticalSignedRoots(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	old := b4FixturePackBytes
	b4FixturePackBytes = 48 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = old }()
		return b4Fixture(t, 72, 8<<10)
	}()
	acked := maps.Clone(want)
	_, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df22Init(t, dir, r, "ma5002/roots")
	s, err := OpenStore(dir)
	mustOK(t, err)
	of := DefaultRemoteOffloadOptions()
	of.Apply, of.BundleBelow = true, 0
	off, err := s.remoteOffload(of)
	mustOK(t, err)
	if off.Packs < 8 || off.Objects != off.Packs || off.VerifyBytes != off.ObjectBytes {
		t.Fatalf("offload geometry: %+v", off)
	}
	pre := df38PayloadKeys(t, dir)
	byPack := map[int32][]string{}
	for _, k := range slices.Sorted(maps.Keys(want)) {
		sum := fb03Chunks(t, s, "b", k)
		if len(sum) != 1 {
			t.Fatalf("want one packed chunk for %s", k)
		}
		loc, ok := s.packLookup(sum[0])
		if !ok {
			t.Fatalf("unpacked %s", k)
		}
		byPack[loc.pack] = append(byPack[loc.pack], k)
	}
	if len(byPack) != off.Packs {
		t.Fatalf("mapped %d vs offload %d", len(byPack), off.Packs)
	}
	mustOK(t, s.Close())
	root := t.TempDir()
	for i := range 5 {
		report := df38Backup(t, dir, filepath.Join(root, fmt.Sprintf("quiet-%d", i)))
		if report.Objects != int64(off.Objects) || report.VerifiedBytes != off.ObjectBytes {
			t.Fatalf("quiet root changed: %+v", report)
		}
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	// Drop exactly one source's object bodies before the changed root.
	picked := slices.Min(slices.Collect(maps.Keys(byPack)))
	for _, key := range byPack[picked] {
		mustOK(t, s.DeleteObject("b", key))
		delete(want, key)
	}
	mustOK(t, s.Close())
	zero := 0
	_, err = pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
	mustOK(t, err)
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	report := df38Backup(t, dir, filepath.Join(root, "changed"))
	if report.Objects != int64(off.Objects)-1 {
		t.Fatalf("changed root has unexpected roster: %+v", report)
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	protected, g, err := s.remoteCollectAuthority(context.Background(), rs)
	mustOK(t, err)
	var pb remoteProtectedBuilder
	for _, ref := range g.Roots {
		_, err := loadRootWith(context.Background(), rs, g, ref, pb.decode)
		mustOK(t, err)
	}
	retained := coalesceProtectedRuns(pb.runs[1])
	if len(pb.runs[1]) != 6 || len(retained) != 2 || protected.roots != 6 || !slices.Equal(protected.ids[1], mergeSortedIDs(pb.runs[1])) {
		t.Fatalf("genuine runs or first-root union differ: runs=%d kept=%d roots=%d", len(pb.runs[1]), len(retained), protected.roots)
	}
	cr, err := s.remoteCollect(0, true)
	mustOK(t, err)
	if cr.KeptProtected != 1 || len(cr.Deleted) != 0 || cr.ProtectedRoots != 6 {
		t.Fatalf("protected collect: %+v", cr)
	}
	if after := df38PayloadKeys(t, dir); !slices.Equal(pre, after) {
		t.Fatal("owner collection lost a registered backup's remote payload")
	}
	mustOK(t, s.Close())
	restore := filepath.Join(root, "reader")
	df38Restore(t, filepath.Join(root, "quiet-0"), restore, remoteRoleReader)
	df38Read(t, restore, acked)
	df38Read(t, dir, want)
	t.Logf("MA5002 roots=6 runs=%d distinct=%d protected_packs=%d owner_bodies=%d restored_bodies=%d", len(pb.runs[1]), len(retained), protected.objects(), len(want), len(acked))
}
