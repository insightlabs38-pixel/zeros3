package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"testing"
)

// Private to a replay worker. Entries own only the exact checked prefix and
// immutable flattened tables, not the compressed payload or predictor.
type l46PrefixEntry struct {
	cfg  byte
	head []byte
	c    ncNumcore_nrcCfg
	flat [][ncNumcore_ransM]uint32
}

type l46PrefixCache struct {
	entries      []l46PrefixEntry
	hits, misses int
}

func l46NewPrefixCache(capacity int) *l46PrefixCache {
	return &l46PrefixCache{entries: make([]l46PrefixEntry, 0, capacity)}
}

func (cache *l46PrefixCache) decode(d ncNumcoreDType, payload, pred []byte, n int) ([]byte, error) {
	if len(payload) < 2 || len(pred) != n*d.Width() {
		return nil, ncNumcoreErrCorrupt
	}
	for i, e := range cache.entries {
		// The native prefix parser is deterministic for a fixed cfg and bytes.
		// The second byte is frame-local and deliberately not part of the key.
		if payload[0] != e.cfg || !bytes.HasPrefix(payload[2:], e.head) {
			continue
		}
		cache.hits++
		copy(cache.entries[1:i+1], cache.entries[:i])
		cache.entries[0] = e
		return l46NRCDecodeFlat(d, payload[2+len(e.head):], pred, n, e.c, int(payload[1]), e.flat)
	}
	cache.misses++
	r, err := l46Prepare(payload)
	if err != nil {
		return nil, err
	}
	out, err := l46NRCDecodeFlat(d, r.stream, pred, n, r.c, int(payload[1]), r.flat)
	if err != nil || cap(cache.entries) == 0 {
		return out, err
	}
	e := l46PrefixEntry{payload[0], bytes.Clone(payload[2 : len(payload)-len(r.stream)]), r.c, r.flat}
	if len(cache.entries) < cap(cache.entries) {
		cache.entries = cache.entries[:len(cache.entries)+1]
	}
	copy(cache.entries[1:], cache.entries)
	cache.entries[0] = e
	return out, nil
}

type l46CacheJob struct {
	d                  ncNumcoreDType
	pred, res, payload []byte
}

func l46CacheJobs(t testing.TB, width int) []l46CacheJob {
	t.Helper()
	_, held := l46Pairs(t, os.Getenv("LR46_CORPUS"))
	out := make([]l46CacheJob, 0, 64)
	for step := 0; len(out) < 64; step++ {
		before := len(out)
		for _, p := range held {
			if p.tech != "smol-tuned" && p.tech != "pythia-near" {
				continue
			}
			i := step * width
			if i+width > len(p.left) {
				continue
			}
			pred := p.left[i : i+width]
			res := ncNumcoreMakeResidual(ncNumcoreRKey, p.d.Width(), p.right[i:i+width], pred)
			payload := ncNumcoreNRCEncode(p.d, res, pred)
			if len(payload) < 2 {
				t.Fatal("no encoded payload")
			}
			out = append(out, l46CacheJob{p.d, pred, res, payload})
			if len(out) == 64 {
				break
			}
		}
		if len(out) == before {
			t.Fatalf("too few windows for width %d", width)
		}
	}
	return out
}
func l46CacheTrace(kind string) []int {
	const count = 1024
	rr := rand.New(rand.NewSource(1827065))
	out := make([]int, count)
	for i := range out {
		switch kind {
		case "hot4":
			out[i] = rr.Intn(4)
		case "shifted4":
			out[i] = ((i/64)%16)*4 + rr.Intn(4)
		case "hot16":
			out[i] = rr.Intn(16)
		case "sweep64":
			out[i] = i % 64
		case "mixed":
			out[i] = i % 64
			if rr.Intn(10) < 8 {
				out[i] = rr.Intn(4)
			}
		}
	}
	return out
}
func TestLR46NativePrefixCache(t *testing.T) {
	jobs := l46CacheJobs(t, 4096)
	for _, cap := range []int{1, 4, 16} {
		for _, kind := range []string{"hot4", "shifted4", "hot16", "sweep64", "mixed"} {
			cache := l46NewPrefixCache(cap)
			for _, i := range l46CacheTrace(kind) {
				g := jobs[i]
				out, e := cache.decode(g.d, g.payload, g.pred, len(g.pred)/g.d.Width())
				if e != nil || !bytes.Equal(out, g.res) {
					t.Fatalf("%s %d %v", kind, i, e)
				}
			}
			var bytes int
			for _, e := range cache.entries {
				bytes += len(e.head) + len(e.flat)*ncNumcore_ransM*4
			}
			fmt.Printf("l46-cache capacity=%d trace=%s hits=%d misses=%d live_table_and_header_bytes=%d\n", cap, kind, cache.hits, cache.misses, bytes)
		}
	}
	g := jobs[0]
	cache := l46NewPrefixCache(4)
	n := len(g.pred) / g.d.Width()
	if _, e := cache.decode(g.d, g.payload, g.pred, n); e != nil {
		t.Fatal(e)
	}
	p := append([]byte(nil), g.payload...)
	for i := 0; i < len(g.payload); i++ {
		w, e1 := ncNumcoreNRCDecode(g.d, g.payload[:i], g.pred, n)
		x, e2 := cache.decode(g.d, g.payload[:i], g.pred, n)
		if (e1 == nil) != (e2 == nil) || !bytes.Equal(w, x) {
			t.Fatalf("truncate %d %v %v", i, e1, e2)
		}
	}
	for i := range p {
		p[i] ^= 1
		w, e1 := ncNumcoreNRCDecode(g.d, p, g.pred, n)
		x, e2 := cache.decode(g.d, p, g.pred, n)
		if (e1 == nil) != (e2 == nil) || !bytes.Equal(w, x) {
			t.Fatalf("mutation %d %v %v", i, e1, e2)
		}
		p[i] ^= 1
	}
}
func TestLR46SharedPrepareConcurrent(t *testing.T) {
	g := l46CacheJobs(t, 4096)[0]
	r, e := l46Prepare(g.payload)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 150 {
				out, e := l46NRCDecodeFlat(g.d, r.stream, g.pred, len(g.pred)/g.d.Width(), r.c, r.eb, r.flat)
				if e != nil || !bytes.Equal(out, g.res) {
					t.Errorf("concurrent replay: %v", e)
					return
				}
			}
		})
	}
	wg.Wait()
}
func BenchmarkLR46PrefixCache(b *testing.B) {
	jobs := l46CacheJobs(b, 4096)
	for _, kind := range []string{"hot4", "shifted4", "hot16", "sweep64", "mixed"} {
		trace := l46CacheTrace(kind)
		for _, cap := range []int{0, 1, 4, 16} {
			b.Run(fmt.Sprintf("%s/%d", kind, cap), func(b *testing.B) {
				cache := l46NewPrefixCache(cap)
				b.ReportAllocs()
				b.SetBytes(4096)
				j := 0
				for b.Loop() {
					g := jobs[trace[j%len(trace)]]
					j++
					var x []byte
					var e error
					if cap == 0 {
						x, e = ncNumcoreNRCDecode(g.d, g.payload, g.pred, len(g.pred)/g.d.Width())
					} else {
						x, e = cache.decode(g.d, g.payload, g.pred, len(g.pred)/g.d.Width())
					}
					if e != nil || !bytes.Equal(x, g.res) {
						b.Fatal(e)
					}
				}
				if cap != 0 {
					b.ReportMetric(100*float64(cache.hits)/float64(j), "hit%")
				}
			})
		}
	}
}
