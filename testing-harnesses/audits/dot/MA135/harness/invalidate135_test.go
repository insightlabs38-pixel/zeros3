package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA135DiscardKnownTail(t *testing.T) {
	page := int(remotePageBytes)
	size := 2*page + 731
	r, m := ma130Fixture(size)
	c := openRemoteDiskCache(t.TempDir(), 64<<20, &r.stats)
	r.disk = c
	defer c.close()
	name := remoteDiskName("loopback", "revision", "body")
	r.names.Store("k", name)
	got := make([]byte, size)
	if err := r.readAt("k", int64(size), got, 0, true); err != nil || !bytes.Equal(m.data, got) {
		t.Fatal("prime", err)
	}
	st, e := os.Stat(filepath.Join(c.dir, name))
	if e != nil {
		t.Fatal(e)
	}
	r.invalidateSized("k", int64(size), 2*remotePageBytes, 731)
	after, e := os.Stat(filepath.Join(c.dir, name))
	if e != nil || after.Size() != st.Size() {
		t.Fatal("clearing cache slot changed file geometry", st.Size(), after, e)
	}
	if _, ok := c.get(name, 2, 731); ok {
		t.Fatal("discarded short cache entry still present")
	}
	if b, ok := c.get(name, 1, page); !ok || !bytes.Equal(b, m.data[page:page*2]) {
		t.Fatal("neighbor changed")
	}
	req := m.requests.Load()
	if e := r.readAt("k", int64(size), got[2*page:], 2*remotePageBytes, true); e != nil || !bytes.Equal(got, m.data) {
		t.Fatal("refill", e)
	}
	if m.requests.Load() != req+1 {
		t.Fatal("expected one refill")
	}
}
func BenchmarkMA135Invalidate(b *testing.B) {
	for _, pages := range []int{1, 16, 64} {
		b.Run(fmt.Sprint(pages), func(b *testing.B) {
			r, _ := ma130Fixture(int(remotePageBytes) * pages)
			c := openRemoteDiskCache(b.TempDir(), 64<<20, &r.stats)
			defer c.close()
			r.disk = c
			name := remoteDiskName("fixture", "bundle", "body")
			r.names.Store("k", name)
			data := bytes.Repeat([]byte{41}, int(remotePageBytes))
			for i := range pages {
				c.put(name, int64(i), data)
			}
			if r.stats.DiskWrites.Load() != int64(pages) {
				b.Fatal("setup did not persist every slot")
			}
			if got, ok := c.get(name, int64(pages-1), len(data)); !ok || !bytes.Equal(got, data) {
				b.Fatal("setup tail missing")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				r.invalidateSized("k", int64(pages)*remotePageBytes, 0, int64(pages)*remotePageBytes)
			}
		})
	}
}
