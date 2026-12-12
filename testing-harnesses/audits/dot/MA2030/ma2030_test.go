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

func ma2030CPU(t *testing.T) int64 {
	t.Helper()
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func ma2030WriteWave(t *testing.T, base string, fd bool, n int) ([32]byte, int64) {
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
	ma2030FD.Store(fd)
	c := openRemoteDiskCache(d, 256<<20, &stats)
	defer c.close()
	const name = "test.rpc"
	p := make([]byte, remotePageBytes)
	runtime.GC()
	start := time.Now()
	a := ma2030CPU(t)
	for i := range n {
		p[i%len(p)] = byte(i * 31)
		c.put(name, int64(i), p)
	}
	wall, cpu := time.Since(start), ma2030CPU(t)-a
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
	t.Logf("MA2030 row fd=%t pages=%d cpu_ns=%d wall_ns=%d sha=%x", fd, n, cpu, wall.Nanoseconds(), out)
	return out, c.bytes()
}
func TestMA2030DescriptorStatfsDiskWriteParity(t *testing.T) {
	root := os.Getenv("MA2030_EXT4")
	if root == "" {
		t.Fatal("require ext4")
	}
	defer ma2030FD.Store(false)
	for _, sub := range []int{0, 12} {
		d := root
		for i := range sub {
			d = filepath.Join(d, fmt.Sprintf("level%02d", i))
		}
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
		for rep := range 3 {
			a, sz := ma2030WriteWave(t, d, rep%2 != 0, 2048)
			b, sz2 := ma2030WriteWave(t, d, rep%2 == 0, 2048)
			if a != b || sz != sz2 {
				t.Fatal("normal table bytes changed")
			}
		}
	}
}
