package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma2028Result struct {
	names         []string
	used, evicted int64
}

func ma2028Lane(t *testing.T, root string, n int, indexed bool) ma2028Result {
	t.Helper()
	dir, e := os.MkdirTemp(root, "cache-lru-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	var st syscall.Statfs_t
	if e := syscall.Statfs(dir, &st); e != nil || st.Type != 0xef53 {
		t.Fatalf("ext4 %#x %v", st.Type, e)
	}
	var stats remoteStats
	ma2028Indexed.Store(indexed)
	// A file left by an earlier cache process is retained at first and lies
	// outside the tracked-order list. Its deletion priority must not change.
	prior := "earlier.rpc"
	if e = os.WriteFile(filepath.Join(dir, prior), make([]byte, 4096), 0600); e != nil {
		t.Fatal(e)
	}
	c := openRemoteDiskCache(dir, 256<<20, &stats)
	defer c.close()
	label := func(i int) string { return fmt.Sprintf("obj-%04d.rpc", i) }
	pg := make([]byte, remotePageBytes)
	for i := range n {
		pg[0] = byte(i)
		c.put(label(i), 0, pg)
	}
	for i := n - 1; i >= 0; i -= 7 {
		pg[0] = byte(i)
		if data, ok := c.get(label(i), 0, len(pg)); !ok || !bytes.Equal(data, pg) {
			t.Fatal("lost warmed page")
		}
	}
	for _, i := range []int{10, n / 2, n - 3} {
		c.forget(label(i))
	}
	take := func(target int64) time.Duration {
		c.mu.Lock()
		begin := time.Now()
		// keep is itself the oldest tracked file for the first phase.
		c.evictTo(label(0), target)
		elapsed := time.Since(begin)
		c.mu.Unlock()
		return elapsed
	}
	start := stats.DiskEvictions.Load()
	burst := take(int64(n/2)*c.slot() + 4096)
	names := slices.Sorted(maps.Keys(c.files))
	if _, e = os.Stat(filepath.Join(dir, prior)); e != nil {
		t.Fatal("prior file should still survive tracked eviction")
	}
	if !slices.Contains(names, label(0)) {
		t.Fatal("excluded keep file was evicted")
	}
	result := ma2028Result{names, c.bytes(), stats.DiskEvictions.Load() - start}
	tail := take(c.slot())
	if _, e = os.Stat(filepath.Join(dir, prior)); !os.IsNotExist(e) {
		t.Fatal("prior file must evict when tracked candidates exhausted")
	}
	if keep, ok := c.get(label(0), 0, len(pg)); !ok || keep[0] != 0 {
		t.Fatal("kept exact file unavailable")
	}
	if stats.DiskWrites.Load() != int64(n) || c.bytes() != c.slot() {
		t.Fatal("cache accounting or writes changed")
	}
	t.Logf("MA2028 row files=%d indexed=%t burst_victims=%d burst_us=%.2f tail_us=%.2f", n, indexed, result.evicted, float64(burst.Nanoseconds())/1e3, float64(tail.Nanoseconds())/1e3)
	return result
}
func TestMA2028TrackedFileEvictionParity(t *testing.T) {
	root := os.Getenv("MA2028_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 scratch required")
	}
	oldOpen := remoteDiskOpenFiles
	remoteDiskOpenFiles = 32
	defer func() { remoteDiskOpenFiles = oldOpen; ma2028Indexed.Store(false) }()
	for _, n := range []int{64, 512, 4096} {
		for rep := range 2 {
			a := ma2028Lane(t, root, n, rep == 1)
			b := ma2028Lane(t, root, n, rep != 1)
			if a.used != b.used || a.evicted != b.evicted || !slices.Equal(a.names, b.names) {
				t.Fatal("eviction order/accounting changed retained set")
			}
		}
	}
}
