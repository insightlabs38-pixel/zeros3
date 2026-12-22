package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// DF96: background readers (the optimizer's whole-object loads, planning readers, migration) probe the store
// chunk cache but never fill it; serving reads keep their admission.

func df96Store(t *testing.T) (*Store, map[string][]byte) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	cur := map[string][]byte{}
	for i := range 4 {
		k := fmt.Sprintf("f%d", i)
		cur[k] = b5Text(uint64(9600+i), 1<<20+i*4096)
		for v := range 3 {
			if v > 0 {
				cur[k] = b5Mutate(cur[k], uint64(i*10+v), 6)
			}
			_, err := s.PutObject("b", k, cur[k], "application/octet-stream", nil)
			mustOK(t, err)
		}
	}
	return s, cur
}

func df96Serve(t *testing.T, s *Store, k string) []byte {
	t.Helper()
	_, sm, err := s.headServed("b", k)
	mustOK(t, err)
	rd := s.openServedReader(sm, byteRange{0, sm.man.TotalLength - 1})
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		out = append(out, b...)
		if err == io.EOF {
			return out
		}
		mustOK(t, err)
	}
}

func TestDF96BackgroundLoadsProbeOnly(t *testing.T) {
	s, cur := df96Store(t)
	for range 3 {
		for k, want := range cur {
			_, man, err := s.HeadObject("b", k)
			mustOK(t, err)
			got, err := s.manifestBytes(man)
			mustOK(t, err)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: background load differs", k)
			}
			ra := s.newManifestReaderAt(man)
			buf := make([]byte, 64<<10)
			for off := int64(0); off < man.TotalLength; off += 200 << 10 {
				n, err := ra.ReadAt(buf, off)
				if err != nil && err != io.EOF || !bytes.Equal(buf[:n], want[off:off+int64(n)]) {
					t.Fatalf("%s at %d: planning read differs (%v)", k, off, err)
				}
			}
			ra.close()
		}
	}
	if st := s.ccache.stats(); st.Admits != 0 || st.Entries != 0 {
		t.Fatalf("background loads filled the chunk cache: %+v", st)
	}
	// Serving reads still admit on a repeat, and a background load then takes those chunks.
	for range 2 {
		for k, want := range cur {
			if !bytes.Equal(df96Serve(t, s, k), want) {
				t.Fatalf("%s: served read differs", k)
			}
		}
	}
	st := s.ccache.stats()
	if st.Admits == 0 {
		t.Fatalf("serving reads no longer admit: %+v", st)
	}
	for k, want := range cur {
		_, man, _ := s.HeadObject("b", k)
		got, err := s.manifestBytes(man)
		mustOK(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s: background load differs", k)
		}
	}
	st2 := s.ccache.stats()
	if st2.Admits != st.Admits || st2.Hits <= st.Hits {
		t.Fatalf("background load after warm-up: admits %d -> %d, hits %d -> %d", st.Admits, st2.Admits, st.Hits, st2.Hits)
	}
}

// An optimizer pass with no serving traffic leaves the chunk cache empty, keeps its outcome, and authority
// bodies read by the background path afterwards (delta records) do not fill it either; served reads of the
// same bodies do.
func TestDF96OptimizeLeavesServingCache(t *testing.T) {
	s, cur := df96Store(t)
	rep, err := s.AuthorityOptimize(t.Context(), defaultServeOptimizePolicy())
	mustOK(t, err)
	if rep.Applied == 0 {
		t.Fatal("nothing applied")
	}
	if st := s.ccache.stats(); st.Admits != 0 {
		t.Fatalf("optimize filled the chunk cache: %+v", st)
	}
	for range 2 {
		for k, want := range cur {
			_, man, _ := s.HeadObject("b", k)
			got, err := s.manifestBytes(man)
			mustOK(t, err)
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: background load of the optimized body differs", k)
			}
		}
	}
	if st := s.ccache.stats(); st.Admits != 0 {
		t.Fatalf("background authority reads filled the chunk cache: %+v", st)
	}
	for range 2 {
		for k, want := range cur {
			if !bytes.Equal(df96Serve(t, s, k), want) {
				t.Fatalf("%s: served read differs", k)
			}
		}
	}
	if st := s.ccache.stats(); st.Admits == 0 {
		t.Fatalf("served authority reads no longer admit: %+v", st)
	}
	b4Check(t, s, cur)
}

// A probe-only context never offers a piece, and never sights one at the door.
func TestDF96ProbeOnlyContext(t *testing.T) {
	s, cur := df96Store(t)
	_, err := s.AuthorityOptimize(t.Context(), defaultServeOptimizePolicy())
	mustOK(t, err)
	for k := range cur {
		_, man, _ := s.HeadObject("b", k)
		for range 3 {
			rd, err := s.authOpenServedFor(man, [32]byte{}, byteRange{0, man.TotalLength - 1}, true)
			mustOK(t, err)
			if rd == nil {
				continue // CDC body: covered by TestDF96BackgroundLoadsProbeOnly
			}
			for {
				_, err := rd.next()
				if err == io.EOF {
					break
				}
				mustOK(t, err)
			}
			rd.close()
		}
	}
	st := s.ccache.stats()
	if st.Admits != 0 {
		t.Fatalf("probe-only authority contexts admitted: %+v", st)
	}
	for i := range s.ccache.shards {
		for j := range s.ccache.shards[i].door {
			if s.ccache.shards[i].door[j].Load() != 0 {
				t.Fatal("a probe-only context sighted a chunk at the door")
			}
		}
	}
}

// Plan-cache entries written with pooled writers (DF96) are byte-identical to entries written with a fresh
// writer, after the pool's writers were used by other codec work at the same level.
func TestDF96PlanCachePooledWriter(t *testing.T) {
	small := rgPlanSmallEntry
	rgPlanSmallEntry = -1 // DF125: the payload is read back from the entry's own file
	t.Cleanup(func() { rgPlanSmallEntry = small })
	c := &rgPlanCache{dir: filepath.Join(t.TempDir(), "pc"), budget: 1 << 30, start: time.Now(), used: map[string]bool{}}
	for i := range 40 {
		raw := b5Text(uint64(9700+i), 1000+i*3001)
		if i%3 == 0 { // dirty a pooled writer with unrelated data at the same level
			var junk bytes.Buffer
			w := xdFlateGet(flate.BestSpeed, &junk)
			w.Write(genRandomBytes(int64(i), 70000))
			xdFlatePut(flate.BestSpeed, w)
		}
		var k [32]byte
		k[0], k[1] = byte(i), 'k'
		c.put('O', k, raw)
		file, err := os.ReadFile(c.path('O', k))
		mustOK(t, err)
		var z bytes.Buffer
		zw, _ := flate.NewWriter(&z, flate.BestSpeed)
		zw.Write(raw)
		zw.Close()
		if payload := file[37+4 : len(file)-4]; !bytes.Equal(payload, z.Bytes()) {
			t.Fatalf("entry %d: payload differs from a fresh writer's", i)
		}
		if got := c.get('O', k); !bytes.Equal(got, raw) {
			t.Fatalf("entry %d: round trip differs", i)
		}
	}
}
