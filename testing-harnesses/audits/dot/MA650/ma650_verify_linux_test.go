package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestMA650VerifyFillsReopenedCacheAtPressure(t *testing.T) {
	useProductionLayout(t)
	root, bodies, _ := df23DiskStore(t, 64<<20)
	const count = 1024
	var stats remoteStats
	cache := openRemoteDiskCache(filepath.Join(root, remoteDiskCacheDir), 64<<20, &stats)
	if cache == nil {
		t.Fatal("owned cache isn't available")
	}
	page := genRandomBytes(651, int(remotePageBytes))
	for i := range count {
		cache.put(fmt.Sprintf("old-%06d.rpc", i), 0, page)
	}
	if stats.DiskWrites.Load() != count {
		t.Fatalf("only %d seed writes", stats.DiskWrites.Load())
	}
	cache.close()
	// Reopen once to charge actual allocated blocks, not written slot estimates.
	reader := openRemoteDiskCache(filepath.Join(root, remoteDiskCacheDir), 64<<20, &stats)
	if reader == nil {
		t.Fatal("owned cache isn't available on reopen")
	}
	before := reader.bytes()
	reader.close()
	if before < 16<<20 {
		t.Fatal("fixture is not pressured")
	}
	remoteDiskCacheBytes = before - remotePageBytes
	old := remoteCacheBytes
	remoteCacheBytes = 256 << 10
	t.Cleanup(func() { remoteCacheBytes = old })
	s, rs := df23Restart(t, root)
	defer s.Close()
	if rs.disk == nil {
		t.Fatal("native persistent cache not enabled")
	}
	base := rs.snapshot()
	if base.DiskBytes != before {
		t.Fatalf("starting physical usage=%d want=%d", base.DiskBytes, before)
	}
	start := time.Now()
	ver, err := s.Verify(true)
	mustOK(t, err)
	elapsed := time.Since(start)
	post := rs.snapshot()
	if !ver.OK() || post.Gets <= base.Gets || post.DiskWrites <= base.DiskWrites || post.DiskEvictions <= base.DiskEvictions || post.DiskBytes > remoteDiskCacheBytes {
		t.Fatalf("verify/cache pressure mismatch: verify=%+v before=%+v after=%+v", ver, base, post)
	}
	df22ReadAll(t, s, bodies)
	t.Logf("MA650 real verify: duration=%s remote=%d before=%d cached=%d writes=%d evictions=%d exact=true", elapsed, post.GetBytes-base.GetBytes, before, post.DiskBytes, post.DiskWrites-base.DiskWrites, post.DiskEvictions-base.DiskEvictions)
}
