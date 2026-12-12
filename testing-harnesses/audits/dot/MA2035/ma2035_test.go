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

type ma2035Result struct {
	names         []string
	used, evicted int64
}

func ma2035Lane(t *testing.T, root string, n int) ma2035Result {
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
		if i == 150 {
			for _, early := range []int{0, 3, 31} {
				data, ok := c.get(label(early), 0, len(pg))
				if !ok || data[0] != byte(early) {
					t.Fatal("early recency touch")
				}
			}
		}
	}
	if c.evIndexed != (n > 256) {
		t.Fatal("threshold did not scope the list")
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
	result := ma2035Result{names, c.bytes(), stats.DiskEvictions.Load() - start}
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
	t.Logf("MA2035 row files=%d burst_victims=%d burst_us=%.2f tail_us=%.2f", n, result.evicted, float64(burst.Nanoseconds())/1e3, float64(tail.Nanoseconds())/1e3)
	return result
}

func TestMA2035TrackedFileEvictionParity(t *testing.T) {
	root := os.Getenv("MA2035_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 scratch required")
	}
	oldOpen := remoteDiskOpenFiles
	remoteDiskOpenFiles = 32
	defer func() { remoteDiskOpenFiles = oldOpen }()
	for _, n := range []int{64, 512, 4096} {
		got := ma2035Lane(t, root, n)
		// Reference order: creation order plus the same successful read touches;
		// removal of forgotten and oldest non-kept files is independent of code.
		want := make([]int, 0, n)
		drop := func(j int) { want = slices.Delete(want, j, j+1) }
		for i := range n {
			want = append(want, i)
			if i == 150 {
				for _, early := range []int{0, 3, 31} {
					drop(slices.Index(want, early))
					want = append(want, early)
				}
			}
		}
		for i := n - 1; i >= 0; i -= 7 {
			drop(slices.Index(want, i))
			want = append(want, i)
		}
		for _, i := range []int{10, n / 2, n - 3} {
			drop(slices.Index(want, i))
		}
		for len(want) > n/2 {
			j := 0
			if want[0] == 0 {
				j = 1
			}
			drop(j)
		}
		names := make([]string, len(want))
		for i, n := range want {
			names[i] = fmt.Sprintf("obj-%04d.rpc", n)
		}
		slices.Sort(names)
		if !slices.Equal(got.names, names) || got.evicted != int64(n-3-n/2) || got.used != int64(n/2)*(remotePageBytes+8)+4096 {
			t.Fatal("retained set, storage accounting or skip order changed")
		}
	}
}
func TestMA2035ReopenedUntrackedVictimOrder(t *testing.T) {
	root := os.Getenv("MA2035_EXT4")
	d, e := os.MkdirTemp(root, "legacy-cache-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(d)
	var stats remoteStats
	for _, key := range []string{"c", "a", "b"} {
		if e = os.WriteFile(filepath.Join(d, key+".rpc"), make([]byte, 4096), 0600); e != nil {
			t.Fatal(e)
		}
	}
	c := openRemoteDiskCache(d, 1<<20, &stats)
	defer c.close()
	if c.used != 3*4096 {
		t.Fatal("wrong initial physical allocation")
	}
	c.mu.Lock()
	c.evictTo("a.rpc", 2*4096)
	c.mu.Unlock()
	if _, e = os.Stat(filepath.Join(d, "b.rpc")); !os.IsNotExist(e) {
		t.Fatal("wrong next file was chosen")
	}
	for _, s := range []string{"a.rpc", "c.rpc"} {
		if _, e = os.Stat(filepath.Join(d, s)); e != nil {
			t.Fatal(e)
		}
	}
	if c.bytes() != 2*4096 || stats.DiskEvictions.Load() != 1 {
		t.Fatal("wrong legacy eviction accounting")
	}
}
