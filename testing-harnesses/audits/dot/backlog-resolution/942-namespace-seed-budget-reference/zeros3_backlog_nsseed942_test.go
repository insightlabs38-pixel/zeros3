package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func cache942(c *nsPageCache) (int64, int) {
	var b int64
	var n int
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		b += sh.bytes
		n += len(sh.m)
		sh.mu.Unlock()
	}
	return b, n
}
func TestBacklogNSSeed942(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_942_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	const keys = 32768
	t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", "32")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
	body := func(i int) []byte { off := (i % 512 * 353) % (len(raw) - 128); return raw[off : off+128] }
	for i := 0; i < keys; i++ {
		b := body(i)
		done := s.beginOp()
		ing, err := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if err == nil {
			_, err = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if err != nil {
			t.Fatal(err)
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	s.mu.Lock()
	gen := s.ns.gen
	gen.acquire()
	s.mu.Unlock()
	defer gen.release()
	// The generation was atomically renamed at publish; the live file descriptor
	// remains authoritative even when its original temporary pathname is gone.
	name := filepath.Join(t.TempDir(), "exact-native-checkpoint.zck")
	fcopy, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	info, err := gen.f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	ncopy, err := io.Copy(fcopy, io.NewSectionReader(gen.f, 0, info.Size()))
	if err != nil || ncopy != info.Size() {
		t.Fatal("exact generation copy", ncopy, err)
	}
	if err = fcopy.Close(); err != nil {
		t.Fatal(err)
	}
	expected := make([][32]byte, keys)
	for i := range keys {
		v, err := objFromBase(s.ns.obj, nsKey("b", key(i)))
		if err != nil || v == nil {
			t.Fatal("root", i, err)
		}
		expected[i] = v.manifestSHA256
		if i%127 == 0 {
			ent, m, err := s.headServed("b", key(i))
			if err != nil {
				t.Fatal(err)
			}
			g, err := s.readServedRange(m, 0, ent.size)
			if err != nil || sha256.Sum256(g) != sha256.Sum256(body(i)) {
				t.Fatal("body", i, err)
			}
		}
	}
	result, e := s.Verify(true)
	if e != nil || !result.OK() {
		t.Fatal("native deep", e, result.Issues)
	}
	var pageBytes int64
	for _, tab := range []*nsDirectory{&gen.meta.Obj, &gen.meta.Hist} {
		for _, n := range tab.Len {
			pageBytes += int64(n)
		}
	}
	t.Logf("fixture keys=%d objpages=%d histpages=%d pagebytes=%d seedbase=%s", keys, len(gen.meta.Obj.Len), len(gen.meta.Hist.Len), pageBytes, name)
	for r := 0; r < 3; r++ {
		for _, policy := range []int{4, 0, 1, 2, 4} {
			f, err := os.Open(name)
			if err != nil {
				t.Fatal(err)
			}
			c := newNSPageCache()
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			g, verify, err := openNSGen(f, c)
			if err != nil {
				t.Fatal(err)
			}
			if err = verify(); err != nil {
				t.Fatal(err)
			}
			if policy == 4 {
				err = g.check()
			} else {
				err = g.check942(pageBytes * int64(policy) / 4)
			}
			if err != nil {
				t.Fatal(err)
			}
			open := time.Since(start)
			runtime.ReadMemStats(&m1)
			a := m1.TotalAlloc - m0.TotalAlloc
			runtime.GC()
			runtime.ReadMemStats(&m1)
			b, n := cache942(c)
			t.Logf("seed942 trial=%d policy=%d open=%s alloc=%d heapdelta=%d resident=%d pages=%d", r, policy, open, a, int64(m1.HeapAlloc)-int64(m0.HeapAlloc), b, n)
			obj, _ := g.tables()
			for _, mode := range []string{"hot-tail", "hot-tail-repeat", "hot-head", "uniform", "listing"} {
				begin := g.reads.Load()
				start := time.Now()
				if mode == "listing" {
					it := obj.iter(nsKey("b", key(keys/2)))
					for i := keys / 2; i < keys; i++ {
						if !it.ok || string(it.key) != nsKey("b", key(i)) {
							t.Fatal("list exact", i, it.err)
						}
						it.next()
					}
					if it.ok || it.err != nil {
						t.Fatal("list end", it.err)
					}
				} else {
					for j := 0; j < 2048; j++ {
						i := (j * 7919) % keys
						if mode == "hot-tail" || mode == "hot-tail-repeat" {
							i = keys - 1024 + (j*317)%1024
						}
						if mode == "hot-head" {
							i = (j * 317) % 1024
						}
						v, err := objFromBase(obj, nsKey("b", key(i)))
						if err != nil || v == nil || v.size != 128 || v.manifestSHA256 != expected[i] {
							t.Fatal("lookup exact", i, err)
						}
					}
				}
				rb, rn := cache942(c)
				t.Logf("demand942 trial=%d policy=%d mode=%s wall=%s reads=%d resident=%d pages=%d", r, policy, mode, time.Since(start), g.reads.Load()-begin, rb, rn)
			}
			g.release()
		}
	}
}
