package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"testing"
	"time"
)

func TestLR233ReleasePinLifecycle(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	basis := lr222Read(t, root, "nginx-1.28.2.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3")
	target := lr222Read(t, root, "nginx-1.28.3.tar.gz", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918")
	s0, s1 := sha256.Sum256(basis), sha256.Sum256(target)
	for _, optimize := range []bool{false, true} {
		title := "maintenance"
		if optimize {
			title = "optimizer-then-maintenance"
		}
		t.Run(title, func(t *testing.T) {
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			l.put("base", basis)
			l.put("target", target)
			old := l.man("base")
			ent, e := l.s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			sn := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}
			mustOK(t, l.s.publishSnapshot(sn))
			recipe := lr232Compile(t, basis, target, lr232Fixed(len(basis), 8<<10))
			b := l.s.newCASBatch()
			defer b.Abort()
			add := func(p []byte) [32]byte { id, e := b.Add(p); mustOK(t, e); return id }
			var pin []authPiece
			for i, m := range recipe.members {
				p, e := recipe.get(m.SHA)
				mustOK(t, e)
				if add(p) != m.SHA {
					t.Fatal("basis emission differs")
				}
				if i < recipe.count {
					pin = append(pin, authPiece{m.SHA, m.Size})
				}
			}
			id := add(recipe.wire)
			mustOK(t, b.Flush())
			mustOK(t, l.s.ensureFeature(agFeature))
			publish := func(r *authRecord) { _, _, e := l.s.authProve(r, 8); mustOK(t, e); mustOK(t, l.s.authPublish(r)) }
			publish(&authRecord{SHA: s0, Size: int64(len(basis)), Form: authFormPin, Gen: 1, Pieces: pin})
			publish(&authRecord{SHA: s1, Size: int64(len(target)), Form: authFormRep, Gen: 1, Root: &repRoot{Rep: id, ObjSHA: s1, ObjSize: int64(len(target)), ManifestUUID: l.man("target").ManifestUUID}})
			snapshotLive := true
			measure := func(stage string) {
				_, e := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
				mustOK(t, e)
				l.close()
				l.open()
				l.exact(stage)
				l.verifyOK(stage)
				if snapshotLive {
					ss, e := l.s.readSnapshot(sn.SnapshotID)
					mustOK(t, e)
					for _, entry := range ss.Entries {
						h, e := decodeHexSHA256(entry.ManifestSHA256)
						mustOK(t, e)
						m, e := l.s.readVerifiedManifest(entry.ManifestUUID, h)
						mustOK(t, e)
						expected := basis
						if entry.Key == "target" {
							expected = target
						}
						got := repReadAll(t, l.s, m, byteRange{0, int64(len(expected)) - 1})
						if !bytes.Equal(got, expected) {
							t.Fatal("snapshot changed", stage, entry.Key)
						}
					}
				}
				oldN, fineN := 0, 0
				for _, c := range old.Chunks {
					h, e := decodeHexSHA256(c.SHA256)
					mustOK(t, e)
					if n, e := l.s.casStat(h); e == nil && n == c.Length {
						oldN++
					}
				}
				for _, c := range pin {
					if n, e := l.s.casStat(c.SHA); e == nil && n == c.Len {
						fineN++
					}
				}
				r, e := l.s.authLoad(s0)
				if e != nil && !errors.Is(e, os.ErrNotExist) {
					t.Fatal(e)
				}
				k := "none"
				if r != nil {
					k = authFormName(r.Form)
				}
				total, pack, _ := fb13Allocation(t, l.dir)
				df0Log(t, "LR233", map[string]any{"stage": stage, "branch": title, "alloc": total, "pack": pack, "original_cdc_present": oldN, "fine_present": fineN, "fine_total": len(pin), "basis_auth": k})
			}
			measure("published")
			if optimize {
				p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: true, PackSmall: true}
				r, e := l.s.AuthorityOptimize(t.Context(), p)
				mustOK(t, e)
				if r.Failed != 0 {
					t.Fatal(r.Changes)
				}
				df0Log(t, "LR233_OPT", r.Changes)
				measure("reoptimized")
			}
			mustOK(t, l.s.DeleteObject("b", "base"))
			delete(l.want, "base")
			l.offline(func() {
				_, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
				mustOK(t, e)
			})
			measure("base-deleted-snapshot-kept")
			mustOK(t, l.s.deleteSnapshot(sn.SnapshotID))
			snapshotLive = false
			measure("base-and-snapshot-expired")
			mustOK(t, l.s.AuthorityRevert(s1))
			measure("translated-target-reverted")
		})
	}
}
