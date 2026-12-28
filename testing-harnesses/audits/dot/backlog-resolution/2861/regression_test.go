package main

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func putRootCharge2853(c *repReadCache, r *repRoot, fileSize int64, sig repFileSignature, mult int64) {
	if mult == 6 {
		c.putRoot(r, fileSize, sig)
		return
	}
	cost := mult*fileSize + 512
	if mult == 0 {
		// Explicit rounded shape estimate: root/map/key/descriptor overhead,
		// allocated ref and cumulative-offset capacities, not wire multiplier.
		// Actual retained bytes below remain the independent comparator.
		cost = 768 + int64(len(r.ManifestUUID))
		for _, d := range r.Descs {
			cost += 320 + 48*int64(cap(d.Refs)) + 16*int64(cap(d.offs))
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if cost > c.max/4 {
		return
	}
	if old, ok := c.roots[r.ManifestUUID]; ok {
		c.cost -= old.cost
		delete(c.roots, r.ManifestUUID)
	}
	c.rootTicket++
	ticket := c.rootTicket
	var id [32]byte
	binary.LittleEndian.PutUint64(id[:8], ticket)
	c.roots[r.ManifestUUID] = repCacheRoot{r, cost, sig, ticket}
	c.cost += cost
	c.appendOrder(repCacheKey{uuid: r.ManifestUUID, id: id})
	c.evictLocked()
	c.compactRootTickets()
}
func (s *Store) repOpenReaderPriced2861(man manifestV1, rng byteRange, mult int64, hit *int) (objectReader, error) {
	if man.TotalLength < 1 || !s.rep.mayHaveRoots.Load() {
		return nil, nil
	}
	cache := s.repCache()
	// One stat decides whether the parsed root is still the file on disk: a root
	// that was replaced or rewritten is re-read (and a damaged one falls back below).
	fi, serr := os.Stat(s.repRootPath(man.ManifestUUID))
	if serr != nil {
		cache.dropRoot(man.ManifestUUID)
		if os.IsNotExist(serr) {
			return nil, nil
		}
		return nil, serr
	}
	sig := repFileSig(fi)
	root := cache.getRoot(man.ManifestUUID, sig)
	if root != nil {
		(*hit)++
	}
	if root == nil {
		var err error
		root, err = s.loadRepRoot(man.ManifestUUID)
		if err != nil {
			cache.dropRoot(man.ManifestUUID)
			if os.IsNotExist(err) {
				return nil, nil
			}
			return nil, err
		}
		putRootCharge2853(cache, root, fi.Size(), sig, mult)
	}
	if hex.EncodeToString(root.ObjSHA[:]) != man.ObjectSHA256 || root.ObjSize != man.TotalLength {
		return nil, fmt.Errorf("%w: root names a different object", errRepMismatch)
	}
	return s.repOpenRootReader(root, rng)
}

func TestBacklogMixedPublishedRootCharge2861(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive"))
	type query struct {
		m        manifestV1
		off, end int64
		want     []byte
	}
	var samples [][]query
	for i := 0; i < 15; i++ {
		members := []int{8, 32, 64}[i%3]
		size := max(384<<10, repDirectMax+1024)
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		for j := 0; j < members; j++ {
			off := (i*97313 + j*99507) % (len(raw) - size)
			must(tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("root-%02d/source-%03d.go", i, j), Size: int64(size), Mode: 0644, Format: tar.FormatUSTAR}))
			_, e = tw.Write(raw[off : off+size])
			must(e)
		}
		must(tw.Close())
		data := buf.Bytes()
		n, e := s.PutObject("archive", fmt.Sprintf("%02d.tar", i), data, "application/x-tar", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(r, floor))
		var q []query
		for _, off := range []int64{0, 12345, int64(len(data)) / 3, int64(len(data)) - 4096} {
			end := min(int64(len(data))-1, off+4095)
			q = append(q, query{m, off, end, bytes.Clone(data[off : end+1])})
		}
		samples = append(samples, q)
	}
	hold := s.maintRun.hold()
	defer hold()
	measure := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for _, budget := range []int64{128 << 10, 512 << 10, 2 << 20} {
		for rep := 0; rep < 2; rep++ {
			for j := 0; j < 3; j++ {
				mult := []int64{6, 3, 0}[(rep+j)%3]
				s.purgeReadCaches()
				s.rep.rc.Store(nil)
				before := measure()
				c := newRepReadCache(budget)
				s.rep.rc.Store(c)
				type active struct {
					r    objectReader
					want []byte
				}
				var pending []active
				hits := 0
				at := time.Now()
				drain := func() {
					for _, a := range pending {
						var b bytes.Buffer
						for {
							p, e := a.r.next()
							if len(p) > 0 {
								b.Write(p)
							}
							if e == io.EOF {
								break
							}
							if e != nil {
								a.r.close()
								t.Fatal(e)
							}
						}
						a.r.close()
						if !bytes.Equal(b.Bytes(), a.want) {
							t.Fatal("actual native range mismatch")
						}
					}
					pending = nil
				}
				var heldHeap int64
				for q := 0; q < 120; q++ {
					ix := (q*7 + q/30) % len(samples)
					if q%5 == 0 {
						ix = q % 3
					}
					x := samples[ix][q%4]
					r, e := s.repOpenReaderPriced2861(x.m, byteRange{x.off, x.end}, mult, &hits)
					must(e)
					if r == nil {
						t.Fatal("native representation fallback")
					}
					pending = append(pending, active{r, x.want})
					if len(pending) == 3 {
						if q == 62 {
							heldHeap = int64(measure()) - int64(before)
						}
						drain()
					}
				}
				drain()
				elapsed := time.Since(at)
				after := measure()
				t.Logf("actual mixed native range budget=%d mult=%d rep=%d root hits=%d/120 all cache hits=%d misses=%d roots=%d reps=%d derived=%d charge=%d held heap delta=%d final delta=%d wall=%s", budget, mult, rep, hits, c.hits.Load(), c.misses.Load(), len(c.roots), len(c.reps), len(c.derived), c.cost, heldHeap, int64(after)-int64(before), elapsed)
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
