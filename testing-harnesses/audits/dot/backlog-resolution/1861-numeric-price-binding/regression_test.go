package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeNumericPriceBinding1861(t *testing.T) {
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
	for _, name := range []string{"bert.safetensors", "llama.safetensors", "t5.safetensors"} {
		t.Run(name, func(t *testing.T) {
			target, e := os.ReadFile(filepath.Join(dir, name))
			ok(e)
			lay, e := authZN7Layout(bytes.NewReader(target), int64(len(target)))
			ok(e)
			near, far := bytes.Clone(target), bytes.Clone(target)
			for _, x := range lay.T {
				if !x.DT.IsFloat() {
					continue
				}
				w := int64(x.DT.Width())
				for i := x.Off; i < x.Off+x.Len; i += w {
					near[i] &= 0xf0
				}
				// A deliberate shape-preserving permutation of existing finite float
				// words. It is a negative control, not another trained model.
				for i := int64(0); i < x.Len; i += w {
					copy(far[x.Off+i:x.Off+i+w], target[x.Off+x.Len-i-w:x.Off+x.Len-i])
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
			makeM := func(c *authPlanCache, initial bool) *authMigrator {
				p := AuthPolicy{MinSaving: 0.001, MinObject: 4096, MaxDepth: 2, MaxBases: 1, AllowDelta: true, Workers: 2, cache: c}.norm()
				depth := map[int]int{0: 0, 1: 0}
				if initial {
					depth[1] = p.MaxDepth
				}
				return &authMigrator{ctx: t.Context(), s: s, pol: p, order: objs, refs: maps.Clone(refs), phys: map[[32]byte]int64{}, depth: depth, done: []int{0, 1}, byKey: map[string][]int{"versions\x00model": {0, 1}}, sketch: map[int][]uint64{}, index: map[uint64][]int{}}
			}
			run := func(m *authMigrator) (AuthPlan, bool, int64) {
				var p AuthPlan
				start := time.Now()
				handled, e := m.tryZN7(2, objs[2], AuthPlan{Form: "cdc", CDCBytes: m.unsharedBytes(objs[2])}, func(a AuthPlan) { p = a })
				ok(e)
				return p, handled, time.Since(start).Nanoseconds()
			}
			c := newAuthPlanCache()
			initial, h0, ns0 := run(makeM(c, true))
			p0 := c.znAdded[objs[2].sha]
			if p0 <= 0 {
				t.Fatal("no first native price")
			}
			// A prior plan admission refusal changes eligible base depth, exactly
			// the documented stale-cache transition. No actual production mutation.
			c.stale = true
			old, h1, ns1 := run(makeM(c, false))
			freshC := newAuthPlanCache()
			fresh, h2, ns2 := run(makeM(freshC, false))
			p2 := freshC.znAdded[objs[2].sha]
			t.Logf("body=%s initial=%d staleScalar=%d freshScalar=%d handled=%t/%t/%t plans=%+v/%+v/%+v ns=%d/%d/%d", name, p0, c.znAdded[objs[2].sha], p2, h0, h1, h2, initial, old, fresh, ns0, ns1, ns2)
			if p2 <= 0 || p2 == p0 {
				t.Fatal("different eligible base did not alter native unbound price")
			}
			if c.znAdded[objs[2].sha] != p0 {
				t.Fatal("stock stale scalar was not retained")
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
