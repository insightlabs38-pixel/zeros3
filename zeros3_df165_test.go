package main

// DF165: the remote page cache on disk keeps the pages whose loss would cost most, exactly, within its bound, across
// restarts, crashes and a second process.

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func df165Page(id remoteObjID, idx int64) []byte {
	b := make([]byte, remotePageBytes)
	r := rand.New(rand.NewPCG(uint64(idx), binary.LittleEndian.Uint64(id[:])))
	for i := 0; i < len(b); i += 8 {
		binary.LittleEndian.PutUint64(b[i:], r.Uint64())
	}
	return b
}

// df165Read asks for a run of pages as a fill does: cached ones hit, the others are fetched by one GET and offered.
// It returns the misses; a hit with other bytes fails the test.
func df165Read(t testing.TB, c *remoteDiskCache, id remoteObjID, first, n int64) (miss int) {
	t.Helper()
	const rtt = 64
	for idx := first; idx < first+n; idx++ {
		got, ok := c.get(id, idx, int(remotePageBytes), 1+rtt/float32(n))
		if ok && !bytes.Equal(got, df165Page(id, idx)) {
			t.Fatalf("object %x page %d: wrong bytes", id[:2], idx)
		}
		if !ok {
			miss++
			c.put(id, idx, df165Page(id, idx), 1+rtt/float32(n))
		}
	}
	return miss
}

func df165Open(t testing.TB, dir string, pages int64) (*remoteDiskCache, *remoteStats) {
	t.Helper()
	var st remoteStats
	c := openRemoteDiskCache(dir, pages*remotePageBytes, &st)
	if c == nil {
		t.Fatal("no cache")
	}
	t.Cleanup(c.close)
	return c, &st
}

func df165Alloc(c *remoteDiskCache) int64 {
	return allocatedBytes(filepath.Join(c.dir, remoteDiskPages)) + allocatedBytes(filepath.Join(c.dir, remoteDiskIndex))
}

