package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA133ExtentGrowth(t *testing.T) {
	dir := t.TempDir()
	name := remoteDiskName("lab", "object", "generation")
	c := openRemoteDiskCache(dir, 64<<20, &remoteStats{})
	page := int(remotePageBytes)
	head := bytes.Repeat([]byte("g"), page)
	tail := bytes.Repeat([]byte("z"), page-39)
	c.put(name, 0, head)
	for i := int64(1); i < 10; i++ {
		if _, ok := c.get(name, i, page); ok {
			t.Fatal("uncached extent", i)
		}
	}
	c.put(name, 9, tail)
	if got, ok := c.get(name, 9, len(tail)); !ok || !bytes.Equal(got, tail) {
		t.Fatal("extended slot missed")
	}
	for _, idx := range []int64{1, 5, 8, 10, 16} {
		if _, ok := c.get(name, idx, page); ok {
			t.Fatal("hole returned data", idx)
		}
	}
	c.close()
	c = openRemoteDiskCache(dir, 64<<20, &remoteStats{})
	defer c.close()
	if got, ok := c.get(name, 9, len(tail)); !ok || !bytes.Equal(got, tail) {
		t.Fatal("reopened tail missed")
	}
	if _, ok := c.get(name, 9, page); ok {
		t.Fatal("wrong slot length accepted")
	}
	c.forget(name)
	c.put(name, 0, head)
	if _, ok := c.get(name, 9, len(tail)); ok {
		t.Fatal("forgotten extent accepted")
	}
}

var miss133 []byte

func BenchmarkMA133Extent(b *testing.B) {
	for _, mode := range []string{"miss-tail", "miss-hole", "get", "put"} {
		b.Run(mode, func(b *testing.B) {
			c := openRemoteDiskCache(b.TempDir(), 64<<20, &remoteStats{})
			defer c.close()
			name := remoteDiskName("lab", "object", "generation")
			page := int(remotePageBytes)
			data := bytes.Repeat([]byte{41}, page)
			for j := range 64 {
				c.put(name, int64(j*2), data)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				idx := int64(i%64) * 2
				switch mode {
				case "put":
					c.put(name, idx, data)
				case "get":
					var ok bool
					miss133, ok = c.get(name, idx, page)
					if !ok {
						b.Fatal("hit missed")
					}
				case "miss-tail", "miss-hole":
					if mode == "miss-tail" {
						idx += 128
					} else {
						idx = int64(i%63)*2 + 1 // strict interior sparse slots
					}
					var ok bool
					miss133, ok = c.get(name, idx, page)
					if ok {
						b.Fatal(fmt.Sprint("inexact cache hit ", idx))
					}
				}
			}
		})
	}
}
