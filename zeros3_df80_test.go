package main

import (
	"bytes"
	"errors"
	"io"
	"math/bits"
	"math/rand/v2"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// DF80: pipelined scan windows, concurrent recall, demand fan-out slots and
// sequential read-ahead for cached readers (section 13g).

func df80RemotePack(t *testing.T, s *Store) packInfo {
	t.Helper()
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			return p
		}
	}
	t.Fatal("no remote pack")
	return packInfo{}
}

// df80Ref reads a pack whole through the cached path (the reference bytes).
func df80Ref(t *testing.T, p packInfo) []byte {
	t.Helper()
	f, err := openPack(p.path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ref := make([]byte, p.size)
	if _, err := f.ReadAt(ref, 0); err != nil {
		t.Fatal(err)
	}
	return ref
}

func df80Idle(t *testing.T, rs *remoteStore) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for (len(rs.sem) != 0 || len(rs.bg) != 0 || rs.ahead.Load() != 0 || remoteScanHeld.Load() != 0) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(rs.sem) != 0 || len(rs.bg) != 0 || rs.ahead.Load() != 0 || remoteScanHeld.Load() != 0 {
		t.Fatalf("held after the reads: %d fan-out slots, %d background slots, %d prefetch bytes, %d window bytes",
			len(rs.sem), len(rs.bg), rs.ahead.Load(), remoteScanHeld.Load())
	}
}

// A pipelined scan reads exactly what the cached path reads, fetches every
// byte once, holds no more windows than its depth and the process budget, and
// a slow reader keeps about its current window and one finished next one.
func TestDF80ScanPipelineExactBounded(t *testing.T) {
	for _, depth := range []int{2, 4} {
		for _, slow := range []bool{false, true} {
			name := map[int]string{2: "depth2", 4: "depth4"}[depth] + map[bool]string{false: "/fast", true: "/slow"}[slow]
			t.Run(name, func(t *testing.T) {
				oldW, oldD := remoteScanWindow, remoteScanDepth
				remoteScanWindow, remoteScanDepth = 128<<10, depth
				t.Cleanup(func() { remoteScanWindow, remoteScanDepth = oldW, oldD })
				s, _, _, _, rs := df55Offloaded(t, 2, 2_500_000)
				p := df80RemotePack(t, s)
				ref := df80Ref(t, p)
				before := rs.snapshot()
				f, err := openPackScan(p.path)
				if err != nil {
					t.Fatal(err)
				}
				var got bytes.Buffer
				buf := make([]byte, 16<<10)
				maxWins, lateWins, lateSum, lateN := 0, 0, 0, 0
				for {
					n, err := f.Read(buf[:1+(got.Len()*7)%len(buf)])
					got.Write(buf[:n])
					maxWins = max(maxWins, len(f.wins))
					if got.Len() > len(ref)/2 {
						lateWins = max(lateWins, len(f.wins))
						lateSum, lateN = lateSum+len(f.wins), lateN+1
					}
					if held := remoteScanHeld.Load(); held > remoteScanBudget {
						t.Fatalf("%d window bytes held, budget %d", held, remoteScanBudget)
					}
					if err == io.EOF {
						break
					}
					if err != nil {
						t.Fatal(err)
					}
					if slow {
						time.Sleep(time.Millisecond)
					}
				}
				f.Close()
				if !bytes.Equal(got.Bytes(), ref) {
					t.Fatal("pipelined scan differs from the pack")
				}
				d := remoteStatsDelta(rs.snapshot(), before)
				t.Logf("%s: %d bytes, %d GETs, %d GET bytes, max %d windows (%d late)", name, p.size, d.Gets, d.GetBytes, maxWins, lateWins)
				if d.GetBytes > p.size {
					t.Fatalf("scan fetched %d bytes of a %d byte pack", d.GetBytes, p.size)
				}
				if maxWins > depth {
					t.Fatalf("%d windows held at depth %d", maxWins, depth)
				}
				// A slow reader holds its current window and one finished next
				// one; a third may start while the next is still arriving.
				if slow && float64(lateSum) > 2.5*float64(lateN) {
					t.Fatalf("a slow reader held %.2f windows on average", float64(lateSum)/float64(lateN))
				}
				df80Idle(t, rs)
			})
		}
	}
}

