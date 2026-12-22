package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

func TestBacklogPartialWindowNative(t *testing.T) {
	g1CDCSpecific(t, "hook")
	l := newAuthLab(t)
	// Actual source-file releases (different content, not just generated scores)
	// wrapped in the existing test helper's nested package geometry.
	paths := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}
	for i, p := range paths {
		b, e := os.ReadFile(os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS") + "/" + p)
		mustOK(t, e)
		fs := []b8File{{name: "pkg/source.go", data: b}}
		l.put(fmt.Sprintf("g/demo-%d.gem", i), b10Gem(t, fs, 1700000000+int64(i)*86400))
	}
	l.reclaim()
	b8Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{MaxDepth: 2}, Profile: "archive", Canonical: true, Splice: true})
	l.reclaim()
	l.exact("partial cache fixture")
	l.verifyOK("partial cache fixture")
	var key string
	var body []byte
	for _, k := range []string{"g/demo-0.gem", "g/demo-1.gem"} {
		r, e := l.s.authLoad(sha256.Sum256(l.want[k]))
		mustOK(t, e)
		if r != nil && r.Form == authFormRep {
			kind, _, _ := l.s.repTopCodec(r.Root)
			if kind == repKindSplice {
				key, body = k, l.want[k]
				break
			}
		}
	}
	if key == "" || len(body) < 256<<10 {
		t.Fatalf("no large spliced native package: key=%q size=%d", key, len(body))
	}
	type req struct{ off, n int64 }
	size := int64(len(body))
	rng := rand.New(rand.NewPCG(51, 88))
	var serial, nearby, random, repeated []req
	for off := int64(1024); off+65536 < size; off += 65536 {
		serial = append(serial, req{off, 65536})
	}
	for i := 0; i < 48; i++ {
		off := size/2 + int64((i%8)*511)
		nearby = append(nearby, req{off, 4096})
		random = append(random, req{rng.Int64N(size - 4096), 4096})
		repeated = append(repeated, req{size / 3, 65536})
	}
	for _, shape := range []struct {
		name string
		reqs []req
	}{{"serial64", serial}, {"nearby4", nearby}, {"random4", random}, {"repeat64", repeated}} {
		for _, budget := range []int64{0, 16 << 20} {
			l.s.SetWindowCache(budget)
			now := time.Now()
			for _, r := range shape.reqs {
				got := l.read(key, byteRange{r.off, r.off + r.n - 1})
				if !bytes.Equal(got, body[r.off:r.off+r.n]) {
					t.Fatalf("%s off=%d", shape.name, r.off)
				}
			}
			st := l.s.WindowCacheStats()
			t.Logf("shape=%s budget=%d n=%d elapsed=%v hits=%d miss=%d bypass=%d decoded=%d", shape.name, budget, len(shape.reqs), time.Since(now), st.Hits, st.Misses, st.Bypass, st.DecodedBytes)
		}
	}
	l.s.SetWindowCache(0)
}
