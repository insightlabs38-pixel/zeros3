package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func genFixture159(t *testing.T, n, bucketCount, historyCount int) (*nsGen, func() error, *os.File, int64) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = s.Close() })
	ov := newBulkOverlay[*objectEntry]()
	hist := newBulkOverlay[[]*historyVersionEntry]()
	buckets := make([]nsBucketRec, bucketCount)
	day := time.Unix(1733123991, 0)
	for i := range bucketCount {
		buckets[i] = nsBucketRec{Name: fmt.Sprintf("rg-%05d", i), Created: day}
	}
	for i := 0; i < n; i++ {
		b := &buckets[i%bucketCount]
		b.Count++
		key := fmt.Sprintf("opaque/ledger/timeline/checkpoint/segment-%08d/output", i)
		kk := nsKey(b.Name, key)
		raw := sha256.Sum256([]byte(kk))
		v := &objectEntry{manifestUUID: fmt.Sprintf("018983f4-1eca-7b9d-a467-%012x", i), manifestSHA256: raw, size: int64(16 + i%16384), etag: fmt.Sprintf("%x", raw[:16]), contentType: "application/octet-stream", seq: uint64(i + 1)}
		ov.set(kk, v)
		if historyCount > 0 && i%5 == 0 {
			xs := make([]*historyVersionEntry, historyCount)
			for h := range xs {
				xs[h] = &historyVersionEntry{versionID: fmt.Sprintf("018983f4-1eca-7b9d-a468-%012x", uint64(i)<<14|uint64(h)), manifestUUID: v.manifestUUID,
					manifestSHA256: raw, size: v.size, etag: v.etag, contentType: v.contentType, archivedAt: day, reason: historyReasonOverwritten, seq: uint64(i*historyCount + h + 1)}
			}
			hist.set(kk, xs)
		}
	}
	ov.seal()
	hist.seal()
	g, path, e := s.nsWriteGeneration(&nsSnapshot{objOv: ov, histOv: hist, buckets: buckets})
	if e != nil {
		t.Fatal(e)
	}
	g.release()
	t.Cleanup(func() { _ = os.Remove(path) })
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	q, verify, e := openNSGen(f, nil)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(q.release)
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	return q, verify, f, st.Size() - sha256.Size
}

func TestMA159NamespaceProof(t *testing.T) {
	for _, x := range []struct {
		name    string
		n, k, h int
	}{
		{"empty", 0, 1, 0}, {"small", 700, 17, 2}, {"large", 60000, 23, 3}, {"mixed", 16000, 192, 15},
	} {
		g, verify, f, body := genFixture159(t, x.n, x.k, x.h)
		sizes := []int{-1, 128 << 10, -131072, 131073, -131073}
		for rep := range 5 {
			for j := range sizes {
				mode := sizes[(j+rep)%len(sizes)]
				counter := &reads159{r: f}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				var e error
				if mode == -1 {
					e = verify()
					if e == nil {
						e = g.check()
					}
					counter.n = body + 32
					counter.calls = (body+(1<<20)-1)/(1<<20) + 1
					for _, t := range []nsDirectory{g.meta.Obj, g.meta.Hist} {
						for _, sz := range t.Len {
							counter.n += int64(sz)
							counter.calls++
						}
					}
				} else {
					if mode < -1 {
						e = scanParallel159(g, counter, body, 131072, mode == -131073)
					} else {
						e = scanGeneration159(g, counter, body, 131072, mode == 131073)
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatalf("%s %d: %v", x.name, mode, e)
				}
				fmt.Printf("MA159PROOF %s %d %d %d %d %d %d %d\n", x.name, rep, mode, body, counter.n, counter.calls, ns, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
