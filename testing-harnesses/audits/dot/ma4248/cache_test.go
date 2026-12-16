package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
)

func TestMA4248Admission(t *testing.T) {
	const capacity = 64 << 10
	const tries = 256
	for _, n := range []int{capacity - 129, capacity - 128, capacity - 127, 4 * capacity} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			data := bytes.Repeat([]byte{3}, n)
			k := sha256.Sum256(data)
			tag := [32]byte{9}
			a, b := newChunkCache(chunkCacheShards*capacity), newChunkCache(chunkCacheShards*capacity)
			a.retired, b.retired = &retireLog{}, &retireLog{}
			for _, c := range []*chunkCache{a, b} {
				c.retired.note(tag)
			}
			call := []func(*chunkCache, *[32]byte, []byte, uint64, [32]byte, uint64){(*chunkCache).ma4248Incumbent, (*chunkCache).offerAs}
			var alloc [2]uint64
			for arm, c := range []*chunkCache{a, b} {
				f := call[arm]
				f(c, &k, data, 0, tag, 7)
				f(c, &k, data, 0, tag, 7)
				if c.retired.st.refused.Load() != 1 || c.stats().Entries != 0 {
					t.Fatal("retired tag not refused", arm)
				}
				c.purge()
				f(c, &k, data, 0, [32]byte{}, 8)
				f(c, &k, data, 0, [32]byte{}, 8)
				if c.stats().StaleDrop != 1 || c.stats().Entries != 0 {
					t.Fatal("stale epoch changed", arm)
				}
				c.purge()
				epoch := c.epoch.Load()
				f(c, &k, data, epoch, [32]byte{}, 8)
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				for range tries {
					f(c, &k, data, epoch, [32]byte{}, 8)
				}
				runtime.ReadMemStats(&y)
				alloc[arm] = y.TotalAlloc - x.TotalAlloc
			}
			if a.stats() != b.stats() {
				t.Fatal("cache state mismatch", a.stats(), b.stats())
			}
			if n+128 <= capacity {
				want := bytes.Clone(data)
				data[0] ^= 0xff
				av, aa := a.get(&k)
				bv, bb := b.get(&k)
				if !aa || !bb || !bytes.Equal(av, want) || !bytes.Equal(bv, want) {
					t.Fatal("eligible copy ownership changed")
				}
			} else {
				if st := b.stats(); st.Entries != 0 || st.Admits != 0 {
					t.Fatal("oversized entry stored", st)
				}
				if alloc[0] < uint64(n*tries) || alloc[1]+uint64(n*tries/2) > alloc[0] {
					t.Fatal("discarded copies still present", alloc)
				}
			}
			t.Logf("MA4248 offer exact: bytes=%d incumbent_alloc=%d candidate_alloc=%d", n, alloc[0], alloc[1])
		})
	}
}

func TestMA4248SignedReal(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "1")
	g1CDCSpecific(t, "oversized verified-cache candidate")
	for _, lay := range []p2Layout{p2Layouts()[0], p2Layouts()[2]} {
		t.Run(lay.name, func(t *testing.T) {
			fin := lay.setup(t)
			e := p2New(t)
			body := genRandomBytes(823, 2_000_000)
			_, err := e.s.PutObject("b", "k", body, "", nil)
			mustOK(t, err)
			if fin != nil {
				fin(t, e)
			}
			_, man, err := e.s.HeadObject("b", "k")
			mustOK(t, err)
			var off int64
			for _, c := range man.Chunks {
				end := off + c.Length
				if c.Length+128 > 64<<10 && c.Length <= chunkCacheAdmitMaxRange {
					k := chunkSumHex(t, c.SHA256)
					for i := 0; i < 12; i++ {
						code, _, got := e.rangeGet("k", off, end-1)
						if code != 206 || !bytes.Equal(got, body[off:end]) {
							t.Fatal("signed sealed/loose changed", code, i)
						}
					}
					if _, ok := e.s.ccache.get(&k); ok {
						t.Fatal("oversized real chunk cached")
					}
					t.Logf("MA4248 signed exact layout=%s record_bytes=%d", lay.name, c.Length)
					return
				}
				off = end
			}
			t.Fatal("holdout has no actual oversized verified-cache record")
		})
	}
}
