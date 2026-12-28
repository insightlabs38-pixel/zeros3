package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestBacklogFailedSharedTarget2667(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, preload := range []bool{false, true} {
		t.Run(fmt.Sprint(preload), func(t *testing.T) {
			t.Setenv("ZEROS3_PLAN_CACHE", "8")
			root, e := os.MkdirTemp("", "zs-shared-target-")
			must(e)
			defer os.RemoveAll(root)
			if !cacheSpare(root, 16<<20) {
				t.Skip("native cache space admission floor not met")
			}
			raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
			must(e)
			s, e := OpenStore(root)
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			var shas [][32]byte
			var bodies [][]byte
			for i := 0; i < 4; i++ {
				p := bytes.Clone(raw[:256<<10])
				for j := i * 257; j < len(p); j += 8192 {
					p[j] ^= byte(i + 1)
				}
				_, e := s.PutObject("fixture", fmt.Sprintf("source-%d", i), p, "", nil)
				must(e)
				shas = append(shas, sha256.Sum256(p))
				bodies = append(bodies, p)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Candidates: 4, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 4096}.norm()
			build := func(p OptimizePolicy) (*rgGraph, *authMigrator, int32, rgCandSet) {
				g, e := s.rgBuild(t.Context(), p)
				must(e)
				g.wc = newAuthWinCache(g.planSourceBudget())
				g.xidx = &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
				m := &authMigrator{ctx: t.Context(), s: s, pol: p.AuthPolicy, wc: g.wc, idx: g.xidx, refs: map[[32]byte]int{}, phys: map[[32]byte]int64{}}
				v, ok := g.idx[shas[3]]
				if !ok {
					t.Fatal("target")
				}
				var cs rgCandSet
				for _, h := range shas[:3] {
					b, ok := g.idx[h]
					if !ok {
						t.Fatal("base")
					}
					cs.singles = append(cs.singles, b)
				}
				return g, m, v, cs
			}
			optionKeys := func(g *rgGraph, v int32, cs rgCandSet) [][32]byte {
				nd := g.nodes[v]
				var keys [][32]byte
				for _, u := range cs.singles {
					b := g.nodes[u]
					keys = append(keys, g.pc.key('P', []byte{'m'}, rgSizeKey(nd.sha, nd.size), rgSizeKey(b.sha, b.size)))
				}
				return keys
			}
			if preload {
				prime, pm, pv, pcs := build(pol)
				pcs.singles = pcs.singles[:1]
				must(prime.memOptsPar(t.Context(), pm, pv, pcs, newPackCompressor()))
				prime.pc.flushSmall()
				if len(prime.nodes[pv].opts) <= 1 {
					t.Fatal("actual positive cached control absent")
				}
				prime.close()
			}
			g, m, v, cs := build(pol)
			if g.pc == nil {
				t.Fatal("native plan cache absent")
			}
			orig := g.nodes[v].obj.man
			bad := orig
			bad.Chunks = slices.Clone(orig.Chunks)
			if len(bad.Chunks) == 0 {
				t.Fatal("native target chunks")
			}
			absent := sha256.Sum256([]byte("private unavailable test chunk"))
			bad.Chunks[0].SHA256 = fmt.Sprintf("%x", absent)
			g.nodes[v].obj.man = bad
			if _, _, err := m.load(bad); err == nil {
				t.Fatal("controlled native read did not fail")
			}
			must(g.memOptsPar(t.Context(), m, v, cs, newPackCompressor()))
			g.nodes[v].obj.man = orig
			g.pc.flushSmall()
			keys := optionKeys(g, v, cs)
			empty := 0
			for _, k := range keys {
				if d := g.pc.get('P', k); bytes.Equal(d, []byte{0}) {
					empty++
				}
			}
			t.Logf("actual failed native target: missed candidates=%d gap=%d empty persisted verdicts=%d writes=%d", len(keys), m.gaps, empty, g.pc.st.Written)
			g.close()
			run := func(p OptimizePolicy) ([]string, int) {
				gg, mm, vv, cc := build(p)
				defer gg.close()
				must(gg.memOptsPar(t.Context(), mm, vv, cc, newPackCompressor()))
				var sums []string
				for _, o := range gg.nodes[vv].opts {
					if o.kind == rgDelta {
						sums = append(sums, fmt.Sprintf("%x", o.sum))
					}
				}
				slices.Sort(sums)
				var hits int
				if gg.pc != nil {
					hits = gg.pc.st.OptionHits
				}
				return sums, hits
			}
			healthy := pol
			healthy.noPlanCache = true
			want, _ := run(healthy)
			got, hits := run(pol)
			t.Logf("actual healthy cache-disabled options=%d warm options=%d hits=%d equal=%t", len(want), len(got), hits, slices.Equal(want, got))
			expectHits := 0
			if preload {
				expectHits = 1
			}
			if empty != 0 || m.gaps != 1 || len(want) != 3 || !slices.Equal(want, got) || hits != expectHits {
				t.Fatal("false negative survived or existing hit lost", empty, m.gaps, len(want), len(got), hits, expectHits)
			}
			for i, p := range bodies {
				_, got, e := s.GetObject("fixture", fmt.Sprintf("source-%d", i))
				must(e)
				if !bytes.Equal(got, p) {
					t.Fatal("actual body", i)
				}
			}
			q, e := s.Verify(true)
			must(e)
			if !q.OK() {
				t.Fatal(q.Issues)
			}
		})
	}
}