// df165Copy is the cache directory as a kill leaves it: what was written, without close.
func df165Copy(t testing.TB, c *remoteDiskCache) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range []string{remoteDiskPages, remoteDiskIndex} {
		b, err := os.ReadFile(filepath.Join(c.dir, n))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Pages that single small reads fetched survive scans many times the cache, before and after a restart, the scans
// are mostly not written, and the files stay within the bound. A new set of popular pages still takes over.
func TestDF165KeepsWhatCostsMost(t *testing.T) {
	dir := t.TempDir()
	c, st := df165Open(t, dir, 256)
	bound := 256 * remotePageBytes
	hot, scan := remoteObjID{1}, int64(0)
	read := func(id remoteObjID) (miss int) {
		for i := range int64(100) {
			miss += df165Read(t, c, id, i*11, 1)
		}
		return miss
	}
	sweep := func(pages int64) {
		for end := scan + pages; scan < end; scan += 128 {
			df165Read(t, c, remoteObjID{2}, scan, 128)
		}
		if a := df165Alloc(c); a > bound || c.bytes() > bound {
			t.Fatalf("the cache allocates %d bytes and counts %d, bound %d", a, c.bytes(), bound)
		}
	}
	for range 3 {
		read(hot)
	}
	sweep(2048)
	// An eviction compares 32 random extents: in a cache of about 120 it may now and then see popular ones only.
	if m := read(hot); m > 5 {
		t.Fatalf("a scan pushed out %d of 100 popular pages", m)
	}
	// How many pages a scan writes depends on the extents drawn: 1461 with a deviation of 27 (DF171), so one cache in 14 passed 1500
	// with nothing wrong. The bound holds for the mean of eight.
	writes := st.DiskWrites.Load()
	for range 7 {
		o, ost := df165Open(t, t.TempDir(), 256)
		for range 3 {
			for i := range int64(100) {
				df165Read(t, o, hot, i*11, 1)
			}
		}
		for at := int64(0); at < 2048; at += 128 {
			df165Read(t, o, remoteObjID{2}, at, 128)
		}
		writes += ost.DiskWrites.Load()
	}
	if writes > 8*1500 {
		t.Fatalf("%d pages written for 100 popular ones and a scan of 2048, eight times", writes)
	}
	c.close()
	c, _ = df165Open(t, dir, 256)
	sweep(1024)
	if m := read(hot); m > 5 {
		t.Fatalf("after a restart a scan pushed out %d of 100 popular pages", m)
	}
	next := remoteObjID{3}
	for range 40 {
		read(next)
		sweep(128)
	}
	if m := read(next); m > 5 {
		t.Fatalf("the new popular set still misses %d of 100", m)
	}
}

// A kill at any point, torn or overwritten bytes in either file and pages without a record never yield wrong bytes:
// what is damaged is missed and written again, and lost space comes back.
func TestDF165DamageReadsAsMiss(t *testing.T) {
	c, _ := df165Open(t, t.TempDir(), 512)
	id := remoteObjID{9}
	for i := range int64(40) {
		df165Read(t, c, id, i*10, 5)
	}
	all := func(c *remoteDiskCache) (miss int) {
		for i := range int64(40) {
			miss += df165Read(t, c, id, i*10, 5)
		}
		return miss
	}
	k, _ := df165Open(t, df165Copy(t, c), 512)
	if m := all(k); m != 0 {
		t.Fatalf("%d of 200 pages lost by a kill", m)
	}
	rng := rand.New(rand.NewPCG(165, 1))
	for round := range 20 {
		dir := df165Copy(t, c)
		for _, n := range []string{remoteDiskPages, remoteDiskIndex} {
			path := filepath.Join(dir, n)
			b, _ := os.ReadFile(path)
			for range 6 {
				at := rng.IntN(len(b))
				copy(b[at:min(at+1+rng.IntN(200), len(b))], make([]byte, 200))
				b[rng.IntN(len(b))] ^= 1 << rng.IntN(8)
			}
			os.WriteFile(path, b[:len(b)-rng.IntN(len(b)/2)], 0o644)
		}
		d, _ := df165Open(t, dir, 512)
		all(d)
		if m := all(d); m != 0 {
			t.Fatalf("round %d: %d pages still miss once written again", round, m)
		}
	}
	// Records lost: their pages' space must not be lost with them.
	dir := df165Copy(t, c)
	b, _ := os.ReadFile(filepath.Join(dir, remoteDiskIndex))
	clear(b[20*remoteDiskRecord:])
	os.WriteFile(filepath.Join(dir, remoteDiskIndex), b, 0o644)
	d, _ := df165Open(t, dir, 512)
	if a := df165Alloc(d); a > d.bytes()+256<<10 {
		t.Fatalf("%d bytes allocated for %d counted", a, d.bytes())
	}
	if m := all(d); m == 0 || m == 200 {
		t.Fatalf("%d of 200 pages missed after half of the records were lost", m)
	}
}

// A second opener reads what it finds and changes nothing; pages the owner replaces meanwhile are misses for it.
// The owner's exit passes the cache on.
func TestDF165SecondOpenerReadsOnly(t *testing.T) {
	dir := t.TempDir()
	a, _ := df165Open(t, dir, 64)
	id := remoteObjID{4}
	df165Read(t, a, id, 0, 32)
	b, st := df165Open(t, dir, 64)
	if !b.shared {
		t.Fatal("two owners")
	}
	if m := df165Read(t, b, id, 0, 32); m != 0 {
		t.Fatalf("the second opener misses %d of 32 pages", m)
	}
	df165Read(t, b, id, 100, 8) // not stored
	b.drop(id, 3)
	b.forget(id)
	if m := df165Read(t, a, id, 0, 32); m != 0 || st.DiskWrites.Load() != 0 {
		t.Fatalf("the second opener changed the cache: %d misses, %d writes", m, st.DiskWrites.Load())
	}
	for i := range int64(400) { // the owner turns over
		df165Read(t, a, remoteObjID{5}, i*9, 1)
	}
	df165Read(t, b, id, 0, 32) // checks every byte it gets
	if st.DiskCorrupt.Load() != 0 {
		t.Fatal("replaced pages were taken for damage")
	}
	b.close()
	a.close()
	if c, _ := df165Open(t, dir, 64); c.shared || c.bytes() == 0 {
		t.Fatal("the cache was not passed on")
	}
}

// The first readers of a store arrive together: they get one client, and it owns the disk cache.
func TestDF165FirstReadersShareOneClient(t *testing.T) {
	old := remoteDiskCacheBytes
	remoteDiskCacheBytes = 1 << 20
	t.Cleanup(func() { remoteDiskCacheBytes = old })
	for range 20 {
		dir := t.TempDir()
		cfg := `{"format_version":1,"store_id":"df165","endpoint":"http://127.0.0.1:1","bucket":"bucket","region":"us-east-1"}`
		if err := os.WriteFile(filepath.Join(dir, remoteConfigName), []byte(cfg), 0o644); err != nil {
			t.Fatal(err)
		}
		got := make([]*remoteStore, 8)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range got {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				got[i], _ = remoteStoreFor(dir)
			}()
		}
		close(start)
		wg.Wait()
		for _, rs := range got {
			if rs == nil || rs != got[0] || rs.disk == nil || rs.disk.shared {
				t.Fatal("the first readers did not share one client that owns the disk cache")
			}
		}
		closeRemoteStore(dir)
	}
}

