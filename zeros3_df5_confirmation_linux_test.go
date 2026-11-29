//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestDF5AuthenticConfirmation(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF5_CONFIRMATION")
	if dir == "" {
		t.Skip("requires the independently fetched DF5 archives")
	}
	for _, family := range []struct {
		name  string
		files [2]string
		pins  [2]string
	}{
		{"libexpat", [2]string{"libexpat-2.6.2.tar.gz", "libexpat-2.6.3.tar.gz"}, [2]string{"fbd032683370d761ba68dba2566d3280a154f5290634172d60a79b24d366d9dc", "2dbff05dad8ccf08a24d2858c2c16802c22a22db6526db32ecb0fa17eea2ae61"}},
		{"libarchive", [2]string{"libarchive-3.7.4.tar.gz", "libarchive-3.7.5.tar.gz"}, [2]string{"cf7fc85b9f663c06dc2b7036b7ee54d02712167e04b07bdcc4c27553abf2d6ff", "79b012035506c709495e982c36248253337c88e2e162636ec0505edff40f00d1"}},
		{"libyaml", [2]string{"libyaml-0.2.4.tar.gz", "libyaml-0.2.5.tar.gz"}, [2]string{"02265e0229675aea3a413164b43004045617174bdb2c92bf6782f618f8796b55", "fa240dbf262be053f3898006d502d514936c818e422afdcf33921c63bed9bf2e"}},
	} {
		t.Run(family.name, func(t *testing.T) {
			var archives [2][]byte
			for i, file := range family.files {
				data, err := os.ReadFile(filepath.Join(dir, file))
				mustOK(t, err)
				if fmt.Sprintf("%x", sha256.Sum256(data)) != family.pins[i] {
					t.Fatalf("fixture identity changed for %s", file)
				}
				archives[i] = data
				df0Log(t, "DF5FIXTURE", map[string]any{"family": family.name, "file": file, "wire_sha256": family.pins[i], "bytes": len(data)})
			}
			for _, mode := range []string{"bitpatch", "distance-corrected", "relative"} {
				t.Run(mode, func(t *testing.T) { df5ConfirmCompiled(t, family.name, mode, archives[0], archives[1]) })
			}
		})
	}
}

