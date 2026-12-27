package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type renameFile2042 struct {
	Path, Blob, SHA256, File string
	Bytes                    int
	Rename                   bool
}
type renameArm2042 struct {
	Commit string
	Files  []renameFile2042
}
type renamePair2042 struct {
	Repo, Pair     string
	Parent, Target renameArm2042
	Renames        []struct {
		N, P, S string
		A, D    int
	}
}

func TestBacklogRealCrossPathHistory2042(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/2042"
	var receipts []struct {
		Pair, Arm, Commit string
		Verified          int
	}
	raw, e := os.ReadFile(filepath.Join(root, "tree-receipts.json"))
	must(e)
	must(json.Unmarshal(raw, &receipts))
	if len(receipts) != 6 {
		t.Fatal("actual independent Git tree receipts")
	}
	paths, e := filepath.Glob(filepath.Join(root, "data", "*", "manifest.json"))
	must(e)
	if len(paths) != 3 {
		t.Fatal("actual source pair coverage")
	}
	for _, p := range paths {
		raw, e := os.ReadFile(p)
		must(e)
		var x renamePair2042
		must(json.Unmarshal(raw, &x))
		t.Run(x.Pair, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("actual"))
			must(s.KeepVersions("actual"))
			parent := map[string]renameFile2042{}
			target := map[string]renameFile2042{}
			for _, v := range x.Parent.Files {
				parent[v.Path] = v
			}
			for _, v := range x.Target.Files {
				target[v.Path] = v
			}
			type known struct{ old, new renameFile2042 }
			moves := map[string]known{}
			for _, f := range x.Renames {
				if f.S != "renamed" || f.A+f.D == 0 {
					continue
				}
				a, ok := parent[f.P]
				b, bok := target[f.N]
				if !ok || !bok || a.SHA256 == b.SHA256 {
					continue
				}
				moves[b.SHA256] = known{a, b}
			}
			if len(moves) == 0 {
				t.Fatal("no genuine changed cross-path targets")
			}
			var bodies [][]byte
			var mans []manifestV1
			for _, arm := range []renameArm2042{x.Parent, x.Target} {
				for _, v := range arm.Files {
					b, e := os.ReadFile(v.File)
					must(e)
					if len(b) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA256 {
						t.Fatal("source body identity", v.Path)
					}
					o, e := s.PutObject("actual", v.Path, b, "application/octet-stream", nil)
					must(e)
					man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
					must(e)
					mans = append(mans, man)
					bodies = append(bodies, b)
				}
			}
			observed := map[string]bool{}
			found := map[string]bool{}
			candidateSummary := map[string][]string{}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Candidates: 4, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: "mixed", Discovery: "region"}
			pol.observeDiscovery = func(g *rgGraph, v int32, cs rgCandSet) {
				id := fmt.Sprintf("%x", g.nodes[v].sha)
				z, ok := moves[id]
				if !ok {
					return
				}
				observed[id] = true
				var names []string
				hit := false
				for _, u := range cs.singles {
					n := g.nodes[u]
					h := fmt.Sprintf("%x", n.sha)
					if h == z.old.SHA256 {
						hit = true
					}
					names = append(names, n.obj.key+":"+h[:12])
				}
				for _, many := range cs.multi {
					for _, u := range many {
						n := g.nodes[u]
						h := fmt.Sprintf("%x", n.sha)
						if h == z.old.SHA256 {
							hit = true
						}
						names = append(names, "multi:"+n.obj.key+":"+h[:12])
					}
				}
				found[id] = hit
				candidateSummary[id] = names
			}
			r, e := s.AuthorityOptimize(t.Context(), pol)
			must(e)
			selected := map[string]OptimizeChange{}
			for _, v := range r.Changes {
				selected[v.SHA] = v
			}
			var ids []string
			for id := range moves {
				ids = append(ids, id)
			}
			slices.Sort(ids)
			hits := 0
			seen := 0
			for _, id := range ids {
				z := moves[id]
				if found[id] {
					hits++
				}
				if observed[id] {
					seen++
				}
				c := selected[id]
				t.Logf("actual migration old=%s new=%s bytes=%d observed=%t native-predecessor-in-shortlist=%t choices=%v planned-to=%s bases=%v status=%s", z.old.Path, z.new.Path, z.new.Bytes, observed[id], found[id], candidateSummary[id], c.To, c.Bases, c.Status)
			}
			for i, man := range mans {
				b, e := s.manifestBytes(man)
				must(e)
				if !bytes.Equal(b, bodies[i]) {
					t.Fatal("complete native historical byte identity", i)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual family=%s originalVersions=%d uniqueNodes=%d knownMoves=%d observed=%d predecessorHits=%d options=%d encodes=%d planned=%d current=%d applied=%d deepOK=true", x.Pair, len(mans), r.Nodes, len(moves), seen, hits, r.Options, r.Encodes, r.Planned.Bytes, r.Current.Bytes, r.Applied)
		})
	}
}
