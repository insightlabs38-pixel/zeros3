package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type merkleFixture2313 map[string][]byte

func (m merkleFixture2313) get(id string) ([]byte, []string, error) {
	b, ok := m[id]
	if !ok {
		return nil, nil, fmt.Errorf("unknown fixture node")
	}
	kids, e := merkleKids(b)
	return b, kids, e
}
func fixtureMerkle2313(src []byte, n int, tag byte) ([]byte, error) {
	h := merkleHashes[tag]
	m := merkleFixture2313{}
	add := func(p []byte) string { k := string(h.sum(p)); m[k] = p; return k }
	keys := make([]string, n)
	for i := range keys {
		p := binary.AppendUvarint([]byte{1, 0}, uint64(i))
		at := (i * 137) % (len(src) - 128)
		p = append(p, src[at:at+128]...)
		keys[i] = add(p)
	}
	for len(keys) > 1 {
		var parents []string
		for i := 0; i < len(keys); i += 15 {
			k := append([]string(nil), keys[i:min(len(keys), i+15)]...)
			// Share the first existing child with neighboring branches, no duplicate
			// native archive node record; ordinary DAG visited exactly once.
			if i > 0 {
				k = append(k, keys[0])
			}
			p := binary.BigEndian.AppendUint16([]byte{2, 0}, uint16((1<<uint(len(k)))-1))
			for _, id := range k {
				p = binary.AppendUvarint(p, uint64(len(id)))
				p = append(p, id...)
			}
			parents = append(parents, add(p))
		}
		keys = parents
	}
	var out bytes.Buffer
	e := merkleSnapshot(m, keys[0], &out)
	return out.Bytes(), e
}
func TestBacklogOwningSectionRepack2313(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	for _, tag := range []byte{1, 3} { // non-direct owning section and direct SHA256 control
		for _, holdMode := range []string{"none", "snapshot", "other-key"} {
			pinned, other := holdMode == "snapshot", holdMode == "other-key"
			t.Run(fmt.Sprintf("%d-%s", tag, holdMode), func(t *testing.T) {
				oldData, e := fixtureMerkle2313(raw, 4096, tag)
				must(e)
				newData, e := fixtureMerkle2313(raw, 1024, tag)
				must(e)
				rootDir := t.TempDir()
				s, e := OpenStore(rootDir)
				must(e)
				must(s.CreateBucket("fixture2313"))
				put := func(data []byte) manifestV1 {
					_, e = s.PutObject("fixture2313", "archive", data, "", nil)
					must(e)
					obj, body, e := s.GetObject("fixture2313", "archive")
					must(e)
					if !bytes.Equal(body, data) {
						t.Fatal("raw source")
					}
					man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
					must(e)
					must(s.repBuild(man))
					return man
				}
				oldMan := put(oldData)
				if other {
					en, e := s.PutObject("fixture2313", "neighbor", oldData, "", nil)
					must(e)
					m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
					must(e)
					must(s.repBuild(m))
				}
				var snap string
				if pinned {
					snap = newUUIDv7()
					_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "fixture2313"}, s.publishSnapshotData)
					must(e)
				}
				latest := put(newData)
				prior, e := s.loadRepRoot(latest.ManifestUUID)
				must(e)
				oldRoot, e := s.loadRepRoot(oldMan.ManifestUUID)
				must(e)
				if prior.Rep == oldRoot.Rep {
					t.Fatal("source changed but root identity same")
				}
				zero := 0
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture2313", Key: "archive", KeepLast: &zero})
				must(e)
				must(s.ApplyHistoryPrune(&pr))
				// Same initial compaction before the two matched physical stores diverge.
				rr, e := s.reachabilityScan(false, nil)
				must(e)
				co := compactOptions{TargetBytes: 1 << 20, MinBytes: (1 << 20) / packMinFraction, Compress: true, Layout: layoutLocality, PackSmall: true}
				_, e = s.compactLive(rr.liveSet(), co)
				must(e)
				s.sealSegments()
				must(s.Close())
				for _, arm := range []int{0, 2} {
					dir := filepath.Join(t.TempDir(), "store")
					cmd := exec.Command("cp", "-a", "--reflink=never", "--sparse=always", rootDir, dir)
					if b, e := cmd.CombinedOutput(); e != nil {
						t.Fatal("exact scratch store copy", e, string(b))
					}
					s, e := OpenStore(dir)
					must(e)
					oldRep, e := s.loadRepRoot(latest.ManifestUUID)
					must(e)
					before := s.allocatedBytes()
					cl, e := s.repClosureOf(oldRep)
					must(e)
					sum := func(c *repClosure) int64 {
						var n int64
						for _, r := range c.chunks {
							n += r.Length
						}
						return n
					}
					oldReach := sum(cl)
					newReach := oldReach
					startRewrite := time.Now()
					if arm == 1 {
						// Test-only private catalog removal under exclusive fixture ownership.
						// Keep old root published until exact reconstruction proof and native
						// replacement; actual other pinned root's catalog remains present.
						s.repInvalidate()
						s.repEnsure()
						s.rep.catMu.Lock()
						if s.rep.cat == nil {
							s.rep.catMu.Unlock()
							t.Fatal("catalog unavailable")
						}
						s.rep.cat.remove(oldRep.Rep)
						s.rep.catMu.Unlock()
						rebuilt, floor, e := s.repConstructAt(latest, bytes.NewReader(newData), nil, 0, false)
						must(e)
						if rebuilt.ManifestUUID != oldRep.ManifestUUID || rebuilt.ObjSHA != sha256.Sum256(newData) {
							t.Fatal("replacement identity")
						}
						cl, e = s.repClosureOf(rebuilt)
						must(e)
						newReach = sum(cl)
						must(s.publishRepRootAt(rebuilt, floor))
						s.repInvalidate()
						s.repEnsure()
					} else if arm == 2 {
						graph := &graphBuilder{g: newLiveGraph(0)}
						beforeScan, e := s.reachabilityScanOpts(reachOpts{graph: graph})
						must(e)
						if !beforeScan.OK() || graph.bad != "" || !graph.installBodies(&beforeScan) || !graph.installReps(&beforeScan) {
							t.Fatal("actual exact graph construction", graph.bad, beforeScan.Issues)
						}
						if graph.g.reps[oldRep.ManifestUUID] == nil {
							t.Fatal("target graph representation absent")
						}
						rebuilt, floor, e := directResection2313(s, oldRep)
						must(e)
						if rebuilt != nil {
							if rebuilt.ManifestUUID != oldRep.ManifestUUID || rebuilt.ObjSHA != oldRep.ObjSHA {
								t.Fatal("exact direct resection identity")
							}
							cl, e = s.repClosureOf(rebuilt)
							must(e)
							newReach = sum(cl)
							newGraph, e := graphRepFrom(rebuilt, cl)
							must(e)
							oldGraph := graph.g.reps[oldRep.ManifestUUID]
							removal, addition := map[[32]byte]int64{}, map[[32]byte]int64{}
							newSet := map[[32]byte]bool{}
							for _, x := range newGraph.own {
								newSet[x.sum] = true
								if !beforeScan.tbl.has(x.sum) {
									addition[x.sum] = x.n
								}
							}
							for _, x := range oldGraph.own {
								slot := graph.g.chunks.find(x.sum)
								if slot < 0 || graph.g.chunks.cnt[slot] == 0 {
									t.Fatal("target refs absent")
								}
								if !newSet[x.sum] && graph.g.chunks.cnt[slot] == 1 {
									removal[x.sum] = x.n
								}
							}
							// Actual all-owner independent live-set diff after
							// exact proved publication in the exclusive clone.
							must(s.publishRepRootAt(rebuilt, floor))
							s.repInvalidate()
							s.repEnsure()
							afterScan, e := s.reachabilityScanOpts(reachOpts{})
							must(e)
							if !afterScan.OK() {
								t.Fatal(afterScan.Issues)
							}
							actualRemove, actualAdd := map[[32]byte]int64{}, map[[32]byte]int64{}
							for _, x := range beforeScan.tbl.keys {
								if !afterScan.tbl.has(x) {
									actualRemove[x] = beforeScan.tbl.lens[beforeScan.tbl.find(x)]
								}
							}
							for _, x := range afterScan.tbl.keys {
								if !beforeScan.tbl.has(x) {
									actualAdd[x] = afterScan.tbl.lens[afterScan.tbl.find(x)]
								}
							}
							if !maps.Equal(removal, actualRemove) || !maps.Equal(addition, actualAdd) {
								t.Fatalf("exact all-owner delta mismatch removal %d/%d addition %d/%d", len(removal), len(actualRemove), len(addition), len(actualAdd))
							}
							var removed, added int64
							for _, n := range removal {
								removed += n
							}
							for _, n := range addition {
								added += n
							}
							t.Logf("actual global owner delta mode=%s removed=%d bytes=%d added=%d bytes=%d", holdMode, len(removal), removed, len(addition), added)

						}
					}
					rewriteElapsed := time.Since(startRewrite)
					s.sealSegments()
					preMaintenance := s.allocatedBytes()
					must(s.Close())
					_, e = gcCollect(dir, true)
					must(e)
					op := repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 95, Compress: true, KeepUnchanged: true, MinBenefit: .01, Layout: layoutLocality}
					rep, e := repackStore(dir, op)
					must(e)
					if !rep.LiveSetOK {
						t.Fatal("actual repack", rep.Issues)
					}
					s, e = OpenStore(dir)
					must(e)
					s.setRepMode(repModePrefer)
					target, e := s.loadRepRoot(latest.ManifestUUID)
					must(e)
					source := s.newRepSource(target.Descs, nil)
					env := &repEnv{Src: source, Limits: repProdLimits}
					n, sha, e := env.reconstruct(target.Rep, io.Discard)
					must(e)
					source.close()
					if n != int64(len(newData)) || sha != sha256.Sum256(newData) {
						t.Fatal("native replacement proof after physical repack")
					}
					cred := Credentials{AccessKeyID: "LOCAL2313", SecretAccessKey: "OwnedResection"}
					srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
					cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
					res, data, e := cfg.signAndDo(context.Background(), http.MethodGet, syncObjectPath("fixture2313", "archive"), nil, nil)
					must(e)
					if res.StatusCode != 200 || !bytes.Equal(data, newData) {
						t.Fatal("signed current", res.StatusCode)
					}
					srv.Close()
					if other {
						_, data, e := s.GetObject("fixture2313", "neighbor")
						must(e)
						if !bytes.Equal(data, oldData) {
							t.Fatal("other current root exact")
						}
					}
					if pinned {
						f, e := s.SnapshotOpenFile(snap, "archive")
						must(e)
						data, e := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
						must(e)
						if !bytes.Equal(data, oldData) {
							t.Fatal("old pinned snapshot")
						}
						root, e := s.loadRepRoot(oldMan.ManifestUUID)
						must(e)
						src := s.newRepSource(root.Descs, nil)
						env := &repEnv{Src: src, Limits: repProdLimits}
						n, h, e := env.reconstruct(root.Rep, io.Discard)
						must(e)
						src.close()
						if n != int64(len(oldData)) || h != sha256.Sum256(oldData) {
							t.Fatal("old representation root")
						}
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
					t.Logf("tag=%d mode=%s arm=%d old_reach=%d new_reach=%d allocated_before=%d allocated_premaintenance=%d allocated_final=%d rewrite=%s repack=%+v", tag, holdMode, arm, oldReach, newReach, before, preMaintenance, s.allocatedBytes(), rewriteElapsed, rep)
					must(s.Close())
				}
			})
		}
	}
}

