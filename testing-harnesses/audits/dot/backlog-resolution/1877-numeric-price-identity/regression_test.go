package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeNumericPriceBinding1877(t *testing.T) {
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
			freshC := newAuthPlanCache()
			fresh, h2, ns2 := run(makeM(freshC, false))
			freshPrice := freshC.znAdded[objs[2].sha]
			if freshPrice <= 0 {
				t.Fatal("no fresh native price")
			}
			for _, stale := range []bool{false, true} {
				c := newAuthPlanCache()
				initial, h0, ns0 := run(makeM(c, true))
				p0 := c.znAdded[objs[2].sha]
				key0 := c.znPriceKeys[objs[2].sha]
				if p0 <= 0 || p0 == freshPrice {
					t.Fatal("base price fixture", p0, freshPrice)
				}
				again, ha, _ := run(makeM(c, true))
				if ha != h0 || again.AddedBytes != initial.AddedBytes || c.znPriceKeys[objs[2].sha] != key0 {
					t.Fatal("unchanged input price")
				}
				c.stale = stale
				got, h1, ns1 := run(makeM(c, false))
				if h1 != h2 || got.AddedBytes != fresh.AddedBytes || got.Form != fresh.Form || !slices.Equal(got.Bases, fresh.Bases) || c.znAdded[objs[2].sha] != freshPrice || c.znPriceKeys[objs[2].sha] != freshC.znPriceKeys[objs[2].sha] || key0 == c.znPriceKeys[objs[2].sha] {
					t.Fatal("selected numeric price/input binding", got, fresh)
				}
				t.Logf("body=%s stale=%t initial=%d recomputed=%d fresh=%d handled=%t/%t/%t ns=%d/%d/%d", name, stale, p0, c.znAdded[objs[2].sha], freshPrice, h0, h1, h2, ns0, ns1, ns2)
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
