package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Test-only bounded admission on the native verified page cache. A count
// changes only cache policy; every miss still executes original readPage.
type freq998 struct {
	key   nsPageKey
	count uint8
}
type sketch998 struct {
	slots [16][64]freq998
	epoch [16]int
}

func shard998(k nsPageKey) int {
	h := k.gen*0x9e3779b97f4a7c15 + uint64(k.page)*0xff51afd7ed558ccd
	if k.hist {
		h ^= 0xc4ceb9fe1a85ec53
	}
	return int((h >> 32) % 16)
}
func slot998(k nsPageKey) int {
	h := k.gen*0x9e3779b97f4a7c15 + uint64(k.page)*0xff51afd7ed558ccd
	h ^= h >> 29
	return int(h % 64)
}
func (f *sketch998) note(k nsPageKey) uint8 {
	sh := shard998(k)
	f.epoch[sh]++
	if f.epoch[sh]%128 == 0 {
		for i := range f.slots[sh] {
			f.slots[sh][i].count /= 2
		}
	}
	s := &f.slots[sh][slot998(k)]
	if s.key != k {
		*s = freq998{key: k, count: 1}
	} else if s.count < 15 {
		s.count++
	}
	return s.count
}
func (f *sketch998) score(k nsPageKey) uint8 {
	s := f.slots[shard998(k)][slot998(k)]
	if s.key == k {
		return s.count
	}
	return 0
}
func cpu998() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func page998(tab *nsTable, i int, sk *sketch998) ([]byte, error) {
	if sk == nil {
		return tab.page(i)
	}
	g := tab.g
	k := nsPageKey{g.id, uint32(i), tab.hist}
	score := sk.note(k)
	if b := g.cache.get(k); b != nil {
		return b, nil
	}
	b, e := tab.readPage(i, nil)
	if e != nil {
		return nil, e
	}
	g.reads.Add(1)
	if int64(len(b)) > g.cache.limit {
		return b, nil
	}
	sh := g.cache.shard(k)
	sh.mu.Lock()
	admit := sh.bytes+int64(len(b)) <= g.cache.limit
	if !admit {
		if v := sh.lru.Back(); v != nil {
			admit = score > sk.score(v.Value.(*nsCacheEntry).key)
		}
	}
	sh.mu.Unlock()
	if admit {
		g.cache.put(k, b)
	}
	return b, nil
}
func TestBacklogNSCache998(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_998_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 16384
	for i := range keys {
		key := fmt.Sprintf("family/%04d/item/%06d", i/128, i)
		off := (i % 512) * 353
		b := raw[off : off+128]
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("source", e, vr.Issues)
	}
	s.mu.Lock()
	g := s.ns.gen
	g.acquire()
	s.mu.Unlock()
	defer g.release()
	base, _ := g.tables()
	n := base.pages()
	if n < 64 {
		t.Fatal("not wide", n)
	}
	dig := make([][32]byte, n)
	var total int64
	for i := range n {
		b, e := base.readPage(i, nil)
		if e != nil {
			t.Fatal(e)
		}
		dig[i] = sha256.Sum256(b)
		total += int64(len(b))
	}
	t.Logf("page998 pages=%d actual_raw_bytes=%d native_gen=%d", n, total, g.id)
	for _, budget := range []int64{512 << 10, 1 << 20, 2 << 20} {
		for pattern := range 4 {
			rng := rand.New(rand.NewSource(998 + int64(pattern)))
			seq := make([]int, 4096)
			for i := range seq {
				switch pattern {
				case 0:
					seq[i] = i % n
				case 1:
					seq[i] = rng.Intn(n)
				case 2:
					if rng.Intn(10) < 8 {
						seq[i] = rng.Intn(n / 5)
					} else {
						seq[i] = rng.Intn(n)
					}
				case 3:
					if rng.Intn(10) < 8 {
						off := 0
						if i >= len(seq)/2 {
							off = n / 2
						}
						seq[i] = off + rng.Intn(n/5)
					} else {
						seq[i] = rng.Intn(n)
					}
				}
			}
			for trial := 0; trial < 4; trial++ {
				for j := range 2 {
					arm := (trial + j) % 2
					copyGen := &nsGen{f: g.f, id: g.id, strs: g.strs, cache: &nsPageCache{limit: budget / 16}}
					tab := &nsTable{g: copyGen, dir: base.dir}
					var sk *sketch998
					if arm == 1 {
						sk = new(sketch998)
						copyGen.cache.limit = (budget - int64(unsafe.Sizeof(*sk))) / 16
					}
					runtime.GC()
					var ma, mb runtime.MemStats
					runtime.ReadMemStats(&ma)
					cpu, at := cpu998(), time.Now()
					for _, i := range seq {
						b, e := page998(tab, i, sk)
						if e != nil || sha256.Sum256(b) != dig[i] {
							t.Fatal("exact native verified page", i, e)
						}
					}
					used, wall := cpu998()-cpu, time.Since(at)
					runtime.ReadMemStats(&mb)
					var retained int64
					for i := range copyGen.cache.shards {
						retained += copyGen.cache.shards[i].bytes
					}
					t.Logf("page998 budget=%d pattern=%d trial=%d arm=%d gets=%d misses=%d cpu_ns=%d wall_ns=%d alloc=%d retained=%d sketch_bytes=%d", budget, pattern, trial, arm, len(seq), copyGen.reads.Load(), used, wall.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, retained, func() uintptr {
						if sk == nil {
							return 0
						}
						return unsafe.Sizeof(*sk)
					}())
				}
			}
		}
	}
}
