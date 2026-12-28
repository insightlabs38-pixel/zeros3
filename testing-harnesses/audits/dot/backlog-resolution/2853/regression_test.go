package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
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
func TestBacklogPublishedRootCharge2853(t *testing.T) {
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
	type fixture struct {
		uuid       string
		digest     [32]byte
		size, wire int64
		sig        repFileSignature
		desc       int
	}
	var roots []fixture
	for i := 0; i < 15; i++ {
		members := []int{8, 32, 64}[i%3]
		size := max(384<<10, repDirectMax+1024)
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		for j := 0; j < members; j++ {
			off := (i*97313 + j*99507) % (len(raw) - size)
			name := fmt.Sprintf("root-%02d/source-%03d.go", i, j)
			must(tw.WriteHeader(&tar.Header{Name: name, Size: int64(size), Mode: 0644, Format: tar.FormatUSTAR}))
			_, e = tw.Write(raw[off : off+size])
			must(e)
		}
		must(tw.Close())
		data := buf.Bytes()
		digest := sha256.Sum256(data)
		n, e := s.PutObject("archive", fmt.Sprintf("%02d.tar", i), data, "application/x-tar", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(r, floor))
		fi, e := os.Stat(s.repRootPath(r.ManifestUUID))
		must(e)
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		size64, h, e := env.reconstruct(r.Rep, io.Discard)
		must(e)
		src.close()
		if size64 != int64(len(data)) || h != digest || len(r.Descs) < members/2 {
			t.Fatal("actual native root proof")
		}
		roots = append(roots, fixture{r.ManifestUUID, digest, size64, fi.Size(), repFileSig(fi), len(r.Descs)})
		t.Logf("actual published root members=%d desc=%d wire=%d size=%d", members, len(r.Descs), fi.Size(), size64)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	measure := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for _, budget := range []int64{128 << 10, 512 << 10, 2 << 20} {
		for _, held := range []int{0, 6} {
			for r := 0; r < 2; r++ {
				for j := 0; j < 3; j++ {
					mult := []int64{6, 3, 0}[(r+j)%3]
					before := measure()
					c := newRepReadCache(budget)
					var pins []*repRoot
					hits := 0
					at := time.Now()
					for q := 0; q < 180; q++ {
						ix := (q*7 + q/45) % len(roots)
						if q%5 == 0 {
							ix = q % 3
						}
						f := roots[ix]
						node := c.getRoot(f.uuid, f.sig)
						if node == nil {
							node, e = s.loadRepRoot(f.uuid)
							must(e)
							putRootCharge2853(c, node, f.wire, f.sig, mult)
						} else {
							hits++
						}
						if node.ObjSHA != f.digest || node.ObjSize != f.size || len(node.Descs) != f.desc {
							t.Fatal("native exact loaded/cached root")
						}
						if held > 0 {
							pins = append(pins, node)
							if len(pins) > held {
								copy(pins, pins[1:])
								pins = pins[:held]
							}
						}
					}
					elapsed := time.Since(at)
					after := measure()
					runtime.KeepAlive(c)
					runtime.KeepAlive(pins)
					t.Logf("actual published budget=%d external holds=%d mult=%d repeat=%d hits=%d/180 cache charge=%d roots=%d heap delta=%d wall=%s", budget, held, mult, r, hits, c.cost, len(c.roots), int64(after)-int64(before), elapsed)
				}
			}
		}
	}
}
