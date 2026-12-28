package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogSelectedIndexLifetime2657(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	markers := []string{"func (s *Store) rgBuild(", "func (s *Store) AuthorityOptimize(", "func (s *Store) FileTreeCreate("}
	var mans []manifestV1
	var bodies [][]byte
	for _, owner := range []int{207, 215, 223, 231, 235} {
		raw, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", owner))
		must(e)
		for i, m := range markers {
			at := bytes.Index(raw, []byte(m))
			if at < 0 || at+1<<20 > len(raw) {
				t.Fatal(m, owner)
			}
			v := bytes.Clone(raw[at : at+(1<<20)])
			en, e := s.PutObject("fixture", fmt.Sprintf("family/%02d/source", i), v, "", nil)
			must(e)
			man, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
			must(e)
			mans = append(mans, man)
			bodies = append(bodies, v)
		}
	}
	must(s.Close())
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, AllowRep: true, Candidates: 6, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 4096, noPlanCache: true}.norm()
	var chosen []int32
	var recordOracle map[[32]byte][32]byte
	for arm := 0; arm < 2; arm++ {
		dir := filepath.Join(t.TempDir(), "clone")
		cmd := exec.Command("cp", "-a", root, dir)
		o, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(o))
		}
		s, e = OpenStore(dir)
		must(e)
		g, e := s.rgBuild(t.Context(), pol)
		must(e)
		must(g.generate(t.Context()))
		g.markSurvivors()
		g.partition()
		ev, _ := g.solve(pol.Algorithm, pol.ReadWeight)
		g.settleFamilies()
		if g.xidx == nil {
			t.Fatal("native index cache absent")
		}
		if arm == 0 {
			chosen = slices.Clone(ev.sel)
		} else if !slices.Equal(chosen, ev.sel) {
			t.Fatal("native plan differs")
		}
		need := map[[32]byte]bool{}
		var rep OptimizeReport
		for i, nd := range g.nodes {
			v := int32(i)
			if ev.sel[v] == nd.curOpt || ev.req[v] == 0 && !nd.live {
				continue
			}
			o := ev.opt(v)
			rep.Changes = append(rep.Changes, OptimizeChange{SHA: hex.EncodeToString(nd.sha[:]), From: nd.opts[nd.curOpt].label, To: o.label})
			if o.kind == rgDelta {
				for _, b := range o.bases {
					need[g.nodes[b].sha] = true
				}
				for _, b := range o.enc {
					need[g.nodes[b].sha] = true
				}
			}
		}
		c := g.xidx
		c.mu.Lock()
		before := c.used
		entries := len(c.order)
		needed := 0
		retained := int64(0)
		for _, k := range c.order {
			if need[k] {
				needed++
				retained += c.m[k].cost
			}
		}
		c.mu.Unlock()
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		if arm == 1 {
			g.retainSelectedIndexes(ev)
			if c.used != retained || len(c.order) != needed {
				t.Fatal("exact retained charge", c.used, retained, len(c.order), needed)
			}
		}
		runtime.GC()
		runtime.ReadMemStats(&b)
		after := c.used
		gets := c.gets.Load()
		at := time.Now()
		must(g.apply(t.Context(), ev, &rep))
		elapsed := time.Since(at)
		gets = c.gets.Load() - gets
		for _, k := range c.order {
			if !need[k] {
				t.Fatal("unused planning index retained after native apply")
			}
		}
		if rep.Applied != 11 || rep.Failed != 0 {
			t.Fatal("actual stock native outcome differed", rep.Applied, rep.Failed)
		}
		current := map[[32]byte][32]byte{}
		ids, e := s.authFiles()
		must(e)
		for _, id := range ids {
			r, e := s.authLoad(id)
			must(e)
			v, e := r.marshal()
			must(e)
			current[id] = sha256.Sum256(v)
		}
		if arm == 0 {
			recordOracle = current
		} else {
			if len(recordOracle) != len(current) {
				t.Fatal("record count")
			}
			for k, v := range recordOracle {
				if current[k] != v {
					t.Fatal("exact record changed", k)
				}
			}
		}
		for i, m := range mans {
			v, e := s.manifestBytes(m)
			must(e)
			if !bytes.Equal(v, bodies[i]) {
				t.Fatal("source body differs", i)
			}
		}
		vr, e := s.Verify(true)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		t.Logf("arm=%d native planned=%d applied=%d retired=%d cache entries=%d charged=%d selected entries=%d selected charge=%d after=%d live heap before/after=%d/%d native apply gets=%d elapsed=%s", arm, len(rep.Changes), rep.Applied, rep.Retired, entries, before, needed, retained, after, a.HeapAlloc, b.HeapAlloc, gets, elapsed)
		g.close()
		must(s.Close())
	}
}