// Concurrent recall is exact; a filesystem with room for one pack at a time
// narrows it to serial instead of failing it; one with room for none fails it
// with ENOSPC before anything is published.
func TestDF80RecallConcurrentAndSpace(t *testing.T) {
	for _, c := range []struct {
		name  string
		packs int
		room  float64 // free space above the floor, in largest packs (0: real statfs)
	}{{"serial", 1, 0}, {"x4", 4, 0}, {"x4-room-for-one", 4, 1.5}, {"x4-no-room", 4, 0.5}} {
		t.Run(c.name, func(t *testing.T) {
			old := remoteRecallPacks
			remoteRecallPacks = c.packs
			t.Cleanup(func() { remoteRecallPacks = old })
			s, dir, bodies, _, rs := df55Offloaded(t, 8, 2_500_000)
			packs, _ := df55RemotePacks(s)
			if packs < 2 {
				t.Fatalf("%d remote packs", packs)
			}
			if c.room > 0 {
				var big int64
				for _, p := range s.packSnap().packs {
					big = max(big, p.size)
				}
				floor := int64(64 << 20)
				oldF, oldS := s.space.floor, s.space.statfs
				s.space.floor = floor
				s.space.statfs = func(string) (int64, int64, error) { return floor + int64(c.room*float64(big)), 1 << 40, nil }
				t.Cleanup(func() { s.space.floor, s.space.statfs = oldF, oldS })
			}
			_, err := s.remoteRecall(nil, true)
			if rerr := s.reloadPacks(); rerr != nil {
				t.Fatal(rerr)
			}
			left, _ := df55RemotePacks(s)
			if c.room > 0 && c.room < 1 {
				if !errors.Is(err, syscall.ENOSPC) || left != packs {
					t.Fatalf("no room: recall %v, %d of %d packs left remote", err, left, packs)
				}
			} else if err != nil || left != 0 {
				t.Fatalf("recall: %v, %d packs left remote", err, left)
			}
			tmp, _ := filepath.Glob(filepath.Join(tierTmpDir(dir, tierCold), "recall-*.tmp"))
			if len(tmp) != 0 {
				t.Fatalf("recall left %v", tmp)
			}
			df22ReadAll(t, s, bodies)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %+v %v", res, err)
			}
			df80Idle(t, rs)
		})
	}
}

// Speculative requests (prefetch fills, scan windows) never take the fan-out
// slots kept for demand: with every background slot held, a demand miss is
// still served and a prefetch waits; releasing the slots lets it finish.
func TestDF80DemandSlots(t *testing.T) {
	s, _, bodies, _, rs := df55Offloaded(t, 2, 2_500_000)
	p := df80RemotePack(t, s)
	b := remoteBodyAt(p.path)
	if cap(rs.bg) != max(1, remoteFanout-remoteDemandSlots) || cap(rs.bg) >= cap(rs.sem) {
		t.Fatalf("background slots %d of %d", cap(rs.bg), cap(rs.sem))
	}
	for range cap(rs.bg) {
		rs.bg <- struct{}{}
	}
	before := rs.snapshot()
	key, size := b.side.Key, b.side.ObjectSize
	rs.prefetch(key, size, [][2]int64{{0, 64 << 10}})
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 4096)
		done <- rs.readAt(key, size, buf, size/2, true)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a demand read waited behind held background slots")
	}
	time.Sleep(50 * time.Millisecond)
	if d := remoteStatsDelta(rs.snapshot(), before); d.Gets != 1 {
		t.Fatalf("%d GETs with every background slot held, want the demand read's 1", d.Gets)
	}
	for range cap(rs.bg) {
		<-rs.bg
	}
	df80Idle(t, rs)
	if d := remoteStatsDelta(rs.snapshot(), before); d.Gets != 2 {
		t.Fatalf("%d GETs after the background slots were released, want 2", d.Gets)
	}
	df22ReadAll(t, s, bodies)
}

