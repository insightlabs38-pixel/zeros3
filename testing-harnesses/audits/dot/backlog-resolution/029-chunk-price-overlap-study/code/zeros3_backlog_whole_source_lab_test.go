//go:build backloglab

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogWholeCostSource(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS")
	if root == "" {
		t.Fatal("source corpus required")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	want := map[string][]byte{}
	for i, p := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e"} {
		body, e := os.ReadFile(filepath.Join(root, p+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		key := fmt.Sprintf("source/v%d", i)
		if _, e = backlogLabPut(s, "b", key, body, "text/plain"); e != nil {
			t.Fatal(e)
		}
		want[key] = body
	}
	for _, phase := range []string{"initial", "warm"} {
		runtime.GC()
		var pre, post runtime.MemStats
		runtime.ReadMemStats(&pre)
		start := time.Now()
		r, e := s.AuthorityOptimize(context.Background(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
		elapsed := time.Since(start)
		runtime.ReadMemStats(&post)
		if e != nil || r.Failed != 0 {
			t.Fatalf("optimize: %v %+v", e, r)
		}
		changes := slices.Clone(r.Changes)
		slices.SortFunc(changes, func(a, b OptimizeChange) int { return bytes.Compare([]byte(a.SHA), []byte(b.SHA)) })
		blob, e := json.Marshal(changes)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("phase=%s elapsed=%v allocated=%d mallocs=%d work=%d deferred=%d applied=%d plan=%x", phase, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, r.WorkBytes, r.Deferred, r.Applied, sha256.Sum256(blob))
	}
	for k, expected := range want {
		_, body, e := backlogLabGet(s, "b", k)
		if e != nil || !bytes.Equal(expected, body) {
			t.Fatalf("read %s: %v", k, e)
		}
	}
	if r, e := s.Verify(true); e != nil || !r.OK() {
		t.Fatalf("verify: %v", e)
	}
	backlogPrices.mu.Lock()
	t.Logf("price-misses=%d duplicate-active=%d peak-active=%d failures=%d", backlogPrices.misses, backlogPrices.dup, backlogPrices.peak, backlogPrices.fail)
	backlogPrices.mu.Unlock()
}
