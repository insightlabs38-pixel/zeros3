package main

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"
)

func TestMA4988RemoteCleaningBudgetSplit(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	for _, arm := range []struct {
		name string
		cap  int
	}{{"one-source", 1}, {"roomy", 0}} {
		t.Run(arm.name, func(t *testing.T) {
			prev := b4FixturePackBytes
			b4FixturePackBytes = 56 << 10
			dir, want := func() (string, map[string][]byte) {
				defer func() { b4FixturePackBytes = prev }()
				return b4Fixture(t, 48, 8<<10)
			}()
			_, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			df22Init(t, dir, r, "ma4988/"+arm.name)
			cfg, e := readRemoteConfig(dir)
			mustOK(t, e)
			// Require economic selection independently of tiny-target request pricing.
			cfg.Cleaning = &remoteCleaning{StorageGBMonth: 1}
			mustOK(t, RemoteInit(dir, cfg))
			s, e := OpenStore(dir)
			mustOK(t, e)
			of := DefaultRemoteOffloadOptions()
			of.Apply, of.ignoreCohorts = true, true
			of.BundleBelow, of.BundleTarget = 512<<10, 1<<20
			rep, e := s.remoteOffload(of)
			mustOK(t, e)
			if rep.Objects != 1 || rep.Packs < 4 || rep.ObjectBytes != rep.VerifyBytes {
				t.Fatalf("expected one verified genuine multi-pack object, got %+v", rep)
			}
			before := df38PayloadKeys(t, dir)
			if len(before) != 1 {
				t.Fatalf("namespace contained %d original objects", len(before))
			}
			byPack := map[int32][]string{}
			for _, k := range slices.Sorted(maps.Keys(want)) {
				sums := fb03Chunks(t, s, "b", k)
				if len(sums) != 1 {
					t.Fatalf("expected one content chunk for %s", k)
				}
				sum := sums[0]
				loc, ok := s.packLookup(sum)
				if !ok {
					t.Fatalf("unpacked body %s", k)
				}
				p := s.packSnap().packs[loc.pack]
				body := remoteBodyAt(p.path)
				if body == nil || body.side.Key != before[0] {
					t.Fatalf("body %s not in expected bundle", k)
				}
				byPack[loc.pack] = append(byPack[loc.pack], k)
			}
			if len(byPack) != rep.Packs {
				t.Fatalf("mapped %d vs offloaded %d", len(byPack), rep.Packs)
			}
			for _, i := range slices.Sorted(maps.Keys(byPack)) {
				for _, k := range byPack[i][1:] {
					mustOK(t, s.DeleteObject("b", k))
					delete(want, k)
				}
			}
			b4Prune(t, s)
			mustOK(t, s.Close())
			df118Backdate(t, dir, time.Now().Add(-28*24*time.Hour))
			s = b4OpenMaint(t, dir)
			opt := b4Opts()
			opt.MaxSourcePacks = arm.cap
			opt.Repack, opt.GC, opt.Placement, opt.RecompressRaw = true, true, false, false
			mr, e := s.maintainOnline(context.Background(), opt)
			mustOK(t, e)
			if mr.RemoteCleanObjects != 1 || mr.CandidatePacks != rep.Packs || mr.PacksWritten < 1 {
				t.Fatalf("stock cost selection did not admit the expected members: %+v", mr)
			}
			// Actual collector, not inference from local filenames. Keep old object
			// live if any member stub still names it.
			cr, e := s.remoteCollect(0, true)
			mustOK(t, e)
			after := df38PayloadKeys(t, dir)
			if arm.cap > 0 {
				if mr.PacksRetired != arm.cap || mr.PacksDeferred != rep.Packs-arm.cap || !slices.Equal(after, before) {
					t.Fatalf("missing budget-limited carry without provider release: %+v, collect=%+v, before=%v after=%v", mr, cr, before, after)
				}
			} else if mr.PacksRetired != rep.Packs || slices.Contains(after, before[0]) {
				t.Fatalf("roomy control did not release complete remote bundle: %+v, collect=%+v, before=%v after=%v", mr, cr, before, after)
			}
			mustOK(t, s.Close())
			df38Read(t, dir, want)
			t.Logf("MA4988 arm=%s members=%d retired=%d deferred=%d carry_bytes=%d remote_before=%d old_still_present=%v exact=%d", arm.name, rep.Packs, mr.PacksRetired, mr.PacksDeferred, mr.BytesWritten, rep.ObjectBytes, slices.Contains(after, before[0]), len(want))
		})
	}
}
