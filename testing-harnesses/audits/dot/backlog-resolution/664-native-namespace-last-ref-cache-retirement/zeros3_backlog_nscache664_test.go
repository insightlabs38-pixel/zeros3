package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func census661(c *nsPageCache, live uint64) (int64, int64, int) {
	var current, other int64
	var n int
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		for k, el := range sh.m {
			e := el.Value.(*nsCacheEntry)
			if k.gen == live {
				current += int64(len(e.data))
			} else {
				other += int64(len(e.data))
			}
			n++
		}
		sh.mu.Unlock()
	}
	return current, other, n
}
func TestBacklogNSCacheRetirement664(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_664_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	const keys = 8192
	for _, budget := range []string{"2", "32"} {
		t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", budget)
		for _, purge := range []bool{true} {
			t.Run(fmt.Sprintf("%s/%t", budget, purge), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
				body := func(i, epoch int) []byte { off := (i*353 + epoch*7919) % (len(raw) - 128); return raw[off : off+128] }
				expected := make([][]byte, keys)
				put := func(i, epoch int) {
					b := body(i, epoch)
					expected[i] = b
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				for i := 0; i < keys; i++ {
					put(i, 0)
				}
				if e = s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				for epoch := 1; epoch <= 8; epoch++ {
					s.mu.Lock()
					old := s.ns.gen
					if old == nil {
						t.Fatal("native generation")
					}
					old.acquire()
					oldTable := s.ns.obj
					s.mu.Unlock()
					// Pin old immutable reader and its exact named root through ordinary swaps.
					index := (epoch * 317) % keys
					before, e := objFromBase(oldTable, nsKey("b", key(index)))
					if e != nil || before == nil {
						t.Fatal("old root", e)
					}
					for j := 0; j < 128; j++ {
						put((index+j)%keys, epoch)
					}
					start := time.Now()
					if e = s.nsConsolidate(true); e != nil {
						t.Fatal(e)
					}
					pub := time.Since(start)
					s.mu.Lock()
					current := s.ns.gen
					s.mu.Unlock()
					if current.id == old.id || old.refs.Load() != 1 {
						t.Fatal("old live ref", old.refs.Load())
					}
					pinned, e := objFromBase(oldTable, nsKey("b", key(index)))
					if e != nil || pinned == nil || pinned.manifestUUID != before.manifestUUID || pinned.manifestSHA256 != before.manifestSHA256 {
						t.Fatal("pinned old identity", e)
					}
					// Current body remains exact independently of page/cache policy.
					ent, m, e := s.headServed("b", key(index))
					if e != nil || ent.manifestUUID == before.manifestUUID {
						t.Fatal("new root", e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, expected[index]) {
						t.Fatal("current exact bytes", e)
					}
					// Concurrent current lookups race the last old-reference drop;
					// no old reader can be invalidated while its reference is held.
					cur0, stale0, n0 := census661(s.ns.cache, current.id)
					var wg sync.WaitGroup
					var gate chan struct{} = make(chan struct{})
					errs := make([]error, 8)
					for j := range errs {
						wg.Add(1)
						go func(j int) {
							defer wg.Done()
							<-gate
							idx := (index + j*17) % keys
							v, e := s.lookupObject("b", key(idx))
							if e != nil || v == nil || v.size != int64(len(expected[idx])) {
								errs[j] = fmt.Errorf("native concurrent lookup %d %v", idx, e)
							}
						}(j)
					}
					// Test other-live cache exact on a distinct controlled generation
					// elsewhere; current readers may insert pages here.
					close(gate)
					start = time.Now()
					old.release()
					prune := time.Since(start)
					if old.refs.Load() != 0 {
						t.Fatal("final native ref")
					}
					wg.Wait()
					for _, e := range errs {
						if e != nil {
							t.Fatal(e)
						}
					}
					cur1, stale1, n1 := census661(s.ns.cache, current.id)
					if stale1 != 0 {
						t.Fatal("obsolete cache remains", stale1)
					}
					if cur1 < cur0 {
						t.Fatal("current cache unexpectedly removed", cur0, cur1)
					}
					freed, count := stale0-stale1, n0-n1
					if freed <= 0 {
						t.Fatal("no actual old cached bytes")
					}

					beforeReads := current.reads.Load()
					for i := 0; i < 1024; i++ {
						idx := (i*97 + index) % keys
						v, e := s.lookupObject("b", key(idx))
						if e != nil || v == nil || v.size != int64(len(expected[idx])) {
							t.Fatal("native current root", e)
						}
					}
					t.Logf("retire_cache budget=%s purge=%t epoch=%d live_bytes=%d other_before=%d other_after=%d freed=%d net_pages=%d scan=%s publish=%s current_reads=%d", budget, purge, epoch, cur1, stale0, stale1, freed, count, prune, pub, current.reads.Load()-beforeReads)
				}
				for i := 0; i < keys; i += 17 {
					ent, m, e := s.headServed("b", key(i))
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || sha256.Sum256(got) != sha256.Sum256(expected[i]) {
						t.Fatal("current source proof", e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native full deep", e, v.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				v, e = s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native reopen deep", e, v.Issues)
				}
			})
		}
	}
}

func TestBacklogNSCacheNoPinSwap664(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	put := func(i, j int) {
		b := []byte(fmt.Sprintf("generation %d key %d", j, i))
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("k/%d", i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 4096; i++ {
		put(i, 0)
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for j := 1; j <= 6; j++ {
		s.mu.Lock()
		old := s.ns.gen
		s.mu.Unlock()
		for i := 0; i < 128; i++ {
			put(i, j)
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		s.mu.Lock()
		current := s.ns.gen
		s.mu.Unlock()
		if old.refs.Load() != 0 {
			t.Fatal("unexpected retained old reference")
		}
		_, stale, _ := census661(s.ns.cache, current.id)
		if stale != 0 {
			t.Fatal("swap final-release path retained cache", stale)
		}
		for i := 0; i < 128; i++ {
			ent, m, e := s.headServed("b", fmt.Sprintf("k/%d", i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(got, []byte(fmt.Sprintf("generation %d key %d", j, i))) {
				t.Fatal("native current proof", e)
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}

func TestBacklogNSCacheRetireScale664(t *testing.T) {
	// Controlled cache geometry, not a disk workload. Shared immutable byte
	// slice keeps actual memory small while exercising exact hashmap/list size.
	for _, n := range []int{2048, 16384} {
		c := &nsPageCache{limit: int64(n) * 4096 / 8}
		data := bytes.Repeat([]byte{19}, 4096)
		for i := 0; i < n; i++ {
			c.put(nsPageKey{gen: uint64(i%8 + 1), page: uint32(i / 8), hist: i%2 == 1}, data)
		}
		live, other, count := census661(c, 1)
		if count != n || live != int64(n/8)*4096 || other != int64(7*n/8)*4096 {
			t.Fatal("controlled geometry", live, other, count)
		}
		start := time.Now()
		c.dropGeneration(1)
		wall := time.Since(start)
		l, o, cnt := census661(c, 1)
		if l != 0 || o != other || cnt != 7*n/8 {
			t.Fatal("exact unrelated cache retained", l, o, cnt)
		}
		for i := 0; i < n; i++ {
			key := nsPageKey{gen: uint64(i%8 + 1), page: uint32(i / 8), hist: i%2 == 1}
			b := c.get(key)
			if (i%8 == 0 && b != nil) || (i%8 != 0 && !bytes.Equal(b, data)) {
				t.Fatal("exact cache membership", i)
			}
		}
		t.Logf("retirement_scale entries=%d retired=%d scan=%s", n, n/8, wall)
	}
}