// Sequential cached reads that no planner covers are read ahead of: exact,
// far fewer GETs, little overfetch; random reads never start a stream; a deep
// verify whose pack stream outgrew the caches no longer refetches record by
// record; the control (remoteReadahead off) keeps the old behaviour.
func TestDF80Readahead(t *testing.T) {
	t.Run("sequential", func(t *testing.T) {
		// The overfetch bound is read-ahead's own. A loaded host also makes demand reads hedge late fills (DF98),
		// which duplicates bytes on purpose under its own budget and tests; keep that out of this count.
		oldHedge := remoteHedge
		remoteHedge = false
		t.Cleanup(func() { remoteHedge = oldHedge })
		gets := map[bool]int64{}
		for _, on := range []bool{false, true} {
			old := remoteReadahead
			remoteReadahead = on
			s, _, _, _, rs := df55Offloaded(t, 2, 2_500_000)
			p := df80RemotePack(t, s)
			b := remoteBodyAt(p.path)
			key, size := b.side.Key, b.side.ObjectSize
			ref := make([]byte, size)
			if err := rs.readAt(key, size, ref, 0, false); err != nil {
				t.Fatal(err)
			}
			before := rs.snapshot()
			const rec = 40 << 10
			for off := int64(0); off < size; off += rec {
				buf := make([]byte, min(rec, size-off))
				if err := rs.readAt(key, size, buf, off, true); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(buf, ref[off:off+int64(len(buf))]) {
					t.Fatalf("readahead %v: bytes at %d differ", on, off)
				}
			}
			df80Idle(t, rs)
			d := remoteStatsDelta(rs.snapshot(), before)
			gets[on] = d.Gets
			t.Logf("readahead %v: %d bytes, %d GETs, %d GET bytes, %d windows", on, size, d.Gets, d.GetBytes, rs.stats.Readaheads.Load())
			if d.GetBytes > size+remotePageBytes {
				t.Fatalf("readahead %v: %d bytes fetched for %d", on, d.GetBytes, size)
			}
			remoteReadahead = old
		}
		if gets[true]*3 > gets[false] {
			t.Fatalf("sequential GETs: %d with read-ahead, %d without", gets[true], gets[false])
		}
	})
	t.Run("random", func(t *testing.T) {
		s, _, _, _, rs := df55Offloaded(t, 2, 2_500_000)
		b := remoteBodyAt(df80RemotePack(t, s).path)
		key, size := b.side.Key, b.side.ObjectSize
		rng := rand.New(rand.NewPCG(80, 1))
		buf := make([]byte, 4096)
		for range 200 {
			if err := rs.readAt(key, size, buf, rng.Int64N(size-4096), true); err != nil {
				t.Fatal(err)
			}
		}
		if n := rs.stats.Readaheads.Load(); n != 0 {
			t.Fatalf("%d read-ahead windows for random reads", n)
		}
		if n := rs.stats.PrefetchPages.Load(); n != 0 {
			t.Fatalf("%d pages prefetched for random reads", n)
		}
	})
	t.Run("deep-verify-small-cache", func(t *testing.T) {
		oldC, oldD := remoteCacheBytes, remoteDiskCacheBytes
		remoteCacheBytes, remoteDiskCacheBytes = 4<<20, 0
		t.Cleanup(func() { remoteCacheBytes, remoteDiskCacheBytes = oldC, oldD })
		gets := map[bool]int64{}
		for _, on := range []bool{false, true} {
			old := remoteReadahead
			remoteReadahead = on
			s, _, bodies, _, rs := df55Offloaded(t, 6, 2_500_000)
			before := rs.snapshot()
			res, err := s.Verify(true)
			if err != nil || !res.OK() || res.ChunksChecked == 0 {
				t.Fatalf("deep verify: %+v %v", res, err)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			gets[on] = d.Gets
			_, rbytes := df55RemotePacks(s)
			t.Logf("readahead %v: %d remote bytes, %d GETs, %d GET bytes", on, rbytes, d.Gets, d.GetBytes)
			df80Idle(t, rs)
			df22ReadAll(t, s, bodies)
			df80Idle(t, rs) // nothing in flight reads the tunables restored below
			remoteReadahead = old
		}
		if gets[true]*2 > gets[false] {
			t.Fatalf("deep verify GETs with a 4 MiB cache: %d with read-ahead, %d without", gets[true], gets[false])
		}
	})
	t.Run("corrupt-window", func(t *testing.T) {
		// A read-ahead window is cached like any page: a damaged answer is
		// caught by the reader's checks, dropped, refetched; verify passes.
		oldC := remoteCacheBytes
		remoteCacheBytes = 1 << 20
		t.Cleanup(func() { remoteCacheBytes = oldC })
		s, _, bodies, fault, rs := df55Offloaded(t, 4, 2_500_000)
		fault.set("corrupt", 3)
		res, err := s.Verify(true)
		fault.set("", 0)
		damaged := err != nil || !res.OK()
		df80Idle(t, rs)
		df22ReadAll(t, s, bodies)
		if res, err := s.Verify(true); err != nil || !res.OK() {
			t.Fatalf("clean deep verify after damaged answers: %+v %v", res, err)
		}
		df80Idle(t, rs)
		t.Logf("deep verify through 3 damaged answers: failed=%v", damaged)
	})
}

// The disk page cache reserves a slot before writing it, so concurrent fills
// never take it past its bound, its byte count matches its files, and every
// page reads back exact or as a miss.
func TestDF80DiskCacheBoundConcurrentPuts(t *testing.T) {
	var stats remoteStats
	limit := 8 * (remotePageBytes + 8)
	c := openRemoteDiskCache(t.TempDir(), limit, &stats)
	t.Cleanup(c.close)
	names := []remoteObjID{{1}, {2}, {3}, {4}}
	page := func(name remoteObjID, idx int64) []byte {
		b := make([]byte, remotePageBytes)
		r := rand.New(rand.NewPCG(uint64(idx), uint64(name[0])))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
	stop := make(chan struct{})
	peak := make(chan int64, 1)
	go func() {
		var p int64
		for {
			select {
			case <-stop:
				peak <- p
				return
			default:
				p = max(p, c.bytes())
			}
		}
	}()
	var wg sync.WaitGroup
	for g := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 16 {
				name, idx := names[(g+k)%len(names)], int64(g*16+k)%40
				if _, ok := c.get(name, idx, int(remotePageBytes), 65); !ok { // a fill asks first
					c.put(name, idx, page(name, idx), 65)
				}
			}
		}()
	}
	wg.Wait()
	close(stop)
	if p := <-peak; p > limit {
		t.Fatalf("disk cache held %d bytes, bound %d", p, limit)
	}
	c.mu.Lock()
	var counted int64
	for _, e := range c.ext {
		counted += int64(bits.OnesCount8(e.mask)) * remotePageBytes
	}
	used, index := c.pages*remotePageBytes, c.size()-c.pages*remotePageBytes
	c.mu.Unlock()
	if alloc := allocatedBytes(c.data.Name()) + allocatedBytes(c.index.Name()); used != counted || used+index > limit || alloc > limit {
		t.Fatalf("disk cache counts %d bytes, its records %d, its files %d, bound %d", used, counted, alloc, limit)
	}
	for _, name := range names {
		for idx := range int64(40) {
			if got, ok := c.get(name, idx, int(remotePageBytes), 65); ok && !bytes.Equal(got, page(name, idx)) {
				t.Fatalf("%x page %d reads back wrong", name, idx)
			}
		}
	}
	if stats.DiskWrites.Load() == 0 || stats.DiskEvictions.Load() == 0 {
		t.Fatalf("writes %d, evictions %d", stats.DiskWrites.Load(), stats.DiskEvictions.Load())
	}
}
