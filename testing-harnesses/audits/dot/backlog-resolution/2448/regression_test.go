package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogSnapshotLineageSlot2448(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	revisions := []int{223, 227, 231, 235}
	hashes := []string{"c4969c134c4d26c73f6dc06187daee2d0f1e64e7d3f632db636aa2dba31c9a84", "20b29ccd86c029b8afe8df5e6f065527837c6cc27107ceddaffd0939148b4253", "83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d", "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"}
	anchors := []string{"func parseServedManifest(", "func punchHole(", "func listGroup(", "func (cc *coldCarry) readCarried(", "func RemoteBackupRestore(", "func (srv *Server) handleSyncChunkDownload(", "func (s *Store) putSnapshotPage(", "func archErr("}
	samples := make([][][]byte, len(revisions))
	for i, n := range revisions {
		raw, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", n))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != hashes[i] {
			t.Fatal("actual source revision")
		}
		for _, a := range anchors {
			at := bytes.Index(raw, []byte(a))
			if at < 0 || bytes.Count(raw, []byte(a)) != 1 || at+131072 > len(raw) {
				t.Fatal("anchor", a)
			}
			samples[i] = append(samples[i], raw[at:at+131072])
		}
	}
	type binding struct {
		key       string
		previous  [32]byte
		ambiguous bool
	}
	for _, shuffle := range []bool{false, true} {
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		must(s.CreateBucket("history"))
		must(s.KeepVersions("history"))
		previous := map[string][32]byte{}
		lineage := map[[32]byte]binding{}
		var snaps []string
		var values []map[string][]byte
		for i := range revisions {
			current := map[string][]byte{}
			for j := range anchors {
				k := fmt.Sprintf("family-%02d", j)
				index := j
				if shuffle {
					index = (j + i*3) % len(anchors)
				}
				b := samples[i][index]
				sum := sha256.Sum256(b)
				current[k] = b
				if old, ok := previous[k]; ok && old != sum {
					if x, seen := lineage[sum]; seen && (x.key != k || x.previous != old) {
						x.ambiguous = true
						lineage[sum] = x
					} else if !seen {
						lineage[sum] = binding{key: k, previous: old}
					}
				}
				previous[k] = sum
				_, e = s.PutObject("history", k, b, "application/octet-stream", nil)
				must(e)
			}
			id := newUUIDv7()
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "history"}
			d.Entries, e = s.captureSnapshotEntries("history", "")
			must(e)
			must(s.publishSnapshot(d))
			snaps = append(snaps, id)
			values = append(values, current)
		}
		s.sealSegments()
		must(s.Close())
		for arm := 0; arm < 2; arm++ {
			dir := filepath.Join(t.TempDir(), "store")
			must(os.CopyFS(dir, os.DirFS(root)))
			s, e = OpenStore(dir)
			must(e)
			var graph *rgGraph
			var inv map[uint64][]int32
			var byKey map[string][]int32
			proposed, already, changed := 0, 0, 0
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "history", AllowDelta: true, AllowRep: true, Apply: true, MinObject: 32768, MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, Order: "oldest"}, Profile: "archive", Discovery: "sketch", Algorithm: "global", MaxEvals: 4096, noPlanCache: true}.norm()
			p.discover = func(g *rgGraph, v int32) rgCandSet {
				if graph != g {
					graph = g
					inv = map[uint64][]int32{}
					byKey = map[string][]int32{}
					for i, n := range g.nodes {
						if n.obj == nil || n.sk == nil {
							continue
						}
						u := int32(i)
						for _, f := range n.sk {
							inv[f] = append(inv[f], u)
						}
						k := n.obj.bucket + "\x00" + n.obj.key
						byKey[k] = append(byKey[k], u)
					}
				}
				singles := g.rgCandidates(v, inv, byKey)
				target := g.nodes[v]
				if b, ok := lineage[target.sha]; ok && !b.ambiguous && target.obj != nil && target.obj.key == b.key {
					if u, ok := g.idx[b.previous]; ok && u != v {
						n := g.nodes[u]
						if n.live && n.sk != nil && n.obj != nil && n.obj.bucket == target.obj.bucket && n.size <= xdMaxObject && g.canonOrderOK(v, u) {
							proposed++
							if slices.Contains(singles, u) {
								already++
							} else if arm == 1 {
								// Same exact maximum shortlist count: reserve one slot, replacing
								// the incumbent lowest-ranked candidate only when it is full.
								if len(singles) == g.pol.Candidates {
									singles = slices.Clone(singles)
									singles[len(singles)-1] = u
								} else {
									singles = append(singles, u)
								}
								changed++
							}
						}
					}
				}
				g.disc.Singles += len(singles)
				return rgCandSet{singles: singles}
			}
			start := time.Now()
			rep, e := s.AuthorityOptimize(t.Context(), p)
			must(e)
			elapsed := time.Since(start)
			if rep.Failed != 0 {
				t.Fatal("native optimize failed", rep.Failed)
			}
			verify := func(from int) {
				for i := from; i < len(snaps); i++ {
					v, e := s.SnapshotOpenView(snaps[i])
					must(e)
					for k, want := range values[i] {
						b, e := v.object(k)
						must(e)
						if !bytes.Equal(b, want) {
							t.Fatal("exact native snapshot payload", i, k)
						}
					}
					must(v.Close())
				}
				for k, want := range values[len(values)-1] {
					_, b, e := s.GetObject("history", k)
					must(e)
					if !bytes.Equal(b, want) {
						t.Fatal("exact current")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			}
			verify(0)
			s.sealSegments()
			must(s.Close())
			_, e = gcCollect(dir, true)
			must(e)
			s, e = OpenStore(dir)
			must(e)
			pre := s.allocatedBytes()
			// Retire two earlier snapshots and all but the newest historical version
			// per key, then actual GC/repack; surviving snapshots remain exact.
			must(s.deleteSnapshot(snaps[0]))
			must(s.deleteSnapshot(snaps[1]))
			keep := 1
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "history", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&pr))
			s.sealSegments()
			must(s.Close())
			_, e = gcCollect(dir, true)
			must(e)
			repack, e := repackStore(dir, repackOptions{TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true, KeepUnchanged: false, Layout: layoutLocality})
			must(e)
			if !repack.LiveSetOK {
				t.Fatal(repack.Issues)
			}
			s, e = OpenStore(dir)
			must(e)
			verify(2)
			var depth, forms int
			for _, m := range values[2:] {
				for _, b := range m {
					r, e := s.authLoad(sha256.Sum256(b))
					must(e)
					if r != nil {
						forms++
						depth = max(depth, int(r.Depth))
					}
				}
			}
			var packs int64
			for _, p := range s.packSnap().packs {
				packs += p.size
			}
			t.Logf("shuffle=%v arm=%d predecessors=%d already=%d slot_changed=%d candidates=%d planned=%d applied=%d preprune_alloc=%d postprune_alloc=%d postprune_pack_bytes=%d surviving_authority_incidences=%d max_depth=%d optimizer_wall=%s", shuffle, arm, proposed, already, changed, graph.disc.Singles, rep.Planned.Bytes, rep.Applied, pre, s.allocatedBytes(), packs, forms, depth, elapsed)
			must(s.Close())
			must(os.RemoveAll(dir))
		}
	}
}
