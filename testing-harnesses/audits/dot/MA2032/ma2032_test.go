package main

import (
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

func ma2032ReadWave(t *testing.T, root string, n, reads int, indexed bool) {
	t.Helper()
	dir, e := os.MkdirTemp(root, "cache-hit-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
		t.Fatalf("ext4 required %x %v", fs.Type, e)
	}
	var stats remoteStats
	ma2028Indexed.Store(indexed)
	c := openRemoteDiskCache(dir, 256<<20, &stats)
	defer c.close()
	p := make([]byte, remotePageBytes)
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("object-%05d.rpc", i)
		p[0], p[1] = byte(i), byte(i>>8)
		c.put(names[i], 0, p)
	}
	before := stats.DiskHits.Load()
	start := time.Now()
	for i := range reads {
		// Alternate between a repeatedly active subset and the wider roster.
		j := (i*19 + 13) % n
		if i%3 != 0 {
			j = (i*17 + 21) % min(n, 96)
		}
		got, ok := c.get(names[j], 0, len(p))
		if !ok || got[0] != byte(j) || got[1] != byte(j>>8) {
			t.Fatal("exact page miss")
		}
	}
	elapsed := time.Since(start)
	if stats.DiskHits.Load()-before != int64(reads) || stats.DiskEvictions.Load() != 0 {
		t.Fatal("hot reads didn't remain exact")
	}
	t.Logf("MA2032 row files=%d reads=%d indexed=%t ns_per_read=%.2f", n, reads, indexed, float64(elapsed.Nanoseconds())/float64(reads))
}
func TestMA2032TrackedFileEvictionHitCost(t *testing.T) {
	root := os.Getenv("MA2032_EXT4")
	if root == "" {
		t.Fatal("explicit ext4 scratch required")
	}
	before := remoteDiskOpenFiles
	remoteDiskOpenFiles = 128
	defer func() { remoteDiskOpenFiles = before; ma2028Indexed.Store(false) }()
	for _, n := range []int{64, 2048} {
		for rep := range 3 {
			ma2032ReadWave(t, root, n, 16384, rep%2 != 0)
			ma2032ReadWave(t, root, n, 16384, rep%2 == 0)
		}
	}
}
