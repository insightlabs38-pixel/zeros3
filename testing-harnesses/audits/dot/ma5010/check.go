package main

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type geometryMA5010 struct {
	dir                   string
	keep, ack             map[string][]byte
	old, backup, artifact string
	members               int
	bytes                 int64
}

func fixtureMA5010(t *testing.T, r *df22Remote, name string, protected bool) geometryMA5010 {
	t.Helper()
	previous := b4FixturePackBytes
	b4FixturePackBytes = 56 << 10
	dir, want := func() (string, map[string][]byte) {
		defer func() { b4FixturePackBytes = previous }()
		return b4Fixture(t, 48, 8<<10)
	}()
	_, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, e)
	df22Init(t, dir, r, "ma5010/"+name)
	cfg, e := readRemoteConfig(dir)
	mustOK(t, e)
	cfg.Cleaning = &remoteCleaning{StorageGBMonth: 1}
	mustOK(t, RemoteInit(dir, cfg))
	s, e := OpenStore(dir)
	mustOK(t, e)
	opts := DefaultRemoteOffloadOptions()
	opts.Apply, opts.ignoreCohorts = true, true
	opts.BundleBelow, opts.BundleTarget = 512<<10, 1<<20
	off, e := s.remoteOffload(opts)
	mustOK(t, e)
	if off.Objects != 1 || off.Packs < 4 || off.VerifyBytes != off.ObjectBytes {
		t.Fatalf("not a genuine verified multi-member object: %+v", off)
	}
	before := df38PayloadKeys(t, dir)
	if len(before) != 1 {
		t.Fatal("wrong initial provider roster")
	}
	members := map[int32][]string{}
	for _, k := range slices.Sorted(maps.Keys(want)) {
		sums := fb03Chunks(t, s, "b", k)
		if len(sums) != 1 {
			t.Fatalf("body %s spans the holdout's single-piece condition", k)
		}
		loc, ok := s.packLookup(sums[0])
		if !ok {
			t.Fatalf("unpacked body %s", k)
		}
		members[loc.pack] = append(members[loc.pack], k)
	}
	if len(members) != off.Packs {
		t.Fatalf("member map %d vs offload %d", len(members), off.Packs)
	}
	g := geometryMA5010{dir: dir, keep: want, ack: maps.Clone(want), old: before[0], members: off.Packs, bytes: off.ObjectBytes}
	if protected {
		mustOK(t, s.Close())
		g.artifact = filepath.Join(t.TempDir(), "artifact")
		b := df38Backup(t, dir, g.artifact)
		if b.Objects != 1 || b.VerifiedBytes != off.ObjectBytes {
			t.Fatalf("invalid protection witness: %+v", b)
		}
		g.backup = b.Backup
		s, e = OpenStore(dir)
		mustOK(t, e)
	}
	for _, i := range slices.Sorted(maps.Keys(members)) {
		for _, k := range members[i][1:] {
			mustOK(t, s.DeleteObject("b", k))
			delete(want, k)
		}
	}
	b4Prune(t, s)
	mustOK(t, s.Close())
	df118Backdate(t, dir, time.Now().Add(-28*24*time.Hour))
	return g
}
func optionsMA5010(cap int) MaintOptions {
	o := b4Opts()
	o.MaxSourcePacks = cap
	o.Repack, o.GC, o.Placement, o.RecompressRaw = true, true, false, false
	return o
}
func TestMA5010RemoteCleaningRepeatedLimit(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	for _, tc := range []struct {
		name   string
		cap    int
		reopen bool
	}{{"roomy", 0, false}, {"narrow", 1, false}, {"narrow-reopen", 1, true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := fixtureMA5010(t, r, tc.name, false)
			s := b4OpenMaint(t, g.dir)
			kept := true
			var copied, getbytes, gets int64
			total := 0
			for epoch := 0; epoch < g.members+2; epoch++ {
				rs, e := remoteStoreFor(g.dir)
				mustOK(t, e)
				prior := rs.snapshot()
				rep, e := s.maintainOnline(context.Background(), optionsMA5010(tc.cap))
				mustOK(t, e)
				_, e = s.remoteCollect(0, true)
				mustOK(t, e)
				after := rs.snapshot()
				obj := df38PayloadKeys(t, g.dir)
				copied += rep.BytesWritten
				gets += after.Gets - prior.Gets
				getbytes += after.GetBytes - prior.GetBytes
				total += rep.PacksRetired
				kept = slices.Contains(obj, g.old)
				t.Logf("MA5010 arm=%s epoch=%d retired=%d cumulative=%d source=%d stage=%d old_present=%v gets=%d get_bytes=%d", tc.name, epoch+1, rep.PacksRetired, total, g.members, rep.BytesWritten, kept, after.Gets-prior.Gets, after.GetBytes-prior.GetBytes)
				if !kept || rep.PacksRetired == 0 {
					break
				}
				if tc.reopen {
					mustOK(t, s.Close())
					closeRemoteStore(g.dir)
					s = b4OpenMaint(t, g.dir)
				}
			}
			mustOK(t, s.Close())
			df38Read(t, g.dir, g.keep)
			t.Logf("MA5010 final arm=%s held=%v bytes_carried=%d gets=%d get_bytes=%d retired=%d bodies=%d", tc.name, kept, copied, gets, getbytes, total, len(g.keep))
			if tc.cap == 0 && kept {
				t.Fatal("roomy baseline did not release original object")
			}
			if !kept && total != g.members {
				t.Fatalf("released old key after %d of %d source retirements", total, g.members)
			}
		})
	}
}
func TestMA5012ProtectedRemoteRewrite(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	for _, protect := range []bool{false, true} {
		name := fmt.Sprintf("protect-%v", protect)
		g := fixtureMA5010(t, r, name, protect)
		s := b4OpenMaint(t, g.dir)
		rep, e := s.maintainOnline(context.Background(), optionsMA5010(0))
		mustOK(t, e)
		if rep.RemoteCleanObjects != 1 || rep.PacksRetired != g.members {
			t.Fatalf("economic pass not comparable: %+v", rep)
		}
		cr, e := s.remoteCollect(0, true)
		mustOK(t, e)
		if keep := slices.Contains(df38PayloadKeys(t, g.dir), g.old); keep != protect {
			t.Fatalf("old held=%v protected=%v %+v", keep, protect, cr)
		}
		if protect && cr.KeptProtected != 1 {
			t.Fatalf("no protected collector witness: %+v", cr)
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply, opt.ignoreCohorts = true, true
		off, e := s.remoteOffload(opt)
		mustOK(t, e)
		after := df38PayloadKeys(t, g.dir)
		if off.Objects < 1 || off.VerifyBytes != off.ObjectBytes || len(after) != off.Objects+map[bool]int{false: 0, true: 1}[protect] {
			t.Fatalf("no exact replacement/provider geometry: offload=%+v roster=%v", off, after)
		}
		t.Logf("MA5012 protected=%v old_bytes=%d carried=%d new_objects=%d new_bytes=%d kept_old=%v", protect, g.bytes, rep.BytesWritten, off.Objects, off.ObjectBytes, slices.Contains(after, g.old))
		mustOK(t, s.Close())
		df38Read(t, g.dir, g.keep)
		if protect {
			restored := filepath.Join(t.TempDir(), "protected-reader")
			df38Restore(t, g.artifact, restored, remoteRoleReader)
			df38Read(t, restored, g.ack)
			released, e := RemoteBackupRelease(g.dir, g.backup, true)
			mustOK(t, e)
			if released.Remaining != 0 {
				t.Fatalf("unexpected roots remaining: %+v", released)
			}
			cr, e := df38Collect(t, g.dir)
			mustOK(t, e)
			if !slices.Equal(cr.Deleted, []string{g.old}) || slices.Contains(df38PayloadKeys(t, g.dir), g.old) {
				t.Fatalf("post-release deletion differed: %+v", cr)
			}
			df38Read(t, g.dir, g.keep)
		}
	}
}
