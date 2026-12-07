package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA308UntrackedPhysical(t *testing.T) {
	for _, cell := range [][2]int{{256, 1}, {1024, 11}, {1024, 190}, {4096, 360}, {4096, 1600}} {
		n, k := cell[0], cell[1]
		var want []string
		for round := 0; round < 5; round++ {
			for j := 0; j < 3; j++ {
				arm := (j + round) % 3
				p := t.TempDir()
				for i := 0; i < n; i++ {
					if err := os.WriteFile(filepath.Join(p, fmt.Sprintf("f-%05d.rpc", i)), []byte{7}, 0600); err != nil {
						t.Fatal(err)
					}
				}
				st := new(remoteStats)
				c := openRemoteDiskCache(p, 1<<30, st)
				if c == nil || len(c.files) != 0 || c.used != int64(n)*c.block {
					t.Fatal("untracked pressure fixture", n)
				}
				// Register one pinned handle; it must never get mistaken for an
				// untracked file even when its lexicographic rank is early.
				pinnedFile, _ := c.file("f-00001.rpc", false)
				if pinnedFile == nil {
					t.Fatal("pinned")
				}
				pinnedFile.inflight = 1
				target := c.used - int64(k)*c.block
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				c.mu.Lock()
				if arm == 1 {
					c.evictTo("f-00000.rpc", target)
				} else {
					c.evictToStock308("f-00000.rpc", target)
				}
				c.mu.Unlock()
				delta := time.Since(at)
				runtime.ReadMemStats(&b)
				if c.used != target || int64(k) != st.DiskEvictions.Load() {
					t.Fatal(n, k, arm, c.used, target, st.DiskEvictions.Load())
				}
				ents, err := os.ReadDir(p)
				if err != nil {
					t.Fatal(err)
				}
				got := make([]string, 0, len(ents))
				for _, x := range ents {
					got = append(got, x.Name())
				}
				if got[0] != "f-00000.rpc" || got[1] != "f-00001.rpc" {
					t.Fatal("protected entries")
				}
				if want == nil {
					want = got
				} else if !slices.Equal(got, want) {
					t.Fatal("changed order or survivor set", n, k, arm)
				}
				c.close()
				if err := os.RemoveAll(p); err != nil {
					t.Fatal(err)
				}
				fmt.Printf("MA308 %d %d %d %d %d %d\n", n, k, round, arm, delta.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}

func TestMA308FailedUntrackedRetriedOnlyAsNeeded(t *testing.T) {
	d := t.TempDir()
	bad := filepath.Join(d, "f-00000.rpc")
	if e := os.Mkdir(bad, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(bad, "keep"), []byte{7}, 0600); e != nil {
		t.Fatal(e)
	}
	for i := 1; i < 5; i++ {
		if e := os.WriteFile(filepath.Join(d, fmt.Sprintf("f-%05d.rpc", i)), []byte{7}, 0600); e != nil {
			t.Fatal(e)
		}
	}
	var st remoteStats
	c := openRemoteDiskCache(d, 1<<30, &st)
	if c == nil {
		t.Fatal("cache")
	}
	c.mu.Lock()
	c.evictTo("", 0)
	c.mu.Unlock()
	if st.DiskEvictions.Load() != 4 || c.used != allocatedBytes(bad) {
		t.Fatal(st.DiskEvictions.Load(), c.used, allocatedBytes(bad))
	}
	if e := os.Remove(filepath.Join(bad, "keep")); e != nil {
		t.Fatal(e)
	}
	// A later invocation must not remember the previous failed removal.
	// Force the target below zero even on a filesystem storing this small
	// directory inline with 0 charged bytes.
	c.mu.Lock()
	c.evictTo("", -1)
	c.mu.Unlock()
	if st.DiskEvictions.Load() != 5 || c.used != 0 {
		t.Fatal(st.DiskEvictions.Load(), c.used)
	}
	if _, e := os.Stat(bad); !os.IsNotExist(e) {
		t.Fatal("failed stale path never retried", e)
	}
}
