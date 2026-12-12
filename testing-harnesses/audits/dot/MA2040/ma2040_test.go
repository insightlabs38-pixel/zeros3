package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func TestMA2040UntrackedEvictionBatchParity(t *testing.T) {
	root := os.Getenv("MA2040_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 required")
	}
	var stats remoteStats
	for _, n := range []int{320, 1024} {
		d, e := os.MkdirTemp(root, "earlier-cache-")
		if e != nil {
			t.Fatal(e)
		}
		var fs syscall.Statfs_t
		if e = syscall.Statfs(d, &fs); e != nil || fs.Type != 0xef53 {
			t.Fatalf("ext4 required %x %v", fs.Type, e)
		}
		key := func(i int) string { return fmt.Sprintf("obj%05d.rpc", i) }
		for i := range n {
			if e = os.WriteFile(filepath.Join(d, key(i)), make([]byte, 4096), 0600); e != nil {
				t.Fatal(e)
			}
		}
		c := openRemoteDiskCache(d, 64<<20, &stats)
		// Access the lexically last two files so the known-file priority can
		// be distinguished from the ordinary earlier-process order.
		for _, i := range []int{n - 1, n - 2} {
			if f, _ := c.file(key(i), false); f == nil {
				t.Fatal("failed to track file")
			}
		}
		before := stats.DiskEvictions.Load()
		c.mu.Lock()
		c.evictTo(key(0), int64(n/2)*4096)
		c.mu.Unlock()
		actual, e := os.ReadDir(d)
		if e != nil {
			t.Fatal(e)
		}
		var names, expected []string
		for _, f := range actual {
			names = append(names, f.Name())
		}
		expected = append(expected, key(0))
		for i := n/2 - 1; i < n-2; i++ {
			expected = append(expected, key(i))
		}
		if !slices.Equal(names, expected) || c.bytes() != int64(n/2)*4096 || stats.DiskEvictions.Load()-before != int64(n/2) {
			t.Fatalf("earlier file order/count changed: %v", names[:min(len(names), 4)])
		}
		c.close()
		if e = os.RemoveAll(d); e != nil {
			t.Fatal(e)
		}
	}
}
func TestMA2040UntrackedRemoveFailureKeepsCharge(t *testing.T) {
	root := os.Getenv("MA2040_EXT4")
	d, e := os.MkdirTemp(root, "cache-directory-entry-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(d)
	occupied := filepath.Join(d, "unremovable.rpc")
	if e = os.MkdirAll(occupied, 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(occupied, "plain-test-data"), []byte("local test"), 0600); e != nil {
		t.Fatal(e)
	}
	var stats remoteStats
	c := openRemoteDiskCache(d, 1<<20, &stats)
	defer c.close()
	before := c.bytes()
	c.mu.Lock()
	progress := c.evictUntrackedBatch("", 0)
	c.mu.Unlock()
	if progress || stats.DiskEvictions.Load() != 0 || c.bytes() != before {
		t.Fatal("removal failure counted space as released")
	}
}
