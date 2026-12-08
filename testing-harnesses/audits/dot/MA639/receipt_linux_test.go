package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMA639PhysicalReceiptAcrossHandleTransitions(t *testing.T) {
	var stats remoteStats
	dir := t.TempDir()
	c := openRemoteDiskCache(dir, 32<<20, &stats)
	if c == nil {
		t.Fatal("owned disk cache did not open")
	}
	defer c.close()
	const name = "owned.rpc"
	f, fh := c.file(name, true)
	if f == nil || fh == nil {
		t.Fatal("cache file missing")
	}
	defer c.forget(name)
	_, err := fh.WriteAt(genRandomBytes(639, 16384), 0)
	mustOK(t, err)
	f.dirty = 3
	f.allocated = 0
	c.used = 0
	c.reconcileFile(name, f)
	want := allocatedBytes(filepath.Join(dir, name))
	// Retry after closing the bounded handle. Path branch must publish the
	// identical physical bytes and study no cached dirtiness assumptions.
	c.closeHandle(f)
	f.dirty = 5
	f.allocated = 0
	c.used = 0
	c.reconcileFile(name, f)
	if want <= 0 || f.allocated != want || c.used != want || f.dirty != 0 {
		t.Fatalf("closed receipt differs: %d, %d, want %d", f.allocated, c.used, want)
	}
	mustOK(t, os.Remove(filepath.Join(dir, name)))
	f.dirty = 7
	c.reconcileFile(name, f)
	if f.allocated != want || c.used != want || f.dirty != 7 {
		t.Fatal("missing-path receipt must not silently change accounting")
	}
}
