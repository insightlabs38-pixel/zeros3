package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA650FailedRemovalKeepsCharge(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "a-blocked.rpc")
	mustOK(t, os.Mkdir(blocked, 0700))
	mustOK(t, os.WriteFile(filepath.Join(blocked, "sentinel"), []byte("preserve"), 0600))
	// Force a multi-block directory on filesystems with inline small directories.
	for i := range 256 {
		mustOK(t, os.WriteFile(filepath.Join(blocked, fmt.Sprintf("owned-eviction-entry-%06d", i)), nil, 0600))
	}
	var stats remoteStats
	c := openRemoteDiskCache(dir, 1<<20, &stats)
	if c == nil {
		t.Fatal("owned cache did not open")
	}
	defer c.close()
	charge := c.used
	if charge == 0 {
		t.Skip("fixture directory has no physical blocks")
	}
	c.mu.Lock()
	c.evictTo("", 0)
	c.mu.Unlock()
	if c.used != charge || stats.DiskEvictions.Load() != 0 {
		t.Fatalf("failed removal changed receipts: %d->%d, removals %d", charge, c.used, stats.DiskEvictions.Load())
	}
	b, err := os.ReadFile(filepath.Join(blocked, "sentinel"))
	mustOK(t, err)
	if !bytes.Equal(b, []byte("preserve")) {
		t.Fatal("nonempty entry unexpectedly modified")
	}
}
