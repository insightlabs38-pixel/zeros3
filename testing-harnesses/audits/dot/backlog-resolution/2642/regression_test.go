package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestBacklogOptimizerOutcome2642(t *testing.T) {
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
