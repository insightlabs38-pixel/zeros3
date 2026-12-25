package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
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
func drop661(c *nsPageCache, g *nsGen) (int64, int) {
	if g.refs.Load() != 0 {
		panic("test-only retirement requires last native reference")
	}
	var freed int64
	var n int
	for i := range c.shards {
		sh := &c.shards[i]
		sh.mu.Lock()
		for k, el := range sh.m {
			if k.gen != g.id {
				continue
			}
			e := sh.lru.Remove(el).(*nsCacheEntry)
			delete(sh.m, k)
			size := int64(len(e.data))
			sh.bytes -= size
			freed += size
			n++
		}
		sh.mu.Unlock()
	}
	return freed, n
}
func TestBacklogNSCacheRetirement661(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_661_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	const keys = 8192
	for _, budget := range []string{"2", "32"} {
		t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", budget)
		for _, purge := range []bool{false, true} {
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
					old.release()
					if old.refs.Load() != 0 {
						t.Fatal("last native ref")
					}
					cur0, stale0, n0 := census661(s.ns.cache, current.id)
					start = time.Now()
					var freed int64
					var count int
					if purge {
						freed, count = drop661(s.ns.cache, old)
					}
					prune := time.Since(start)
					cur1, stale1, n1 := census661(s.ns.cache, current.id)
					if cur0 != cur1 || stale0-stale1 != freed || n0-n1 != count {
						t.Fatal("other live cache untouched")
					}
					beforeReads := current.reads.Load()
					for i := 0; i < 1024; i++ {
						idx := (i*97 + index) % keys
						v, e := s.lookupObject("b", key(idx))
						if e != nil || v == nil || v.size != int64(len(expected[idx])) {
							t.Fatal("native current root", e)
						}
					}
					t.Logf("retire_cache budget=%s purge=%t epoch=%d live_bytes=%d other_before=%d other_after=%d freed=%d pages=%d scan=%s publish=%s current_reads=%d", budget, purge, epoch, cur1, stale0, stale1, freed, count, prune, pub, current.reads.Load()-beforeReads)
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
