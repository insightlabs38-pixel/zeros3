package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogWinDoor1117(t *testing.T) {
	c := newWinCache(8 << 20)
	k := spanKey(sha256.Sum256([]byte("first")), 0)
	if c.door.Load() != nil || c.touched(k) || c.door.Load() != nil {
		t.Fatal("empty cache should not allocate door")
	}
	if _, seen := c.span(k); seen {
		t.Fatal("first span touch")
	}
	d := c.door.Load()
	if d == nil || !c.touched(k) {
		t.Fatal("door admission")
	}
	data := []byte("retained exact span")
	c.keepSpan(k, data, false)
	if got, seen := c.span(k); !seen || !bytes.Equal(got, data) {
		t.Fatal("span exact")
	}
	n := c.purged(nil)
	if n == c || n.door.Load() != nil || n.touched(k) {
		t.Fatal("generation door reset")
	}
	if got, seen := n.span(k); !seen || !bytes.Equal(got, data) {
		t.Fatal("retained span")
	}
	if c.door.Load() != d || n.door.Load() == d {
		t.Fatal("generation ownership")
	}
	retired := map[[32]byte]struct{}{k.rep: {}}
	if m := n.purged(retired); m.touched(k) {
		t.Fatal("retired first touch")
	} else if got, _ := m.span(k); got != nil {
		t.Fatal("retired span retained")
	}
	// Concurrent first use shares a stable per-generation array.
	fresh := newWinCache(8 << 20)
	var wg sync.WaitGroup
	for i := 0; i < 48; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := spanKey(sha256.Sum256([]byte(fmt.Sprintf("key-%d", i))), int64(i))
			for j := 0; j < 32; j++ {
				fresh.span(key)
				_, _ = fresh.doorOf(key)
			}
		}(i)
	}
	wg.Wait()
	if fresh.door.Load() == nil {
		t.Fatal("concurrent admission")
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	for i := 0; i < 1024; i++ {
		n := newWinCache(8 << 20)
		if n.touched(k) {
			t.Fatal("phantom touch")
		}
		runtime.KeepAlive(n)
	}
	runtime.ReadMemStats(&b)
	t.Logf("windoor1117 empty_generations=1024 wall_ns=%d alloc=%d", time.Since(at).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
}
func TestBacklogWinDoor1117NativeSpan(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1117_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.SetWindowCache(32 << 20)
	s.writeBinaryManifests = true
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var bodies [][]byte
	for i, name := range names {
		raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus", name+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		raw = raw[:min(len(raw), 2<<20)]
		var buf bytes.Buffer
		z, e := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = z.Write(raw); e != nil {
			t.Fatal(e)
		}
		if e = z.Close(); e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, bytes.Clone(buf.Bytes()))
		if _, e = s.PutObject("b", fmt.Sprint(i), bodies[i], "", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	opt := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	rep, e := s.AuthorityOptimize(t.Context(), opt)
	if e != nil || rep.Failed != 0 {
		t.Fatal("authority", e, rep.Failed)
	}
	var errs = make(chan error, 4)
	var observed atomic.Bool
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 48; i++ {
				k := (g + i) % len(bodies)
				want := bodies[k]
				off := int64((i % 8) * 4096)
				n := int64(4096)
				if off+n > int64(len(want)) {
					errs <- fmt.Errorf("fixture length")
					return
				}
				_, sm, e := s.headServed("b", fmt.Sprint(k))
				if e != nil {
					errs <- e
					return
				}
				generation := s.win.Load()
				r := s.openServedReader(sm, byteRange{off, off + n - 1})
				var got []byte
				for {
					data, e := r.next()
					got = append(got, data...)
					if e == io.EOF {
						break
					}
					if e != nil {
						r.close()
						errs <- e
						return
					}
				}
				r.close()
				if !bytes.Equal(got, want[off:off+n]) {
					errs <- fmt.Errorf("range exact")
					return
				}
				if generation != nil && generation.door.Load() != nil {
					observed.Store(true)
				}
				if current := s.win.Load(); current != nil && current.door.Load() != nil {
					observed.Store(true)
				}
				if i%12 == 0 {
					s.purgeServingCaches()
				}
			}
		}(g)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	beforeProof := s.WindowCacheStats()
	cache := s.win.Load()
	doorUsed := cache != nil && cache.door.Load() != nil
	t.Logf("windoor1117 native ranges=192 preproof_window_stats=%+v door_used=%t", beforeProof, doorUsed)
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", v, e)
	}
	if !observed.Load() && !doorUsed {
		t.Fatal("expected actual span door use in at least one native generation")
	}
}
