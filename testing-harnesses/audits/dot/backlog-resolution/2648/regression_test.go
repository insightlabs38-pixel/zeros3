package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
)

func TestBacklogEquivalentPinOutcome2648(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, dependent := range []bool{false, true} {
		t.Run(fmt.Sprint(dependent), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			var mans []manifestV1
			var bodies [][]byte
			for i := 0; i < 8; i++ {
				p := bytes.Clone(raw[:512<<10])
				for j := i * 73; j < len(p); j += 16384 {
					p[j] ^= byte(i + 1)
				}
				en, e := s.PutObject("fixture", fmt.Sprintf("item-%02d", i), p, "application/octet-stream", nil)
				must(e)
				m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
				must(e)
				mans = append(mans, m)
				bodies = append(bodies, p)
			}
			var target [32]byte
			if dependent {
				_, e = s.AuthorityMigrate(AuthPolicy{Bucket: "fixture", Apply: true, AllowDelta: true, MinSaving: .001, MinObject: 32768, MaxDepth: 1, MaxBases: 1, Candidates: 8, Workers: 2, Order: "oldest"})
				must(e)
				for _, body := range bodies {
					r, e := s.authLoad(sha256.Sum256(body))
					must(e)
					if r != nil && r.Form == authFormDelta && len(r.Bases) == 1 {
						target = r.Bases[0].SHA
						break
					}
				}
				if target == ([32]byte{}) {
					t.Fatal("actual no delta base")
				}
			} else {
				target = sha256.Sum256(bodies[0])
				must(s.authEnsurePin(&authObj{sha: target, man: mans[0]}))
			}
			before, e := s.authLoad(target)
			must(e)
			if before == nil || before.Form != authFormPin {
				t.Fatal("actual target pin")
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Candidates: 4, MinObject: 4096, MaxDepth: 2, MaxBases: 1, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 4096}.norm()
			g, e := s.rgBuild(t.Context(), pol)
			must(e)
			defer g.close()
			must(g.generate(t.Context()))
			g.markSurvivors()
			g.partition()
			v, ok := g.idx[target]
			if !ok {
				t.Fatal("native target missing")
			}
			nd := g.nodes[v]
			sel := g.currentSel()
			next := int32(-1)
			for i, o := range nd.opts {
				if o.kind == rgCDC {
					next = int32(i)
					break
				}
			}
			if next < 0 || next == nd.curOpt {
				t.Fatal("distinct actual CDC alternative")
			}
			sel[v] = next
			ev := newRGEval(g, sel)
			if !ev.feasible(v) {
				t.Fatal("not a feasible actual equivalent choice")
			}
			rep := OptimizeReport{Changes: []OptimizeChange{{SHA: hex.EncodeToString(target[:]), From: nd.opts[nd.curOpt].label, To: nd.opts[next].label}}}
			must(g.apply(t.Context(), ev, &rep))
			after, e := s.authLoad(target)
			must(e)
			if rep.Applied != 0 || rep.Failed != 0 || len(rep.Changes) != 1 || rep.Changes[0].Status != "done" {
				t.Fatal("actual receipt", rep)
			}
			if dependent {
				if rep.Unchanged != 1 || rep.Changes[0].Outcome != "retained-pin" {
					t.Fatal("unchanged pin outcome", rep)
				}
				if after == nil || after.Gen != before.Gen || rep.Retired != 0 {
					t.Fatal("pinned base changed", rep, after)
				}
			} else {
				if rep.Unchanged != 0 || rep.Changes[0].Outcome != "retired" {
					t.Fatal("retirement outcome", rep)
				}
				if after != nil || rep.Retired != 1 {
					t.Fatal("unreferenced pin not retired", rep, after)
				}
			}
			for i, m := range mans {
				b, e := s.manifestBytes(m)
				must(e)
				if !bytes.Equal(b, bodies[i]) {
					t.Fatal("native body", i)
				}
			}
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
			t.Logf("actual force-selected existing CDC alternative dependent=%t before gen=%d after=%v plan changes=%d applied=%d retired=%d status=%s", dependent, before.Gen, after != nil, len(rep.Changes), rep.Applied, rep.Retired, rep.Changes[0].Status)
		})
	}
}

func TestBacklogOptimizerOutcome2648(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, profile := range []string{"mixed", "archive"} {
		t.Run(profile, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			must(s.KeepVersions("fixture"))
			markers := []string{"func (s *Store) rgBuild(", "func (g *rgGraph) generate(", "func (s *Store) AuthorityOptimize("}
			var mans []manifestV1
			var bodies [][]byte
			for _, owner := range []int{215, 219, 223, 227, 231, 235} {
				raw, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", owner))
				must(e)
				for i, m := range markers {
					at := bytes.Index(raw, []byte(m))
					if at < 0 {
						t.Fatal(m)
					}
					v := bytes.Clone(raw[at : at+192<<10])
					en, e := s.PutObject("fixture", fmt.Sprintf("family/%02d/source", i), v, "application/octet-stream", nil)
					must(e)
					man, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
					must(e)
					mans = append(mans, man)
					bodies = append(bodies, v)
				}
			}
			shaSet := map[[32]byte]bool{}
			for _, m := range mans {
				h, e := decodeHexSHA256(m.ObjectSHA256)
				must(e)
				shaSet[h] = true
			}
			type identity struct {
				Form   byte
				Gen    uint64
				Exists bool
			}
			snapshot := func() map[[32]byte]identity {
				out := map[[32]byte]identity{}
				for h := range shaSet {
					r, e := s.authLoad(h)
					must(e)
					if r != nil {
						out[h] = identity{byte(r.Form), r.Gen, true}
					}
				}
				return out
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Candidates: 6, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: profile, Algorithm: "global", Discovery: "region", MaxEvals: 4096}
			dry := pol
			dry.Apply = false
			proposal, e := s.AuthorityOptimize(t.Context(), dry)
			must(e)
			for _, ch := range proposal.Changes {
				if ch.Outcome != "" {
					t.Fatal("dry run outcome", ch)
				}
			}
			for i := 0; i < 4; i++ {
				before := snapshot()
				rep, e := s.AuthorityOptimize(t.Context(), pol)
				must(e)
				after := snapshot()
				same, changed, done, unpublished := 0, 0, 0, 0
				statuses := map[string]int{}
				for _, ch := range rep.Changes {
					h, e := decodeHexSHA256(ch.SHA)
					must(e)
					statuses[ch.Status]++
					if ch.Status == "done" && ch.Outcome != "published" {
						t.Fatal("unexpected ordinary outcome", ch)
					}
					a, b := before[h], after[h]
					if a == b {
						same++
						if ch.Status == "done" {
							unpublished++
						}
					} else {
						changed++
					}
					if ch.Status == "done" {
						done++
					}
					t.Logf("profile=%s slice=%d change=%s %s→%s status=%q before=%+v after=%+v known_body=%t", profile, i, ch.SHA[:12], ch.From, ch.To, ch.Status, a, b, shaSet[h])
				}
				if rep.Unchanged != 0 {
					t.Fatal("ordinary unchanged", rep)
				}
				t.Logf("actual profile=%s slice=%d plan changes=%d applied=%d retired=%d failed=%d waiting=%d done=%d same record=%d changed record=%d done unchanged=%d statuses=%v", profile, i, len(rep.Changes), rep.Applied, rep.Retired, rep.Failed, rep.Waiting, done, same, changed, unpublished, statuses)
			}
			for i, m := range mans {
				p, e := s.manifestBytes(m)
				must(e)
				if !bytes.Equal(p, bodies[i]) {
					t.Fatal("historical body", i)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
