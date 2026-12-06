package main

import (
	"crypto/sha256"
	"fmt"
	"os"
 "strings"
	"testing"
	"time"
)

func genFixture159(t *testing.T, n, bucketCount, historyCount int, shape string) (*nsGen, func() error, *os.File, int64) {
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
		switch shape {
 case "long": key = strings.Repeat("dataset/retention/window/", 35) + key
 case "random": key = fmt.Sprintf("%x",sha256.Sum256([]byte(key)))
 case "short": key = fmt.Sprintf("%07x",i)
 }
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