// What was cached of a remote object's live records is cached in the object a rewrite moves them to, without a request,
// after a restart too; the rewrite's own reads earn nothing, the retired packs' pages go, and reads and a deep verify stay exact.
func TestDF165HeatFollowsRewrite(t *testing.T) {
	g1CDCSpecific(t, "layout") // the authority lane keeps these bodies in pieces of other packs
	r := newDF22Remote(t)
	remoteDiskCacheBytes = 64 << 20 // newDF22Remote restores it
	oldGrace, oldHold := remoteGrace, remoteBundleHold
	remoteGrace, remoteBundleHold = time.Hour, 0 // no collection: the retirement itself must free the pages
	t.Cleanup(func() { remoteGrace, remoteBundleHold = oldGrace, oldHold })
	dir, bodies := df118PairStore(t, 4, 0.25)
	df22Init(t, dir, r, "df165/heat")
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}))
	s, err := OpenStore(dir)
	mustOK(t, err)
	off := DefaultRemoteOffloadOptions()
	off.Apply = true
	_, err = s.remoteOffload(off)
	mustOK(t, err)
	s.Close()
	df118DeleteA(t, dir, bodies)
	before := df38PayloadKeys(t, dir)
	hot := func(s *Store) { // the shared quarter of b00 and b01, which lives in packs of a keys
		for _, k := range []string{"b00", "b01"} {
			entry, sm, err := s.headServed("b", k)
			mustOK(t, err)
			for off := int64(0); off < entry.size/5; off += 20_000 {
				rd := s.openServedReader(sm, byteRange{off, off + 4095})
				var got []byte
				for len(got) < 4096 {
					d, err := rd.next()
					mustOK(t, err)
					got = append(got, d...)
				}
				rd.close()
				if !bytes.Equal(got, bodies[k][off:off+4096]) {
					t.Fatalf("%s at %d differs", k, off)
				}
			}
		}
	}
	s, err = openStoreWith(dir, true, true, true)
	mustOK(t, err)
	hot(s)
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	rs.fills.settle()
	opt := defaultMaintOptions()
	opt.Placement, opt.Wait = true, time.Minute
	df31Converge(t, s, opt, 10)
	if after := df38PayloadKeys(t, dir); slices.Equal(before, after) {
		t.Fatal("nothing was rewritten")
	}
	rs.heatMu.Lock()
	left := len(rs.heat)
	rs.heatMu.Unlock()
	if left != 0 || len(rs.disk.quiet) != 0 {
		t.Fatalf("%d records remembered and %d objects quiet after the offload", left, len(rs.disk.quiet))
	}
	live := map[remoteObjID]bool{}
	remoteBodies.Range(func(_, v any) bool {
		if b := v.(*remoteBody); b.root == rs.disk.dir[:len(rs.disk.dir)-len(remoteDiskCacheDir)-1] {
			live[rs.sideDiskID(b.side)] = true
		}
		return true
	})
	for i := range rs.disk.ext {
		if e := &rs.disk.ext[i]; e.mask != 0 && !live[e.obj] {
			t.Fatal("pages of a retired object are still cached")
		}
	}
	s.Close()
	s, rs = df23Restart(t, dir)
	defer s.Close()
	hot(s)
	rs.fills.settle()
	if st := rs.snapshot(); st.Gets != 0 || st.DiskHits == 0 {
		t.Fatalf("%d GETs and %d disk hits for records that were cached before the rewrite", st.Gets, st.DiskHits)
	}
	df22ReadAll(t, s, bodies)
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %+v", err, res.Issues)
	}
}