func df5ConfirmCompiled(t *testing.T, family, mode string, base, target []byte) {
	t.Helper()
	seed := newAuthLab(t)
	seed.put("basis/tree", base)
	seed.put("release", target)
	mustOK(t, seed.s.ensureFeature(agFeature))
	anchor, leaf := seed.man("basis/tree"), seed.man("release")
	pinned, err := seed.s.captureSnapshotEntries("b", "basis")
	mustOK(t, err)
	if len(pinned) != 1 {
		t.Fatal("confirmation must retain the exact basis before publication")
	}
	snapshot := newUUIDv7()
	mustOK(t, seed.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion,
		SnapshotID: snapshot, CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "basis", Entries: pinned}))
	mustOK(t, seed.s.DeleteObject("b", "basis/tree"))
	delete(seed.want, "basis/tree")
	seed.offline(func() {
		_, err := pruneHistoryStore(seed.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	c, err := prepareCompiledAuthority(t.Context(), anchor, leaf, base, target, mode)
	if err != nil {
		df0Log(t, "DF5COMPILEREFUSAL", map[string]any{"family": family, "mode": mode, "reason": err.Error()})
		return
	}
	mustOK(t, seed.s.stageCompiledAuthority(t.Context(), c, 0))
	record := &authRecord{SHA: c.root.ObjSHA, Size: c.root.ObjSize, Gen: 1, Form: authFormRep, Root: c.root}
	_, _, err = seed.s.authProve(record, 3)
	mustOK(t, err)
	mustOK(t, seed.s.authPublish(record))
	mustOK(t, seed.s.deleteSnapshot(snapshot))
	_, err = seed.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	wire, err := seed.s.casRead(record.Root.Rep)
	mustOK(t, err)
	rep, err := unmarshalRep(wire, repProdLimits)
	mustOK(t, err)
	victims := [2][32]byte{record.Root.Rep, rep.Members[0].SHA}
	var moved bool
	if location, ok := seed.s.packLookup(victims[1]); ok {
		pack := seed.s.packSnap().packs[location.pack]
		dst := tierHot
		if pack.tier == tierHot {
			dst = tierCold
		}
		mustOK(t, seed.s.movePack(pack.id, pack.tier, dst))
		mustOK(t, seed.s.reloadPacks())
		moved = true
	}
	seed.verifyOK("confirmation closure after snapshot expiry and relocation")
	var transfer bytes.Buffer
	mustOK(t, seed.s.ExportAuthorityClosure(record.SHA, &transfer))
	compiled := newAuthLab(t)
	mustOK(t, compiled.s.ImportAuthorityClosure(&transfer))
	compiled.put("release", target)
	_, matching := fb16TestServer(t, compiled, "df5-authentic-compiled", false, false)

	plain := newAuthLab(t)
	plain.put("release", target)
	_, direct := fb16TestServer(t, plain, "df5-authentic-direct", false, false)
	seed.close()
	for i, victim := range victims {
		fault := []string{"missing-root", "corrupt-basis"}[i]
		remotes := []struct {
			name string
			cfg  syncClientConfig
		}{{"same-closure", matching}, {"exact-cdc", direct}}
		for _, remote := range remotes {
			lanes := []string{"incumbent", "metadata-last", "metadata-first"}
			if os.Getenv("ZEROS3_DF5_REVERSE") == "1" {
				slices.Reverse(lanes)
			}
			for _, lane := range lanes {
				t.Run(fault+"/"+remote.name+"/"+lane, func(t *testing.T) {
					l := &authLab{t: t, dir: t.TempDir()}
					mustOK(t, os.CopyFS(l.dir, os.DirFS(seed.dir)))
					l.open()
					defer l.close()
					if i == 0 {
						removeChunkAnyLayout(t, l.s, victim)
					} else {
						corruptChunkAnyLayout(t, l.s, victim)
					}
					l.offline(func() {})
					verified, err := l.s.Verify(true)
					mustOK(t, err)
					if verified.OK() {
						t.Fatal("injected physical failure was not detected")
					}
					allocatedBefore, _, _ := fb13Allocation(t, l.dir)
					startIO := satCounterFile("/proc/self/io")
					cpu, at := fb13CPU(), time.Now()
					stats, err := l.s.repairFromPeer(repairConfig{
						Peer: remote.cfg, Out: io.Discard, Workers: 1,
						ExactAuthority: lane != "incumbent", metadataLast: lane == "metadata-last",
					})
					elapsed, usedCPU := time.Since(at), fb13CPU()-cpu
					ioEnd := satCounterFile("/proc/self/io")
					mustOK(t, err)
					l.offline(func() {})
					post, err := l.s.Verify(true)
					mustOK(t, err)
					if stats.PostRepairOK != post.OK() || lane != "incumbent" && !post.OK() {
						t.Fatalf("post-repair qualification failed: %+v %v", stats.ScopedAuthority, post.Issues)
					}
					if post.OK() {
						out := gf2SignedReader(t, l)("release", 0, 0)
						if !bytes.Equal(out, target) {
							t.Fatal("repaired object lost wire identity")
						}
					}
					out := mustLoad(t, l.s, record.SHA)
					_, physical := l.s.casRead(victim)
					allocatedAfter, _, _ := fb13Allocation(t, l.dir)
					df0Log(t, "DF5CONFIRM", map[string]any{"family": family, "codec": mode, "fault": fault, "peer": remote.name,
						"lane": lane, "moved": moved, "form": authFormName(out.Form), "generation": out.Gen, "exact_digest": physical == nil,
						"post_verify_ok": post.OK(), "object_repairs": stats.ObjectsRepaired, "digest_repairs": stats.Repaired,
						"raw_peer_payload": stats.PayloadFetched, "scope": stats.ScopedAuthority, "before_bytes": allocatedBefore,
						"after_bytes": allocatedAfter, "wall_ns": elapsed.Nanoseconds(), "cpu_ns": usedCPU.Nanoseconds(), "io": satDiff(startIO, ioEnd)})
				})
			}
		}
	}
}
