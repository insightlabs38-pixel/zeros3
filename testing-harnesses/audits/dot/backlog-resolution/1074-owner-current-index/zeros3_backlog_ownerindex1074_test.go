package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ownerStat1074 struct{ refs, unique, exclusive, shared, nrefs, nuniq int64 }
type ownerChunk1074 struct {
	lens int64
	refs [4]int64
}
type ownerIndex1074 struct {
	chunks map[string]ownerChunk1074
	roots  [4]map[string][]chunkRef
}

func newOwnerIndex1074() *ownerIndex1074 {
	x := &ownerIndex1074{chunks: map[string]ownerChunk1074{}}
	for i := range x.roots {
		x.roots[i] = map[string][]chunkRef{}
	}
	return x
}
func (x *ownerIndex1074) set(t *testing.T, i int, key string, refs []chunkRef) {
	t.Helper()
	for _, r := range x.roots[i][key] {
		c, ok := x.chunks[r.SHA256]
		if !ok || c.lens != r.Length || c.refs[i] <= 0 {
			t.Fatal("invalid prior reference")
		}
		c.refs[i]--
		if c.refs == ([4]int64{}) {
			delete(x.chunks, r.SHA256)
		} else {
			x.chunks[r.SHA256] = c
		}
	}
	delete(x.roots[i], key)
	if refs == nil {
		return
	}
	x.roots[i][key] = refs
	for _, r := range refs {
		c, ok := x.chunks[r.SHA256]
		if ok && c.lens != r.Length {
			t.Fatal("length disagreement")
		}
		c.lens = r.Length
		c.refs[i]++
		x.chunks[r.SHA256] = c
	}
}
func (x *ownerIndex1074) stats() (out [4]ownerStat1074) {
	for _, c := range x.chunks {
		owners := 0
		for _, n := range c.refs {
			if n > 0 {
				owners++
			}
		}
		for i, n := range c.refs {
			if n <= 0 {
				continue
			}
			r := &out[i]
			r.refs += n * c.lens
			r.nrefs += n
			r.unique += c.lens
			r.nuniq++
			if owners == 1 {
				r.exclusive += c.lens
			} else {
				r.shared += c.lens
			}
		}
	}
	return
}
func ownerRefs1074(t *testing.T, s *Store, b, k string) []chunkRef {
	t.Helper()
	e, err := s.lookupObject(b, k)
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.readVerifiedManifest(e.manifestUUID, e.manifestSHA256)
	if err != nil {
		t.Fatal(err)
	}
	return m.Chunks
}
func TestBacklogOwnerIndex1074(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1074_ROOT")
	files := []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "elf116-corpus/rg-14.1.1.elf", "dex111-corpus/kiss-228.dex"}
	src := make([][]byte, 4)
	for i, f := range files {
		b, e := os.ReadFile(filepath.Join(w, f))
		if e != nil {
			t.Fatal(e)
		}
		src[i] = b
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	bucket := func(i int) string { return fmt.Sprintf("owner-%d", i) }
	key := func(i int) string { return fmt.Sprintf("key/%03d", i) }
	body := func(owner, slot, epoch int) []byte {
		family := owner
		if slot%4 == 0 {
			family = 0
		}
		b := src[family]
		off := ((slot*4096 + epoch*8192) % (len(b) - 32768))
		return b[off : off+32768]
	}
	for i := range src {
		if e = s.CreateBucket(bucket(i)); e != nil {
			t.Fatal(e)
		}
		for k := 0; k < 48; k++ {
			if _, e = s.PutObject(bucket(i), key(k), body(i, k, 0), "", nil); e != nil {
				t.Fatal(e)
			}
		}
	}
	rebuild := func() *ownerIndex1074 {
		x := newOwnerIndex1074()
		for i := range src {
			rows, e := s.captureSnapshotEntries(bucket(i), "")
			if e != nil {
				t.Fatal(e)
			}
			for _, r := range rows {
				x.set(t, i, r.Key, ownerRefs1074(t, s, bucket(i), r.Key))
			}
		}
		return x
	}
	measure := func(fn func()) (time.Duration, uint64) {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at := time.Now()
		fn()
		wall := time.Since(at)
		runtime.ReadMemStats(&b)
		return wall, b.TotalAlloc - a.TotalAlloc
	}
	x := rebuild()
	var priorN int
	for epoch := 0; epoch < 9; epoch++ {
		type change struct {
			i, k int
			del  bool
		}
		var changes []change
		if epoch > 0 {
			for i := 0; i < 4; i++ {
				k := (epoch*7 + i*3) % 48
				del := (epoch+i)%3 == 0
				if del {
					if e = s.DeleteObject(bucket(i), key(k)); e != nil {
						t.Fatal(e)
					}
				} else {
					if _, e = s.PutObject(bucket(i), key(k), body(i, k, epoch), "", nil); e != nil {
						t.Fatal(e)
					}
				}
				changes = append(changes, change{i, k, del})
			}
		}
		var indexed [4]ownerStat1074
		incTime, incAlloc := measure(func() {
			for _, c := range changes {
				var refs []chunkRef
				if !c.del {
					refs = ownerRefs1074(t, s, bucket(c.i), key(c.k))
				}
				x.set(t, c.i, key(c.k), refs)
			}
			indexed = x.stats()
		})
		var full *ownerIndex1074
		var fullS [4]ownerStat1074
		fullTime, fullAlloc := measure(func() { full = rebuild(); fullS = full.stats() })
		if !reflect.DeepEqual(x.chunks, full.chunks) || indexed != fullS {
			t.Fatal("incremental map differs")
		}
		for i, r := range indexed {
			res, e := s.computeStats(statsScope{bucket: bucket(i)})
			if e != nil {
				t.Fatal(e)
			}
			if r.refs != res.LogicalChunkReferenceBytes || r.unique != res.ScopeUniqueChunkBytes || r.exclusive != res.ScopeExclusiveChunkBytes || r.shared != res.ScopeSharedChunkBytes || r.nrefs != res.LogicalChunkReferenceCount || r.nuniq != res.ScopeUniqueChunkCount {
				t.Fatalf("owner %d reference %+v != native %+v", i, r, res)
			}
		}
		totalRoots, totalRefs := 0, 0
		for _, rs := range x.roots {
			totalRoots += len(rs)
			for _, r := range rs {
				totalRefs += len(r)
			}
		}
		t.Logf("ownerindex1074 epoch=%d changes=%d roots=%d unique_chunks=%d prev=%d refs=%d inc_ns=%d inc_alloc=%d rebuild_ns=%d rebuild_alloc=%d stats=%+v", epoch, len(changes), totalRoots, len(x.chunks), priorN, totalRefs, incTime.Nanoseconds(), incAlloc, fullTime.Nanoseconds(), fullAlloc, indexed)
		priorN = len(x.chunks)
	}
	s.Close()
	s = nil
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(x.chunks, rebuild().chunks) {
		t.Fatal("reopened full inventory mismatch")
	}
}
