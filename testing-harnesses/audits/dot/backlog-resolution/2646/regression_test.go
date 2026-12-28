package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
)

func TestBacklogEquivalentPinOutcome2646(t *testing.T) {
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
				if after == nil || after.Gen != before.Gen || rep.Retired != 0 {
					t.Fatal("pinned base changed", rep, after)
				}
			} else {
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
