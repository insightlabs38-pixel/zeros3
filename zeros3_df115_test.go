package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// df115PQ encodes a fixture with hard-codec replay admitted and returns the parsed recipe source and a getter.
func df115PQ(t *testing.T, name string) (data, raw []byte, get repPQGetter, lim repPQLimits) {
	t.Helper()
	mustOK(t, hcBrotliEnsureDict())
	data, err := os.ReadFile(filepath.Join("testdata", "p7", name))
	mustOK(t, err)
	lim = repStructuredParquetLimits()
	lim.Hard = true
	mem := map[repPQID][]byte{}
	raw, _, _, err = repPQEncode(bytes.NewReader(data), int64(len(data)), repPQOptions{Limits: lim, Target: 4 << 10}, func(_ string, id repPQID, b []byte) error {
		mem[id] = bytes.Clone(b)
		return nil
	})
	mustOK(t, err)
	get = func(id repPQID) ([]byte, error) {
		b, ok := mem[id]
		if !ok {
			t.Fatalf("missing component %x", id[:4])
		}
		return b, nil
	}
	return data, raw, get, lim
}

// The page memo (DF115): partial reads of hard-codec pages admit the rebuilt page to the read cache; later reads of
// the page copy it. Whole reads do not admit; the key binds the representation; a small budget evicts and stays exact.
func TestDF115PageMemo(t *testing.T) {
	for _, name := range []string{"pa_brotli.parquet", "pa_brotli_q6.parquet", "pa_lz4_raw.parquet"} {
		t.Run(name, func(t *testing.T) {
			data, raw, get, lim := df115PQ(t, name)
			rec, err := repPQParseRecipe(raw, lim)
			mustOK(t, err)
			hard := 0
			for i := range rec.Segs {
				if s := &rec.Segs[i]; (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard {
					hard++
				}
			}
			if hard == 0 {
				t.Fatal("fixture has no hard-codec page")
			}
			read := func(memo *repPQpageMemo, off, n int64) []byte {
				t.Helper()
				var out bytes.Buffer
				_, err := repPQdecodeRangeMemo(&out, rec, get, off, n, lim, memo)
				mustOK(t, err)
				if !bytes.Equal(out.Bytes(), data[off:off+n]) {
					t.Fatalf("range %d+%d differs", off, n)
				}
				return out.Bytes()
			}
			id := sha256.Sum256(raw)
			for _, workers := range []string{"1", "4"} {
				t.Setenv("ZEROS3_PQ_WORKERS", workers)
				cache := newRepReadCache(repReadCacheBytes)
				memo := &repPQpageMemo{cache: cache, id: id}
				read(memo, 0, int64(len(data)))
				if len(cache.derived) != 0 {
					t.Fatalf("workers %s: a whole read admitted %d pages", workers, len(cache.derived))
				}
				reads := 0
				for off := int64(0); off < int64(len(data)); off += 4096 {
					read(memo, off, min(4096, int64(len(data))-off))
					reads++
				}
				if n := len(cache.derived); n == 0 || n > hard {
					t.Fatalf("workers %s: %d pages admitted of %d hard pages", workers, n, hard)
				}
				if h := cache.hits.Load(); h == 0 {
					t.Fatalf("workers %s: %d serial reads never hit the memo", workers, reads)
				}
				// another representation never sees these pages
				other := &repPQpageMemo{cache: cache, id: sha256.Sum256(append(raw, 0))}
				for si := range rec.Segs {
					if other.get(si, rec.Segs[si].Total) != nil {
						t.Fatal("a page was served under another representation's digest")
					}
				}
			}
			// an entry of the wrong size is ignored, not served
			cache := newRepReadCache(repReadCacheBytes)
			memo := &repPQpageMemo{cache: cache, id: id}
			for si := range rec.Segs {
				if s := &rec.Segs[si]; (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard {
					memo.put(si, make([]byte, s.Total+1))
				}
			}
			read(memo, 1, int64(len(data))-2)
			// a budget below one page evicts everything and stays exact; concurrent readers share one memo
			for _, budget := range []int64{1 << 10, repReadCacheBytes} {
				memo := &repPQpageMemo{cache: newRepReadCache(budget), id: id}
				var wg sync.WaitGroup
				for g := 0; g < 8; g++ {
					wg.Add(1)
					go func(seed int64) {
						defer wg.Done()
						r := rand.New(rand.NewSource(seed))
						for i := 0; i < 24; i++ {
							off := r.Int63n(int64(len(data)) - 1)
							n := min(int64(1+r.Intn(16<<10)), int64(len(data))-off)
							var out bytes.Buffer
							if _, err := repPQdecodeRangeMemo(&out, rec, get, off, n, lim, memo); err != nil || !bytes.Equal(out.Bytes(), data[off:off+n]) {
								t.Errorf("budget %d: concurrent range %d+%d: %v", budget, off, n, err)
								return
							}
						}
					}(int64(g))
				}
				wg.Wait()
			}
		})
	}
}

// Native lifecycle (archive migration with hard codecs): serial and concurrent ranged reads through the store's read
// cache are exact and hit the page memo; reclaim, reopen and deep verify keep every object exact.
func TestAuthorityDF115HardPageMemo(t *testing.T) {
	l := hardLab(t)
	l.migrate(AuthPolicy{Strategy: "forced", AllowRep: true, MinSaving: -10, MinObject: 1, MinRepGroup: 1, HardCodecs: true})
	l.exact("df115-migrated")
	serial := func(stage string) {
		t.Helper()
		for key, want := range l.want {
			if !strings.HasSuffix(key, ".parquet") {
				continue
			}
			got := l.read(key, byteRange{0, 0}) // opens the root (and the read cache) before counting
			rc := l.s.rep.rc.Load()
			if rc == nil {
				t.Fatalf("%s: no read cache", stage)
			}
			h0 := rc.hits.Load()
			got = got[:0]
			for off := int64(0); off < int64(len(want)); off += 4096 {
				end := min(off+4096, int64(len(want)))
				got = append(got, l.read(key, byteRange{off, end - 1})...)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: %s serial 4 KiB reads differ", stage, key)
			}
			if rc.hits.Load() == h0 {
				t.Fatalf("%s: %s serial reads never hit the read cache", stage, key)
			}
			pages := 0
			rc.mu.Lock()
			for _, e := range rc.derived {
				if _, ok := e.v.([]byte); ok {
					pages++
				}
			}
			rc.mu.Unlock()
			if pages == 0 {
				t.Fatalf("%s: %s: no page entered the memo", stage, key)
			}
		}
	}
	serial("df115-serial")
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			r := rand.New(rand.NewSource(seed))
			for i := 0; i < 16; i++ {
				for key, want := range l.want {
					off := r.Int63n(int64(len(want)) - 1)
					end := min(off+int64(1+r.Intn(8<<10)), int64(len(want)))
					if got := l.read(key, byteRange{off, end - 1}); !bytes.Equal(got, want[off:end]) {
						t.Errorf("%s concurrent range %d-%d differs", key, off, end)
						return
					}
				}
			}
		}(int64(g))
	}
	wg.Wait()
	l.reclaim()
	l.exact("df115-reclaimed")
	l.close()
	l.open()
	serial("df115-reopened")
	l.verifyOK("df115-reopened")
}
