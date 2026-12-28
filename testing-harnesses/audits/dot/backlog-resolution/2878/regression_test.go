package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func putRootCharge2853(c *repReadCache, r *repRoot, fileSize int64, sig repFileSignature, mult int64) {
	if mult == 0 {
		c.putRoot(r, fileSize, sig)
		return
	}
	cost := mult*fileSize + 512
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

func TestBacklogNativeRootShapeCharge2865(t *testing.T) {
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
		fi, e := os.Stat(s.repRootPath(r.ManifestUUID))
		must(e)
		cost := repRootCharge(r, fi.Size())
		if cost > 6*fi.Size()+512 || cost < 3*fi.Size()+512 {
			t.Fatal("native shape charge bounds", cost, fi.Size())
		}
		t.Logf("actual native shape root desc=%d wire=%d new=%d old=%d", len(r.Descs), fi.Size(), cost, 6*fi.Size()+512)
		var q []query
		for _, off := range []int64{0, 12345, int64(len(data)) / 3, int64(len(data)) - 4096} {
			end := min(int64(len(data))-1, off+4095)
			q = append(q, query{m, off, end, bytes.Clone(data[off : end+1])})
		}
		samples = append(samples, q)
	}
	// Additional genuine single-member gzip representations exercise a
	// different native root/object shape and decoder cache consumer.
	for i, members := range []int{2, 8, 16} {
		var buf bytes.Buffer
		size := 384 << 10
		// Current native gzip representation accepts one member, not a
		// concatenated stream. Keep different actual source spans in one
		// member; the multi-member limitation has its own preserved receipt.
		w := gzip.NewWriter(&buf)
		for j := 0; j < members; j++ {
			off := (i*131071 + j*97313) % (len(raw) - size)
			_, e = w.Write(raw[off : off+size])
			must(e)
		}
		must(w.Close())
		data := buf.Bytes()
		n, e := s.PutObject("archive", fmt.Sprintf("gzip-%d", i), data, "application/gzip", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(r, floor))
		fi, e := os.Stat(s.repRootPath(r.ManifestUUID))
		must(e)
		cost := repRootCharge(r, fi.Size())
		if cost > 6*fi.Size()+512 || cost < 3*fi.Size()+512 {
			t.Fatal("native gzip shape charge", cost)
		}
		t.Logf("actual native gzip root members=%d desc=%d wire=%d new=%d old=%d", members, len(r.Descs), fi.Size(), cost, 6*fi.Size()+512)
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
		for rep := 0; rep < 6; rep++ {
			for j := 0; j < 2; j++ {
				mult := []int64{6, 0}[(rep+j)%2]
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
				var u0, u1 syscall.Rusage
				must(syscall.Getrusage(syscall.RUSAGE_SELF, &u0))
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
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							heldHeap = int64(m.HeapAlloc) - int64(before)
						}
						drain()
					}
				}
				drain()
				elapsed := time.Since(at)
				must(syscall.Getrusage(syscall.RUSAGE_SELF, &u1))
				cpu := func(u syscall.Rusage) int64 {
					return (u.Utime.Sec+u.Stime.Sec)*1000000000 + (u.Utime.Usec+u.Stime.Usec)*1000
				}
				after := measure()
				if c.cost > budget {
					t.Fatal("cache charge exceeded budget")
				}
				t.Logf("actual mixed native range budget=%d mult=%d rep=%d root hits=%d/120 all cache hits=%d misses=%d roots=%d reps=%d derived=%d charge=%d held heap delta=%d final delta=%d wall=%s cpu_ns=%d", budget, mult, rep, hits, c.hits.Load(), c.misses.Load(), len(c.roots), len(c.reps), len(c.derived), c.cost, heldHeap, int64(after)-int64(before), elapsed, cpu(u1)-cpu(u0))
			}
		}
	}
	if repRootCharge(&repRoot{}, 128) != 6*128+512 {
		t.Fatal("small root price changed")
	}
	q := samples[0][0]
	r, e := s.repOpenReader(q.m, byteRange{q.off, q.end})
	must(e)
	if r == nil {
		t.Fatal("native ordinary reader fell back")
	}
	var b bytes.Buffer
	for {
		p, e := r.next()
		b.Write(p)
		if e == io.EOF {
			break
		}
		must(e)
	}
	r.close()
	if !bytes.Equal(b.Bytes(), q.want) {
		t.Fatal("actual ordinary native reader")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
