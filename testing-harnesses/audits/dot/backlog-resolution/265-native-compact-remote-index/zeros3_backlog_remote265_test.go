package main

import (
	"bytes"
	"crypto/sha256"

	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"

	"testing"
	"time"
	"unsafe"
)

func TestBacklogRemote265Compact(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, family := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int{1, 2, 4, 8, 128, 512, 2048} {
			b, e := s.newPackBuilder(tierHot, nil, n)
			if e != nil {
				t.Fatal(e)
			}
			have := map[[32]byte]bool{}
			for i := 0; i < n; i++ {
				off := (i * 7919) % (len(raw) - (64 << 10))
				data := raw[off : off+(64<<10)]
				sum := sha256.Sum256(data)
				if have[sum] {
					continue
				}
				have[sum] = true
				b.Add(sum, data)
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			idx, e := buildRemoteReadIndex(f, st.Size(), hex.EncodeToString(b.sum[:]), 0)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			if e = os.Remove(path); e != nil {
				t.Fatal(e)
			}
			ri, e := parseRemoteReadIndex(idx)
			if e != nil {
				t.Fatal(e)
			}
			x, e := parseRemoteReadIndexMode(idx, true)
			if e != nil || (x.compact != nil) != (len(ri.entries) >= 4) {
				t.Fatal("native compact parse", e)
			}
			for _, v := range ri.entries {
				a, ok := x.find(v.off)
				if !ok || !reflect.DeepEqual(a, v) {
					t.Fatal("exact actual native entry")
				}
				a, ok = x.find(v.off + 1)
				b, ok2 := ri.find(v.off + 1)
				if ok != ok2 || !reflect.DeepEqual(a, b) {
					t.Fatal("exact missing lookup")
				}
			}
			old := int64(len(idx)) + int64(cap(ri.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))
			narrow := int64(len(idx)) + int64(cap(x.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))
			if x.compact != nil {
				narrow += 4*int64(cap(x.compact.offsets)) + int64(unsafe.Sizeof(*x.compact))
			}
			if x.cacheBytes() != narrow+int64(unsafe.Sizeof(*x)) {
				t.Fatal("exact native cache charge")
			}
			t.Logf("family=%s actual_records=%d indexed=%d raw=%d old_vector_backing=%d compact_backing=%d", filepath.Base(family), len(entries), len(ri.entries), len(idx), old, narrow)
			r := rand.New(rand.NewSource(265))
			queries := make([]uint64, 65536)
			for i := range queries {
				queries[i] = ri.entries[r.Intn(len(ri.entries))].off
				if i%4 == 0 {
					queries[i]++
				}
			}
			for rep := 0; rep < 4; rep++ {
				for _, use := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var hits int
					var sum uint64
					for _, off := range queries {
						var v remoteReadEntry
						var ok bool
						if use {
							v, ok = x.find(off)
						} else {
							v, ok = ri.find(off)
						}
						if ok {
							hits++
							sum += v.off + uint64(len(v.data))
						}
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("family=%s rows=%d rep=%d compact=%t wall=%s alloc=%d hits=%d sum=%d", filepath.Base(family), len(ri.entries), rep, use, d, b.TotalAlloc-a.TotalAlloc, hits, sum)
				}
			}
			// Verify same bytes returned by the exact source pack read-index builder; no change to persisted sidecar.
			if x.compact != nil && !bytes.Equal(idx, x.compact.raw) {
				t.Fatal("raw source changed")
			}
		}
	}
}
