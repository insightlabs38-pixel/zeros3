package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type dir951 struct {
	prefix string
	newest time.Time
	bytes  int64
	bodies map[[32]byte]bool
}

func TestBacklogSibling951(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_951_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const dirs = 24
	const rows = 32
	distinct := os.Getenv("ZEROS3_951_DISTINCT") != ""
	key := func(d, j int) string { return fmt.Sprintf("release/step-%03d/obj-%04d", d, j) }
	body := func(d, j, ep int) []byte {
		id := (d*rows + j + ep*17) % 128
		if distinct {
			id = (d*rows + j + ep*17) % 896
		}
		off := id * 16381
		start := (id % 4) * 131071
		v := make([]byte, 0, 160<<10)
		v = append(v, raw[start:start+(128<<10)]...)
		return append(v, raw[off:off+(32<<10)]...)
	}
	put := func(k string, b []byte) {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	for d := 0; d < dirs; d++ {
		for j := 0; j < rows; j++ {
			put(key(d, j), body(d, j, 0))
		}
	}
	for d := 0; d < 3; d++ {
		for j := 0; j < rows; j++ {
			controlDir := d + 7
			if distinct {
				controlDir = d + 24
			}
			put(fmt.Sprintf("control/other-%03d/obj-%04d", d, j), body(controlDir, j, 0))
		}
	}
	// Change older directories so selection is demonstrably based on current
	// verified timestamps rather than numeric path order.
	for _, d := range []int{1, 7, 11} {
		for j := 0; j < rows; j += 5 {
			put(key(d, j), body(d, j, 1))
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for d := 0; d < dirs; d++ {
		j := d % rows
		ep := 0
		if (d == 1 || d == 7 || d == 11) && j%5 == 0 {
			ep = 1
		}
		ent, m, e := s.headServed("b", key(d, j))
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || sha256.Sum256(got) != sha256.Sum256(body(d, j, ep)) {
			t.Fatal("source body", d, e)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	start := time.Now()
	p, e := project945(s)
	if e != nil {
		t.Fatal(e)
	}
	cat := map[string]*dir951{}
	e = s.eachLiveManifest(nil, func(lm liveMan) error {
		if lm.bucket != "b" || lm.man.TotalLength < 1 {
			return nil
		}
		prefix := lm.key[:strings.LastIndexByte(lm.key, '/')+1]
		if !strings.HasPrefix(prefix, "release/step-") || len(prefix) != len("release/step-000/") {
			return nil
		}
		m := cat[prefix]
		if m == nil {
			m = &dir951{prefix: prefix, bodies: map[[32]byte]bool{}}
			cat[prefix] = m
		}
		sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil {
			return e
		}
		m.bodies[sha] = true
		m.bytes += lm.man.TotalLength
		if lm.man.CreatedAt.After(m.newest) {
			m.newest = lm.man.CreatedAt
		}
		return nil
	})
	if e != nil || len(cat) != dirs {
		t.Fatal("catalog", len(cat), e)
	}
	t.Logf("sibling951 roots=%d dirs=%d chunks=%d build=%s", p.roots, len(cat), len(p.total), time.Since(start))
	for _, own := range [][]int{{3}, {0, 6}, {1}, {11, 22}, {23}} {
		scopes := make([]optScope, len(own))
		ownSet := map[string]bool{}
		for i, d := range own {
			prefix := fmt.Sprintf("release/step-%03d/", d)
			scopes[i] = optScope{Bucket: "b", Prefix: prefix}
			ownSet[prefix] = true
		}
		var candidates []*dir951
		for prefix, d := range cat {
			if !ownSet[prefix] {
				candidates = append(candidates, d)
			}
		}
		runtime.GC()
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		start := time.Now()
		slices.SortFunc(candidates, func(a, b *dir951) int {
			if c := b.newest.Compare(a.newest); c != 0 {
				return c
			}
			return strings.Compare(a.prefix, b.prefix)
		})
		expectedScopes := slices.Clone(scopes)
		expectedBodies := map[[32]byte]bool{}
		for _, sc := range scopes {
			maps.Copy(expectedBodies, cat[sc.Prefix].bodies)
		}
		var logical int64
		for i, d := range candidates {
			if i >= 8 || logical+d.bytes > 1<<30 {
				break
			}
			logical += d.bytes
			expectedScopes = append(expectedScopes, optScope{Bucket: "b", Prefix: d.prefix})
			maps.Copy(expectedBodies, d.bodies)
		}
		selection := time.Since(start)
		runtime.ReadMemStats(&mb)
		alloc := mb.TotalAlloc - ma.TotalAlloc
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{PriceCurrentStorage: true}, scopes: scopes, lean: true, noPlanCache: true}
		g, e := s.rgBuild(t.Context(), pol.norm())
		if e != nil {
			t.Fatal(e)
		}
		if !slices.Equal(expectedScopes, g.pol.scopes) || len(g.idx) != len(expectedBodies) {
			t.Fatal("sibling selection/body mismatch", own, expectedScopes, g.pol.scopes, len(expectedBodies), len(g.idx))
		}
		for sha := range g.idx {
			if !expectedBodies[sha] {
				t.Fatal("new modeled body", sha)
			}
		}
		sub := p.scoped(g)
		if distinct && len(g.extOnly) == 0 {
			t.Fatal("distinct holdout missing outside-only components")
		}
		for k, n := range p.total {
			if n-sub[k] != nativeCount945(g, k) {
				t.Fatal("outside exact", k)
			}
		}
		for k, id := range g.cid {
			if p.total[k]-sub[k] != g.ext[id] {
				t.Fatal("interest exact")
			}
		}
		for k, n := range g.extOnly {
			if p.total[k]-sub[k] != n {
				t.Fatal("outside extra")
			}
		}
		t.Logf("selection951 own=%v expected=%v modeled=%d interest=%d outside=%d selectedbytes=%d select=%s alloc=%d", own, expectedScopes, len(g.idx), len(g.cid), len(g.extOnly), logical, selection, alloc)
		g.close()
	}
}
