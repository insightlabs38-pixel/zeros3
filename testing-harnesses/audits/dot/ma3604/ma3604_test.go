package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"os"
	"runtime"
	"testing"
	"time"
)

type ma3604Sink struct {
	h      hash.Hash
	n      int
	sample bool
	peak   uint64
}

func (w *ma3604Sink) Write(b []byte) (int, error) {
	w.n += len(b)
	if w.sample {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		if m.HeapAlloc > w.peak {
			w.peak = m.HeapAlloc
		}
	}
	return w.h.Write(b)
}

type ma3604ErrWriter struct{}

func (ma3604ErrWriter) Write([]byte) (int, error) { return 0, errors.New("pair witness writer closed") }

func TestMA3604VersionOutputExact(t *testing.T) {
	date := time.Unix(1760000000, 399001177).UTC()
	hist := []*historyVersionEntry{
		{versionID: "id<&é", size: 73, etag: "000aa", contentType: "plain/é+test", archivedAt: date},
		{versionID: "id-with-newer", size: 0, etag: "", contentType: "", archivedAt: date.Add(time.Hour), reason: historyReasonDeleted},
	}
	cur := &objectEntry{manifestUUID: "new-id<&", size: 53, etag: "000bb", contentType: "text/html;q=\"å\""}
	for _, h := range [][]*historyVersionEntry{nil, hist[:1], hist} {
		for _, v := range []*objectEntry{nil, cur} {
			for _, asJSON := range []bool{false, true} {
				var before, after bytes.Buffer
				mustOK(t, ma3604WriteVersions(&before, h, v, asJSON, false))
				mustOK(t, ma3604WriteVersions(&after, h, v, asJSON, true))
				if !bytes.Equal(before.Bytes(), after.Bytes()) {
					t.Fatalf("different byte output\nstock: %s\nbounded: %s", before.Bytes(), after.Bytes())
				}
				if e := ma3604WriteVersions(ma3604ErrWriter{}, h, v, asJSON, true); e == nil {
					t.Fatal("suppressed output failure")
				}
			}
		}
	}
	t.Log("MA3604 exact: nil/current/newest-first/deleted/escaped text and JSON output")
}
func TestMA3604Price(t *testing.T) {
	for _, n := range []int{128, 8192, 65536} {
		for _, asJSON := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%v", n, asJSON), func(t *testing.T) {
				h := make([]*historyVersionEntry, n)
				for i := range h {
					h[i] = &historyVersionEntry{versionID: fmt.Sprintf("%038d", i), size: int64(i * 1024), etag: fmt.Sprintf("%032x", i), contentType: "application/std", archivedAt: time.Unix(1760000000+int64(i), int64(i)*100031), seq: uint64(i)}
					if i%11 == 0 {
						h[i].reason = historyReasonDeleted
					}
				}
				oracle := &ma3604Sink{h: sha256.New()}
				mustOK(t, ma3604WriteVersions(oracle, h, nil, asJSON, false))
				rounds := 5
				if os.Getenv("MA3604_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					order := []int{0, 1, 2}
					if r%2 != 0 {
						order = []int{2, 1, 0}
					}
					for _, m := range order {
						runtime.GC()
						sink := &ma3604Sink{h: sha256.New()}
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						ts := time.Now()
						mustOK(t, ma3604WriteVersions(sink, h, nil, asJSON, m == 1))
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&b)
						if sink.n != oracle.n || !bytes.Equal(sink.h.Sum(nil), oracle.h.Sum(nil)) {
							t.Fatal("written bytes differ")
						}
						t.Logf("MA3604 price n=%d json=%v r=%d mode=%d ns=%d alloc=%d bytes=%d", n, asJSON, r, m, ns, b.TotalAlloc-a.TotalAlloc, sink.n)
					}
				}
				if n == 65536 {
					for mode := 0; mode < 2; mode++ {
						runtime.GC()
						sink := &ma3604Sink{h: sha256.New(), sample: true}
						var a runtime.MemStats
						runtime.ReadMemStats(&a)
						mustOK(t, ma3604WriteVersions(sink, h, nil, asJSON, mode == 1))
						if sink.n != oracle.n || !bytes.Equal(sink.h.Sum(nil), oracle.h.Sum(nil)) {
							t.Fatal("observed bytes differ")
						}
						t.Logf("MA3604 writes n=%d json=%v mode=%d firstHeap=%d emittedHeap=%d", n, asJSON, mode, a.HeapAlloc, sink.peak)
					}
				}
			})
		}
	}
	t.Log("MA3604 exact: all timed output hashes and counts equal the stock")
}
