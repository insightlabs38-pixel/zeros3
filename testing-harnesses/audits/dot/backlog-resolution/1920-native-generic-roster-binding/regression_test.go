package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeGenericPrice1920(t *testing.T) {
	dir := os.Getenv("ZS_DOT_GENERIC1902")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1902/data"
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 6; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("versions"))
			ok(s.KeepVersions("versions"))
			var objs []*authObj
			var bodies [][]byte
			all := &authMigrator{refs: map[[32]byte]int{}}
			for _, v := range []string{"8.19.0", "8.23.0", "8.24.0"} {
				b, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d-%s.bin", i, v)))
				ok(e)
				bodies = append(bodies, b)
				o, e := s.PutObject("versions", "source", b, "application/octet-stream", nil)
				ok(e)
				man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				ok(e)
				sha, e := decodeHexSHA256(man.ObjectSHA256)
				ok(e)
				objs = append(objs, &authObj{sha: sha, man: man, bucket: "versions", key: "source"})
				all.countChunks(man.Chunks)
			}
			for _, curr := range []bool{false, true} {
				mk := func(c *authPlanCache, eligible int) *authMigrator {
					p := AuthPolicy{MinSaving: .001, MinObject: 4096, MaxDepth: 2, MaxBases: 1, AllowDelta: true, Workers: 2, PriceCurrentStorage: curr, cache: c}.norm()
					dep := map[int]int{0: 0, 1: 0}
					if eligible >= 0 {
						dep[1-eligible] = p.MaxDepth
					}
					cl := make([]*authObj, 3)
					for j, o := range objs {
						x := *o
						cl[j] = &x
					}
					return &authMigrator{ctx: t.Context(), s: s, pol: p, order: cl, refs: maps.Clone(all.refs), phys: map[[32]byte]int64{}, depth: dep, done: []int{0, 1}, byKey: map[string][]int{"versions\x00source": {0, 1}}, sketch: map[int][]uint64{}, index: map[uint64][]int{}, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, wc: newAuthWinCache(authPlanWinCacheBytes), idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
				}
				run := func(c *authPlanCache, eligible int) (AuthPlan, int64) {
					m := mk(c, eligible)
					start := time.Now()
					ok(m.process(2, m.order[2]))
					if len(m.rep.Plans) != 1 {
						t.Fatal("plan count")
					}
					return m.rep.Plans[0], time.Since(start).Nanoseconds()
				}
				for _, eligible := range []int{0, 1} {
					c := newAuthPlanCache()
					initial, n0 := run(c, eligible)
					if c.delta[objs[2].sha] == nil {
						t.Logf("current=%t initial=%d no generic candidate", curr, eligible)
						continue
					}
					hits := c.reuseHits
					same, ns := run(c, eligible)
					if c.reuseHits <= hits {
						t.Fatal("unchanged eligible inputs did not reuse candidate")
					}
					hits = c.reuseHits
					if !reflect.DeepEqual(initial, same) {
						t.Fatal("unchanged plan", initial, same)
					}
					fresh, n2 := run(newAuthPlanCache(), 1-eligible)
					c.stale = false
					reuse, n1 := run(c, 1-eligible)
					if !reflect.DeepEqual(reuse, fresh) || c.reuseHits != hits {
						t.Fatal("changed roster must recompute exact fresh plan", reuse, fresh)
					}
					c.stale = true
					recomputed, n3 := run(c, 1-eligible)
					if !reflect.DeepEqual(fresh, recomputed) {
						t.Fatal("fresh and stale-disabled candidate differ", fresh, recomputed)
					}
					t.Logf("current=%t initial=%d form=%s/%s/%s/%s bytes=%d/%d/%d/%d bases=%v/%v/%v/%v depths=%d/%d/%d/%d exact_cached_vs_fresh=%t ns=%d/%d/%d/%d/%d", curr, eligible, initial.Form, reuse.Form, fresh.Form, recomputed.Form, initial.AddedBytes, reuse.AddedBytes, fresh.AddedBytes, recomputed.AddedBytes, initial.Bases, reuse.Bases, fresh.Bases, recomputed.Bases, initial.Depth, reuse.Depth, fresh.Depth, recomputed.Depth, reflect.DeepEqual(reuse, fresh), n0, ns, n1, n2, n3)
				}
			}
			for j, o := range objs {
				body, e := s.manifestBytes(o.man)
				ok(e)
				if !bytes.Equal(body, bodies[j]) {
					t.Fatal("source body mismatch")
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
