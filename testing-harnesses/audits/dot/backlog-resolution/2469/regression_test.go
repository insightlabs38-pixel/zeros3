package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogActualFinalApplyIndexes2469(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	versions := []int{191, 195, 199, 203, 207, 211}
	var raw [][]byte
	for _, v := range versions {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		must(e)
		raw = append(raw, b)
		t.Logf("actual DF%d sha=%x", v, sha256.Sum256(b))
	}
	for _, width := range []int{1 << 20, 3 << 20} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var gold []string
			for _, disable := range []bool{false, true} {
				s, e := OpenStore(t.TempDir())
				must(e)
				must(s.CreateBucket("source"))
				must(s.KeepVersions("source"))
				var mans []manifestV1
				var bodies [][]byte
				for _, b := range raw {
					for family := 0; family < 3; family++ {
						at := family * (2 << 20)
						p := b[at : at+width]
						en, e := s.PutObject("source", fmt.Sprintf("history/%d", family), p, "application/octet-stream", nil)
						must(e)
						m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
						must(e)
						mans = append(mans, m)
						bodies = append(bodies, p)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Candidates: 4, MinObject: 4096, MaxDepth: 3, MaxBases: 2, Workers: 2, Order: "oldest", Apply: true}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 32768, noPlanCache: true}.norm()
				g, e := s.rgBuild(t.Context(), pol)
				must(e)
				start := time.Now()
				must(g.generate(t.Context()))
				generationWall := time.Since(start)
				g.markSurvivors()
				g.partition()
				cdc := g.currentSel()
				for i, n := range g.nodes {
					for j, o := range n.opts {
						if o.kind == rgCDC {
							cdc[i] = int32(j)
						}
					}
				}
				ec := newRGEval(g, cdc)
				for i, n := range g.nodes {
					if n.live {
						n.cdcRead = ec.readCost(int32(i))
						n.cdcWhole = g.wholeCost(ec, int32(i))
					}
				}
				ev, _ := g.solve("global", g.pol.ReadWeight)
				for _, p := range g.parts {
					if !ev.feasibleAll(p) {
						t.Fatal("native infeasible")
					}
				}
				var selection []string
				var total, delta, retained, union, multi, window int
				var rep OptimizeReport
				for i, n := range g.nodes {
					v := int32(i)
					if ev.sel[i] == n.curOpt || ev.req[i] == 0 && !n.live {
						continue
					}
					o := ev.opt(v)
					total++
					if o.kind == rgDelta {
						delta++
						if o.prog != nil {
							retained++
						}
						if o.union {
							union++
						}
						if len(o.bases) > 1 {
							multi++
						}
						if o.win {
							window++
						}
					}
					var line []string
					for _, b := range o.bases {
						line = append(line, fmt.Sprintf("%x", g.nodes[b].sha))
					}
					selection = append(selection, fmt.Sprintf("%x:%s:%d:%s", n.sha, o.label, ev.depth(v), strings.Join(line, ",")))
					rep.Changes = append(rep.Changes, OptimizeChange{SHA: fmt.Sprintf("%x", n.sha), To: o.label})
				}
				slices.Sort(selection)
				if gold == nil {
					gold = selection
				} else if !slices.Equal(gold, selection) {
					t.Fatal("same native selected forms diverged")
				}
				if delta == 0 {
					t.Fatal("actual delta selection missing")
				}
				var get0, h0, m0 int64
				if g.xidx != nil {
					get0 = g.xidx.gets.Load()
				}
				if g.wc != nil {
					h0 = g.wc.hits.Load()
					m0 = g.wc.misses.Load()
				}
				ph, pm := rgProgHits.Load(), rgProgMisses.Load()
				g.pol.noProgReuse = disable
				start = time.Now()
				must(g.apply(t.Context(), ev, &rep))
				elapsed := time.Since(start)
				var get1, h1, m1 int64
				if g.xidx != nil {
					get1 = g.xidx.gets.Load()
				}
				if g.wc != nil {
					h1 = g.wc.hits.Load()
					m1 = g.wc.misses.Load()
				}
				t.Logf("width=%d disableRetainedPrograms=%v changed=%d delta=%d retainedProgram=%d union=%d multibase=%d window=%d published=%d failed=%d actualFinalIndexGets=%d sourceHits=%d sourceMisses=%d programHits=%d programMisses=%d generationWall=%s applyWall=%s", width, disable, total, delta, retained, union, multi, window, rep.Applied, rep.Failed, get1-get0, h1-h0, m1-m0, rgProgHits.Load()-ph, rgProgMisses.Load()-pm, generationWall, elapsed)
				if rep.Failed != 0 || rep.Applied == 0 {
					t.Fatal("native apply", rep.Failed, rep.Applied)
				}
				g.close()
				for i, m := range mans {
					p, e := s.manifestBytes(m)
					must(e)
					if !bytes.Equal(p, bodies[i]) {
						t.Fatal("exact old body")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(s.Close())
			}
		})
	}
}
