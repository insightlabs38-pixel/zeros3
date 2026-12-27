package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func putRootPriced2290(c *repReadCache, r *repRoot, cost int64, sig repFileSignature) {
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
}
func TestBacklogRootCacheCharge2290(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	hold := s.maintRun.hold()
	defer hold()
	done := s.beginOp()
	defer done()
	b := s.newRepBuilder(128<<20, nil, nil)
	defer b.close()
	var ids [][32]byte
	var data [][]byte
	for i := 0; i < 112; i++ {
		size := 384 << 10
		if i >= 104 {
			size = 4 << 20
		}
		off := i * 99173 % (len(raw) - size)
		p := raw[off : off+size]
		id, e := b.putBlob(p)
		must(e)
		if b.descs[id] == nil {
			t.Fatal("actual virtual source")
		}
		ids = append(ids, id)
		data = append(data, p)
	}
	must(b.flush())
	source := s.newRepSource(b.descs, nil)
	defer source.close()
	for i := 0; i < len(ids); i += 11 {
		want := data[i]
		buf := make([]byte, 4096)
		n, e := source.ReadAt(ids[i], buf, 12345)
		must(e)
		if n != len(buf) || !bytes.Equal(buf, want[12345:12345+4096]) {
			t.Fatal("actual native component")
		}
	}
	// Actual native descriptors, generated immutable root frame variants for
	// cache shape (not published root DAGs). Every parse is native and exact.
	const roots = 96
	frames := make([][]byte, roots)
	names := make([]string, roots)
	sigs := make([]repFileSignature, roots)
	for i := 0; i < roots; i++ {
		width := []int{8, 32, 112}[i%3]
		m := map[[32]byte]*repDesc{}
		for j := 0; j < width; j++ {
			k := ids[(i*11+j)%len(ids)]
			m[k] = b.descs[k]
		}
		name := fmt.Sprintf("root%04d", i)
		r := &repRoot{ManifestUUID: name, ObjSHA: ids[0], ObjSize: int64(len(data[0])), Rep: ids[0], Descs: m}
		p, e := r.marshal()
		must(e)
		frames[i], names[i], sigs[i] = p, name, repFileSignature{size: int64(len(p)), ino: uint64(i + 1), mtime: 1}
	}
	measure := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for _, budget := range []int64{4 << 20, 16 << 20} {
		for _, profile := range []string{"mixed", "wide-scan", "small-hot"} {
			for mode := 0; mode < 2; mode++ {
				start := measure()
				c := newRepReadCache(budget)
				hits := 0
				queries := 0
				for j := 0; j < roots*4; j++ {
					i := 0
					switch profile {
					case "mixed":
						i = (j*37 + j/17) % roots
					case "wide-scan":
						i = (j%32)*3 + 2
					case "small-hot":
						i = (j % 12) * 3
					}
					queries++
					if p := c.getRoot(names[i], sigs[i]); p != nil {
						hits++
						if p.ManifestUUID != names[i] || p.ObjSHA != ids[0] {
							t.Fatal("identity")
						}
						continue
					}
					root, e := unmarshalRepRoot(frames[i])
					must(e)
					if root.ManifestUUID != names[i] {
						t.Fatal("exact identity")
					}
					if mode == 0 {
						c.putRoot(root, int64(len(frames[i])), sigs[i])
					} else {
						putRootPriced2290(c, root, 3*int64(len(frames[i]))+512, sigs[i])
					}
				}
				live := measure()
				charge := c.cost
				// Replacement signature mismatch cannot hit in either reference.
				fake := sigs[0]
				fake.ino++
				if c.getRoot(names[0], fake) != nil {
					t.Fatal("stale signature")
				}
				t.Logf("budget=%d trace=%s arm=%d hits=%d/%d roots=%d charge=%d live_delta=%d", budget, profile, mode, hits, queries, len(c.roots), charge, int64(live)-int64(start))
				if charge > budget {
					t.Fatal("cache accounting")
				}
				runtime.KeepAlive(c)
			}
		}
	}
}
