package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2034CPU(t *testing.T) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma2034WriteWave(t *testing.T, base string, n int) ([32]byte, int64) {
	t.Helper()
	d, e := os.MkdirTemp(base, "disk-pages-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(d)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(d, &fs); e != nil || fs.Type != 0xef53 {
		t.Fatalf("ext4 required %x %v", fs.Type, e)
	}
	var stats remoteStats

	c := openRemoteDiskCache(d, 256<<20, &stats)
	defer c.close()
	const name = "test.rpc"
	p := make([]byte, remotePageBytes)
	runtime.GC()
	start := time.Now()
	a := ma2034CPU(t)
	for i := range n {
		p[i%len(p)] = byte(i * 31)
		c.put(name, int64(i), p)
	}
	wall, cpu := time.Since(start), ma2034CPU(t)-a
	if c.bytes() != int64(n)*c.slot() || stats.DiskWrites.Load() != int64(n) || stats.DiskEvictions.Load() != 0 {
		t.Fatal("unexpected disk budget result")
	}
	c.close()
	f, e := os.Open(filepath.Join(d, name))
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		t.Fatal(e)
	}
	f.Close()
	out := [32]byte(h.Sum(nil))
	// Restart and sample distinct unchanged payload pages.
	c = openRemoteDiskCache(d, 256<<20, &stats)
	defer c.close()
	check := make([]byte, remotePageBytes)
	for i := range n {
		check[i%len(check)] = byte(i * 31)
		if i%257 != 0 && i != n-1 {
			continue
		}
		got, ok := c.get(name, int64(i), len(check))
		if !ok || !bytes.Equal(got, check) {
			t.Fatal("after reopen lost cache page")
		}
	}
	t.Logf("MA2034 row pages=%d cpu_ns=%d wall_ns=%d sha=%x", n, cpu, wall.Nanoseconds(), out)
	return out, c.bytes()
}

func TestMA2034DescriptorStatfsDiskWriteParity(t *testing.T) {
	root := os.Getenv("MA2034_EXT4")
	if root == "" {
		t.Fatal("require ext4")
	}
	sha, _ := ma2034WriteWave(t, root, 2048)
	if fmt.Sprintf("%x", sha) != "85e0ff7be21b68df5e02df425757fcb68af60d6685f2fc8e447b11a55a0807a9" {
		t.Fatal("cache page encoding changed")
	}
}
func TestMA2034DescriptorStatfsClosedHandleFallback(t *testing.T) {
	root := os.Getenv("MA2034_EXT4")
	if root == "" {
		t.Fatal("require ext4")
	}
	f, e := os.CreateTemp(root, "statfs-closed-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(f.Name())
	if !cacheSpareForOpenPageFile(root, f, 4096) || cacheSpareForOpenPageFile(root, f, 1<<60) {
		t.Fatal("open descriptor used wrong disk floor")
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	for _, n := range []int64{4096, 1 << 60} {
		if cacheSpareForOpenPageFile(root, f, n) != cacheSpare(root, n) {
			t.Fatal("closed descriptor didn't use existing safe path fallback")
		}
	}
}
