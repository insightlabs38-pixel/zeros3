package main

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLR235NoChangeOptimizerCosts(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	basis := lr222Read(t, root, "nginx-1.28.2.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3")
	target := lr222Read(t, root, "nginx-1.28.3.tar.gz", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918")
	s0, s1 := sha256.Sum256(basis), sha256.Sum256(target)
	for _, title := range []string{"cache-disabled", "cache-enabled", "cache-enabled-second-pass"} {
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

			measure := func(stage string) {
				_, e := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
				mustOK(t, e)
				l.close()
				l.open()
				l.exact(stage)
				l.verifyOK(stage)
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
				byDir := map[string]int64{}
				e = filepath.WalkDir(l.dir, func(p string, de fs.DirEntry, e error) error {
					if e != nil || !de.Type().IsRegular() {
						return e
					}
					i, e := de.Info()
					if e != nil {
						return e
					}
					rel, e := filepath.Rel(l.dir, p)
					if e != nil {
						return e
					}
					name, _, hasPrefix := strings.Cut(rel, string(os.PathSeparator))
					if !hasPrefix {
						name = "[store-root]"
					}
					byDir[name] += i.Sys().(*syscall.Stat_t).Blocks * 512
					return nil
				})
				mustOK(t, e)
				total, pack, _ := fb13Allocation(t, l.dir)
				df0Log(t, "LR235", map[string]any{"arm": title, "stage": stage, "alloc": total, "pack": pack, "old_present": oldN, "fine_present": fineN, "dirs": byDir})

			}
			measure("published")
			n := 1
			if title == "cache-enabled-second-pass" {
				n = 2
			}
			for i := range n {
				p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: true, PackSmall: true, noPlanCache: title == "cache-disabled"}
				r, e := l.s.AuthorityOptimize(t.Context(), p)
				mustOK(t, e)
				if r.Failed != 0 || len(r.Changes) != 0 {
					t.Fatal("unexpected change", r.Changes)
				}
				df0Log(t, "LR235_OPT", map[string]any{"arm": title, "pass": i, "wall_s": r.Seconds, "candidate_s": r.CandidateSeconds, "reuse": r.Reuse})
				measure("reoptimized")
			}
		})
	}
}
