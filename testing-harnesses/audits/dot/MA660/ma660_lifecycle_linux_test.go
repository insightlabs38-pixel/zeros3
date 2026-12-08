package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA660PinnedWriterForgetsAndCloses(t *testing.T) {
	concurrentReceipts660 = true
	n := remoteDiskOpenFiles
	remoteDiskOpenFiles = 1
	defer func() { concurrentReceipts660 = false; remoteDiskOpenFiles = n; pauseReceipt660 = nil }()
	var stats remoteStats
	dir := t.TempDir()
	c := openRemoteDiskCache(dir, 2<<20, &stats)
	if c == nil {
		t.Fatal("owned cache absent")
	}
	await := func(done <-chan struct{}, desc string) {
		t.Helper()
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			t.Fatalf("%s did not finish", desc)
		}
	}
	data := genRandomBytes(660, int(remotePageBytes))
	for _, mode := range []string{"forget", "close"} {
		started, release, writerDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
		done := make(chan struct{})
		name := mode + ".rpc"
		pauseReceipt660 = func(n string) {
			if n == name {
				close(started)
				<-release
			}
		}
		go func() { c.put(name, 0, data); close(writerDone) }()
		await(started, "writer ownership")
		c.mu.Lock()
		f := c.files[name]
		wanted := f != nil && f.writing660 && c.pending660 > 0
		c.mu.Unlock()
		if !wanted {
			close(release)
			t.Fatal("write was not reserved and pinned")
		}
		if got, fh := c.file("blocked.rpc", true); got != nil || fh != nil {
			close(release)
			t.Fatal("one-handle limit tore down pinned write")
		}
		if mode == "forget" {
			go func() { c.forget(name); close(done) }()
		} else {
			go func() { c.close(); close(done) }()
		}
		select {
		case <-done:
			close(release)
			t.Fatalf("%s finished before releasing ownership", mode)
		default:
		}
		close(release)
		await(writerDone, "writer receipt")
		await(done, mode)
		c.mu.Lock()
		pending, opens, left := c.pending660, c.open, len(c.files)
		c.mu.Unlock()
		if pending != 0 || opens != 0 || left != 0 {
			t.Fatalf("%s leaked pending quota %d, open %d, files %d", mode, pending, opens, left)
		}
		if mode == "forget" {
			if _, e := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(e) {
				t.Fatalf("forgotten file remains %v", e)
			}
		}
	}
	if stats.DiskWrites.Load() != 2 {
		t.Fatal("expected two successful writes")
	}
}