// Test-only exclusive scratch owner; no catalog mutation before proof and no
// concurrent publication claim. Only source-root-pinned descriptors resolve.
func directResection2313(s *Store, old *repRoot) (*repRoot, int, error) {
	b := s.newRepBuilder(old.ObjSize, func(k [32]byte) *repDesc { return old.Descs[k] }, nil)
	defer b.close()
	c, e := b.env.open(old.Rep)
	if e != nil {
		return nil, 0, e
	}
	if c.Rep.Kind != repKindMerkle {
		return nil, 0, errRepUnsupported
	}
	if len(c.Rep.Indexes) == 0 {
		return nil, 0, nil
	}
	for _, x := range c.Rep.Indexes {
		if !x.Owns {
			return nil, 0, errRepUnsupported
		}
	}
	m, e := newMerkleDec(c)
	if e != nil {
		return nil, 0, e
	}
	if e = merkleWalk(m, m.root, func(id string, p []byte) error { return nil }); e != nil {
		return nil, 0, e
	}
	if len(m.sha) >= len(m.nodes) {
		return nil, 0, nil
	}
	data, count, e := repBuildIndex(len(m.root), m.sha)
	if e != nil {
		return nil, 0, e
	}
	ref, e := b.putBlob(data)
	if e != nil {
		return nil, 0, e
	}
	candidate := *c.Rep
	candidate.Indexes = []repIndex{{KeyWidth: len(m.root), Count: count, Ref: ref, Owns: true}}
	id, e := b.finishRep(&candidate)
	if e != nil {
		return nil, 0, e
	}
	if e = b.flush(); e != nil {
		return nil, 0, e
	}
	if e = b.proof(id, old.ObjSize, old.ObjSHA); e != nil {
		return nil, 0, e
	}
	reach, e := b.env.reachable(id)
	if e != nil {
		return nil, 0, e
	}
	root := &repRoot{ManifestUUID: old.ManifestUUID, ObjSHA: old.ObjSHA, ObjSize: old.ObjSize, Rep: id, Descs: map[[32]byte]*repDesc{}}
	for _, oid := range reach.Order {
		if x := b.src.desc(oid); x != nil {
			root.Descs[oid] = x
		}
	}
	floor, e := repFloorOf(b.env, reach)
	if e != nil {
		return nil, 0, e
	}
	return root, floor, nil
}
