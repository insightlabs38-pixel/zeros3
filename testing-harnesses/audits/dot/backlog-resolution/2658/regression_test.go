package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeNegativePair2658(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var source [][]byte
	must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(source) >= 40 {
			return filepath.SkipAll
		}
		if d.Type().IsRegular() && filepath.Ext(p) == ".go" {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(b) >= 32768 && len(b) <= 512<<10 {
				source = append(source, b)
			}
		}
		return nil
	}))
	if len(source) != 40 {
		t.Fatal(len(source))
	}
	// Keep the native cache admission floor intact: use a legitimately
	// available private tmpfs fixture, not an override of space checks.
	t.Setenv("ZEROS3_PLAN_CACHE", "8")
	dir, e := os.MkdirTemp("/tmp", "zs-negative-pair-")
	must(e)
	defer os.RemoveAll(dir)
	if !cacheSpare(dir, 8<<20) {
		t.Skip("insufficient space under incumbent cache admission floor")
	}
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	var mans []manifestV1
	for i, p := range source {
		en, e := s.PutObject("fixture", fmt.Sprintf("family/%d/source", i%4), p, "text/x-go", nil)
		must(e)
		m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
		must(e)
		mans = append(mans, m)
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, AllowRep: false, Candidates: 8, MinObject: 4096, MaxDepth: 2, MaxBases: 2, Workers: 2, Order: "newest", Bucket: "fixture"}, Profile: "mixed", Algorithm: "global", Discovery: "region", MaxEvals: 4096}
	var first OptimizeReport
	for i := 0; i < 3; i++ {
		rep, e := s.AuthorityOptimize(t.Context(), pol)
		must(e)
		if i == 0 {
			first = rep
		} else if !slices.EqualFunc(rep.Changes, first.Changes, func(a, b OptimizeChange) bool {
			return a.SHA == b.SHA && a.From == b.From && a.To == b.To && slices.Equal(a.Bases, b.Bases) && a.Depth == b.Depth
		}) {
			t.Fatal("warm native plan differs")
		}
		t.Logf("actual pass%d changes=%d options=%d encodes=%d reuse=%+v", i, len(rep.Changes), rep.Options, rep.Encodes, rep.Reuse)
	}
	pc := s.newPlanCache(pol.norm())
	if pc == nil {
		t.Fatal("cache absent")
	}
	var keys []string
	pc.mu.Lock()
	pc.loadSmall()
	for k := range pc.small {
		if len(k) == 65 && k[0] == 'P' {
			keys = append(keys, k)
		}
	}
	pc.mu.Unlock()
	ents, e := os.ReadDir(pc.dir)
	if os.IsNotExist(e) {
		t.Fatal("native cache not admitted at actual space floor", e)
	}
	must(e)
	for _, f := range ents {
		n := f.Name()
		if len(n) == 65 && n[0] == 'P' {
			keys = append(keys, n)
		}
	}
	slices.Sort(keys)
	keys = slices.Compact(keys)
	empty, other := 0, 0
	for _, n := range keys {
		k, e := decodeHexSHA256(n[1:])
		must(e)
		b := pc.get('P', k)
		if bytes.Equal(b, []byte{0}) {
			empty++
		} else if b != nil {
			other++
		}
	}
	t.Logf("actual native P entries empty exact completed verdict=%d other=%d total=%d", empty, other, len(keys))
	for i, m := range mans {
		b, e := s.manifestBytes(m)
		must(e)
		if !bytes.Equal(b, source[i]) {
			t.Fatal("actual original", i)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