// Files of older builds and strays go, a smaller bound is honoured at open, another page size starts over, and a
// filesystem that cannot free part of a file keeps the bound too.
func TestDF165OpenCases(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "0123456789abcdef0123456789abcdef.rpc"), make([]byte, 100), 0o644)
	c, _ := df165Open(t, dir, 256)
	if ents, _ := os.ReadDir(dir); len(ents) != 2 {
		t.Fatalf("%d files after open", len(ents))
	}
	id := remoteObjID{6}
	df165Read(t, c, id, 0, 200)
	c.close()
	c, st := df165Open(t, dir, 50)
	if a := df165Alloc(c); a > 50*remotePageBytes || c.bytes() > 50*remotePageBytes || len(c.at) == 0 {
		t.Fatalf("a smaller bound: %d bytes allocated, %d counted", a, c.bytes())
	}
	c.noPunch = true
	for i := range int64(300) {
		df165Read(t, c, id, 1000+i*8, 2)
		if a := df165Alloc(c); a > 50*remotePageBytes {
			t.Fatalf("without punching %d bytes are allocated", a)
		}
	}
	if st.DiskEvictions.Load() == 0 || df165Read(t, c, id, 1000+299*8, 2) != 0 {
		t.Fatal("without punching the cache does not turn over")
	}
	c.close()
	old := remotePageBytes
	remotePageBytes = 2 * old
	t.Cleanup(func() { remotePageBytes = old })
	if c, _ := df165Open(t, dir, 50); len(c.at) != 0 || c.pages != 0 {
		t.Fatal("pages of another size were kept")
	}
}

// Concurrent fills, reads, drops, forgets and a close: exact bytes, the bound, and counts that match the records.
func TestDF165Concurrent(t *testing.T) {
	c, _ := df165Open(t, t.TempDir(), 96)
	run := func(n int) {
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rng := rand.New(rand.NewPCG(uint64(g), 3))
				for range n {
					id := remoteObjID{byte(1 + rng.IntN(3))}
					switch at := rng.Int64N(400); rng.IntN(20) {
					case 0:
						c.drop(id, at)
					case 1:
						c.forget(id)
					default:
						df165Read(t, c, id, at, 1+rng.Int64N(12))
					}
				}
			}()
		}
		wg.Wait()
	}
	run(150)
	pages := int64(0)
	for i := range c.ext {
		if c.ext[i].busy != 0 {
			t.Fatal("a slot stayed busy")
		}
		for m := c.ext[i].mask; m != 0; m &= m - 1 {
			pages++
		}
	}
	if pages != c.pages || c.bytes() > 96*remotePageBytes || df165Alloc(c) > 96*remotePageBytes {
		t.Fatalf("%d pages in records, %d counted, %d bytes allocated", pages, c.pages, df165Alloc(c))
	}
	done := make(chan struct{})
	go func() { run(100); close(done) }()
	c.close()
	<-done
	if c.bytes() > 4096 {
		t.Fatal("a closed cache took pages")
	}
}

// FuzzDF165Index opens any index over real pages: only exact bytes come back, and the bound holds.
func FuzzDF165Index(f *testing.F) {
	c, _ := df165Open(f, f.TempDir(), 64)
	df165Read(f, c, remoteObjID{7}, 3, 20)
	good, _ := os.ReadFile(filepath.Join(c.dir, remoteDiskIndex))
	pages, _ := os.ReadFile(filepath.Join(c.dir, remoteDiskPages))
	f.Add(good)
	f.Add(good[:100])
	twice := append(bytes.Clone(good), good[remoteDiskRecord:]...) // the same extents again
	f.Add(twice)
	f.Fuzz(func(t *testing.T, index []byte) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, remoteDiskIndex), index, 0o644)
		os.WriteFile(filepath.Join(dir, remoteDiskPages), pages, 0o644)
		d, _ := df165Open(t, dir, 32)
		df165Read(t, d, remoteObjID{7}, 0, 30)
		if d.bytes() > 32*remotePageBytes {
			t.Fatalf("%d bytes, bound %d", d.bytes(), 32*remotePageBytes)
		}
	})
}
