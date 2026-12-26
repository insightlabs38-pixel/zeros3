package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeStaleNumericGeneric1949(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZS_DOT_NUMCORE1858")
	if dir == "" {
		dir = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	}
	for _, name := range []string{"bert.safetensors", "t5.safetensors", "deepseek-v3-797.safetensors"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			if name == "deepseek-v3-797.safetensors" {
				path = "/tmp/zs-resume/studies/1872/data/deepseek-v3-797.safetensors"
			}
			target, e := os.ReadFile(path)
			ok(e)
			lay, e := authZN7Layout(bytes.NewReader(target), int64(len(target)))
			ok(e)
			near, far := bytes.Clone(target), bytes.Clone(target)
			for _, x := range lay.T {
				if !x.DT.IsFloat() {
					continue
				}
				w := int64(x.DT.Width())
				// Near is a sparse exact byte edit; far preserves shape but clears low mantissa bits.
				for i := x.Off; i < x.Off+x.Len; i += w {
					if (i-x.Off)%4096 == 0 {
						near[i] ^= 1
					}
					far[i] &= 0xf0
				}
			}
			if bytes.Equal(near, target) || bytes.Equal(far, target) || bytes.Equal(near, far) {
				t.Fatal("fixture indistinct")
			}
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("versions"))
			ok(s.KeepVersions("versions"))
			var objs []*authObj
			refs := map[[32]byte]int{}
			for _, b := range [][]byte{near, far, target} {
				o, e := s.PutObject("versions", "model", b, "application/octet-stream", nil)
				ok(e)
				man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				ok(e)
				sha, e := decodeHexSHA256(man.ObjectSHA256)
				ok(e)
				objs = append(objs, &authObj{sha: sha, man: man, bucket: "versions", key: "model"})
			}
			all := &authMigrator{refs: refs}
			for _, o := range objs {
				all.countChunks(o.man.Chunks)
			}
			makeM := func(c *authPlanCache, nearEligible, generic bool) *authMigrator {
				p := AuthPolicy{MinSaving: 0.001, MinObject: 4096, MaxDepth: 2, MaxBases: 1, AllowDelta: true, Workers: 2, NoZN7: generic, cache: c}.norm()
				depth := map[int]int{0: 0, 1: 0}
				if nearEligible {
					depth[1] = p.MaxDepth
				} else {
					depth[0] = p.MaxDepth
				}
				cl := make([]*authObj, len(objs))
				for j, o := range objs {
					x := *o
					cl[j] = &x
				}
				return &authMigrator{ctx: t.Context(), s: s, pol: p, order: cl, refs: maps.Clone(refs), phys: map[[32]byte]int64{}, depth: depth, done: []int{0, 1}, byKey: map[string][]int{"versions\x00model": {0, 1}}, sketch: map[int][]uint64{}, index: map[uint64][]int{}, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, wc: newAuthWinCache(authPlanWinCacheBytes), idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
			}
			generic := func(c *authPlanCache, nearEligible bool) AuthPlan {
				m := makeM(c, nearEligible, true)
				ok(m.process(2, m.order[2]))
				if len(m.rep.Plans) != 1 {
					t.Fatal("generic plan count")
				}
				return m.rep.Plans[0]
			}
			numeric := func(c *authPlanCache) (AuthPlan, bool) {
				m := makeM(c, false, false)
				var p AuthPlan
				h, e := m.tryZN7(2, m.order[2], AuthPlan{Form: "cdc", CDCBytes: m.unsharedBytes(m.order[2])}, func(a AuthPlan) { p = a })
				ok(e)
				return p, h
			}
			old := newAuthPlanCache()
			initial := generic(old, true)
			initialHint := old.deltaAdd[objs[2].sha]
			freshG := newAuthPlanCache()
			g := generic(freshG, false)
			freshHint := freshG.deltaAdd[objs[2].sha]
			freshN := newAuthPlanCache()
			np, nh := numeric(freshN)
			if old.delta[objs[2].sha] == nil || initialHint <= 0 || freshHint != g.AddedBytes || g.Form != "delta?" || !nh {
				t.Fatal("actual comparison fixture", initial, g, np)
			}
			// Non-stale prior near state still skips expensive generic comparison;
			// this also populates the previous numeric scalar using real input.
			m0 := makeM(old, true, false)
			_, e = m0.tryZN7(2, m0.order[2], AuthPlan{Form: "cdc", CDCBytes: m0.unsharedBytes(m0.order[2])}, func(AuthPlan) {})
			ok(e)
			if m0.idx.gets.Load() != 0 {
				t.Fatal("nonstale hint triggered new generic search")
			}
			old.stale = true
			m := makeM(old, false, false)
			ok(m.process(2, m.order[2]))
			if len(m.rep.Plans) != 1 {
				t.Fatal("actual stale plan count")
			}
			plan := m.rep.Plans[0]
			want := g
			if np.AddedBytes < g.AddedBytes {
				want = np
			}
			if plan.AddedBytes != want.AddedBytes || plan.Form != want.Form || plan.Depth != want.Depth || !slices.Equal(plan.Bases, want.Bases) {
				t.Fatal("current best alternative", plan, want)
			}
			if m.idx.gets.Load() != 1 {
				t.Fatalf("generic candidate should be built once, actual %d", m.idx.gets.Load())
			}
			t.Logf("body=%s prior=%d fresh_generic=%d fresh_numeric=%d selected=%d reason=%s fresh_generic_index_gets=%d", name, initialHint, g.AddedBytes, np.AddedBytes, plan.AddedBytes, plan.Reason, m.idx.gets.Load())

			for j, o := range objs {
				body, e := s.manifestBytes(o.man)
				ok(e)
				if !bytes.Equal(body, [][]byte{near, far, target}[j]) {
					t.Fatal("source body changed")
				}
			}

			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
