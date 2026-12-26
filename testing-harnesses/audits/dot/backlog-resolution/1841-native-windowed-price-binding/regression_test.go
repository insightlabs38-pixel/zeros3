package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeWindowPriceBinding1841(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("versions"))
	ok(s.KeepVersions("versions"))
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	corpus := os.Getenv("ZS_DOT_CORPUS1820")
	if corpus == "" {
		corpus = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3434/fixture"
	}
	unrelated, e := os.ReadFile(filepath.Join(corpus, "curl-8.24.0.tar.gz"))
	ok(e)
	size := (33 << 20) + 4096
	expand := func(p []byte) []byte {
		b := make([]byte, size)
		for off := 0; off < len(b); {
			off += copy(b[off:], p)
		}
		return b
	}
	a := expand(src)
	b := expand(unrelated)
	target := bytes.Clone(a)
	for i := 1024; i < len(target); i += 51413 {
		target[i] ^= 0xb3
	}
	var objs []*authObj
	refs := map[[32]byte]int{}
	for _, p := range [][]byte{b, a, target} {
		o, e := s.PutObject("versions", "body", p, "application/octet-stream", nil)
		ok(e)
		man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
		ok(e)
		sha, e := decodeHexSHA256(man.ObjectSHA256)
		ok(e)
		objs = append(objs, &authObj{sha: sha, man: man, bucket: "versions", key: "body"})
	}
	all := &authMigrator{refs: refs}
	for _, o := range objs {
		all.countChunks(o.man.Chunks)
	}
	for _, current := range []bool{false, true} {
		mk := func(c *authPlanCache, first bool) *authMigrator {
			p := AuthPolicy{MinSaving: 0.001, MinObject: 32768, MaxDepth: 2, AllowDelta: true, Workers: 2, PriceCurrentStorage: current, cache: c}.norm()
			depth := map[int]int{0: 0, 1: 0}
			if first {
				depth[1] = p.MaxDepth
			}
			return &authMigrator{ctx: t.Context(), s: s, pol: p, order: objs, refs: refs, phys: map[[32]byte]int64{}, depth: depth, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, byKey: map[string][]int{"versions\x00body": {0, 1}}, sketch: map[int][]uint64{}, index: map[uint64][]int{}, wc: newAuthWinCache(authPlanWinCacheBytes)}
		}
		run := func(m *authMigrator) (AuthPlan, int64) {
			t.Helper()
			// Candidate eligibility only; actual sketching, index build, encoding and
			// current physical price calculation all run through the native path.
			var plan AuthPlan
			st := time.Now()
			e := m.processWindowed(2, objs[2], AuthPlan{Form: "cdc", CDCBytes: m.unsharedBytes(objs[2])}, func(p AuthPlan) { plan = p })
			ok(e)
			return plan, time.Since(st).Nanoseconds()
		}
		c := newAuthPlanCache()
		p0, t0 := run(mk(c, true))
		price0 := c.winAdded[objs[2].sha]
		if price0 <= 0 {
			t.Fatal("first native price absent", p0)
		}
		c.stale = true // earlier proof refusal invalidates same cached planning history
		old, t1 := run(mk(c, false))
		fresh, t2 := run(mk(newAuthPlanCache(), false))
		t.Logf("current=%t initial=%d cached-stale=%d fresh=%d ns=%d/%d/%d forms=%s/%s/%s bases=%v/%v/%v reasons=%q/%q/%q", current, price0, old.AddedBytes, fresh.AddedBytes, t0, t1, t2, p0.Form, old.Form, fresh.Form, p0.Bases, old.Bases, fresh.Bases, p0.Reason, old.Reason, fresh.Reason)
		if old.AddedBytes != price0 {
			t.Fatal("did not observe scalar reuse", old, price0)
		}
		if fresh.AddedBytes <= 0 || fresh.AddedBytes == old.AddedBytes {
			t.Fatal("actual base change did not alter price", fresh, old)
		}
		if fresh.Form == "delta?" && (len(fresh.Bases) != 1 || fresh.Bases[0] != fmt.Sprintf("%x", objs[1].sha[:6])) {
			t.Fatal("unexpected newly eligible base", fresh)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
