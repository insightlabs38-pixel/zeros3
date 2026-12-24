package main

// DF164-DF167 together.

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestDF167GroupLifecycle takes one history of rebuilt bodies through the tiers. Its cold packs are offloaded: ranges are read by plans (DF164), kept in the
// disk cache over a restart (DF165), and held by a backup. A recall takes the cached pages; the local packs get protection sets and one heals. Collection,
// audited and not, spares what the backup names (DF166), so the packs return to objects that are still there: nothing is sent or stored twice. The backup,
// restored as a reader and as a local store, and an archive read from the offloaded store give the same bytes and ranges.
func TestDF167GroupLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir, bodies, net := df164Store(t)
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 16 << 20
	t.Cleanup(func() { closeRemoteStore(dir); remoteDiskCacheBytes = oldDisk })
	ranges := func(s *Store) {
		t.Helper()
		for k, want := range bodies {
			n := int64(len(want))
			for _, r := range [][2]int64{{0, 1}, {n/3 - 7, 4096}, {n / 2, 300_000}, {n - 5000, 5000}} {
				got, err := df164Read(s, k, r[0], r[1])
				if err != nil || !bytes.Equal(got, want[r[0]:r[0]+r[1]]) {
					t.Fatalf("%s at %d+%d: %d bytes, %v", k, r[0], r[1], len(got), err)
				}
			}
		}
	}
	reopen := func(s *Store) *Store {
		t.Helper()
		if s != nil {
			mustOK(t, s.Close())
		}
		closeRemoteStore(dir)
		s, err := openStoreWith(dir, true, true, true)
		mustOK(t, err)
		return s
	}
	stats := func() RemoteStatsSnapshot {
		rs, err := remoteStoreFor(dir)
		mustOK(t, err)
		return rs.snapshot()
	}

	s := reopen(nil)
	ranges(s)
	cold := stats().Gets
	s = reopen(s)
	ranges(s)
	if st := stats(); cold == 0 || st.Gets*4 > cold || st.DiskHits == 0 {
		t.Fatalf("after a restart %d GETs, %d before, %d pages from disk", st.Gets, cold, st.DiskHits)
	}
	ents, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	snap := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ents}))
	objects := s.remoteStatus().RemoteObjects
	mustOK(t, s.Close())
	art := filepath.Join(t.TempDir(), "art")
	df38Backup(t, dir, art)
	keys := df38PayloadKeys(t, dir)

	// Back to local, protected there, one pack damaged and healed.
	s = reopen(nil)
	size := s.remoteStatus().RemoteBytes
	before := stats()
	rec, err := s.remoteRecall(nil, true)
	mustOK(t, err)
	if d := remoteStatsDelta(stats(), before); rec.Packs == 0 || d.GetBytes >= size || d.DiskHits == 0 {
		t.Fatalf("recall of %d bytes: %+v", size, d)
	}
	mustOK(t, s.reloadPacks())
	var pack string
	for _, p := range s.packSnap().packs {
		if p.tier == tierCold && !p.open {
			pack = p.path
		}
	}
	mustOK(t, s.Close())
	mustOK(t, protectInit(dir, protInitOptions{M: -1}))
	if rep := df156Sync(t, dir); rep.Uncovered+len(rep.Bad) != 0 {
		t.Fatalf("sets of recalled packs: %+v", rep)
	}
	good, err := os.ReadFile(pack)
	mustOK(t, err)
	df141Overwrite(t, pack, int64(len(good)/2), make([]byte, 5000))
	if _, vr, err := protectRepair(context.Background(), dir, nil); err != nil || !vr.OK() {
		t.Fatalf("repair: %+v %v", vr, err)
	}
	if got, err := os.ReadFile(pack); err != nil || !bytes.Equal(got, good) {
		t.Fatalf("the repaired pack differs: %v", err)
	}
	s = reopen(nil)
	ranges(s)

	// Collections spare the backup's objects; the packs leave into them.
	for _, audit := range []bool{true, false} {
		if c, err := s.remoteCollectWith(0, true, audit); err != nil || len(c.Deleted) != 0 || audit && c.KeptProtected != objects {
			t.Fatalf("collect, audit %v: %+v %v", audit, c, err)
		}
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	if err != nil || rep.Packs != rec.Packs || rep.ReusedObjects != objects || rep.Remote.Puts != 0 {
		t.Fatalf("offload into the backup's objects: %+v %v", rep, err)
	}
	mustOK(t, s.reloadPacks())
	if got := df38PayloadKeys(t, dir); !slices.Equal(got, keys) {
		t.Fatalf("remote objects %v, before %v", got, keys)
	}
	inv, err := s.remoteInventory(context.Background())
	if err != nil || inv.BackupOnlyObjects+inv.UnreferencedObjects != 0 {
		t.Fatalf("inventory: %+v %v", inv, err)
	}
	if c, err := s.remoteCollectWith(0, true, false); err != nil || len(c.Deleted) != 0 {
		t.Fatalf("collect after the return: %+v %v", c, err)
	}
	ranges(s)

	// An archive read through the remote, and both restores of the backup.
	var b bytes.Buffer
	roots, err := s.archiveRoots()
	mustOK(t, err)
	_, err = writeArchive(s, nil, roots, &b, archiveOptions{codec: archLZMA})
	mustOK(t, err)
	mustOK(t, s.Close())
	file := filepath.Join(t.TempDir(), "a.tar")
	mustOK(t, os.WriteFile(file, b.Bytes(), 0o644))
	view, err := df158Open(t, file).SnapshotOpenView(snap)
	mustOK(t, err)
	for i := range view.d.Entries {
		f, err := view.open(&view.d.Entries[i])
		mustOK(t, err)
		got := make([]byte, 300_000)
		_, err = f.ReadAt(got, f.Size/2)
		if want := bodies[f.Key]; err != nil || !bytes.Equal(got, want[f.Size/2:][:len(got)]) {
			t.Fatalf("archive: %s: %v", f.Key, err)
		}
		all, err := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
		if err != nil || !bytes.Equal(all, bodies[f.Key]) {
			t.Fatalf("archive: %s: %v", f.Key, err)
		}
	}
	if len(view.d.Entries) != len(bodies) {
		t.Fatalf("archive: %d entries", len(view.d.Entries))
	}
	mustOK(t, view.Close())
	for _, mode := range []string{remoteRoleReader, "local"} {
		dest := filepath.Join(t.TempDir(), mode)
		df38Restore(t, art, dest, mode)
		gets := net.gets.Load()
		s, err := OpenStore(dest)
		mustOK(t, err)
		ranges(s)
		df22ReadAll(t, s, bodies)
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("%s: %+v %v", mode, res, err)
		}
		if used := net.gets.Load() != gets; used != (mode != "local") {
			t.Fatalf("%s: remote read %v", mode, used)
		}
		mustOK(t, s.Close())
		closeRemoteStore(dest)
	}
}
