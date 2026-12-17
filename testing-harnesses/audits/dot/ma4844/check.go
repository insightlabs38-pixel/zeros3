package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"testing"
	"time"
)

var ma4844Sink []byte

func TestMA4844Progressive(t *testing.T) {
	old := pagedGrowthMA4844.Load()
	defer func() { pagedGrowthMA4844.Store(old); ma4844Sink = nil }()
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	mustOK(t, s.enableSnapshotPages())
	_, err := s.PutObject("b", "seed", []byte("paged capacity holdout"), "text/plain", nil)
	mustOK(t, err)
	seeds, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	if len(seeds) != 1 {
		t.Fatal("missing seed")
	}
	for _, n := range []int{1500, 5000, 24000} {
		t.Run(fmt.Sprintf("rows=%d", n), func(t *testing.T) {
			rows := make([]snapshotEntryV1, n)
			for i := range rows {
				rows[i] = seeds[0]
				rows[i].Key = fmt.Sprintf("row/%08d", i)
				if i%5 == 1 {
					rows[i].Key += "-é<&"
				}
			}
			id := newUUIDv7()
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
				CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: rows}
			mustOK(t, s.publishSnapshot(d))
			p := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
			reference, err := json.Marshal(snapshotShowResponse{snapshotSummary: summarizeSnapshot(d), Entries: d.Entries})
			mustOK(t, err)
			digest := sha256.Sum256(reference)
			original, err := os.ReadFile(s.snapshotPath(id))
			mustOK(t, err)
			index, err := decodeSnapshotPageIndex(original)
			mustOK(t, err)
			if index.rows != uint64(n) {
				t.Fatal("wrong physical paged fixture count")
			}
			index.rows = 32768
			partial := encodeSnapshotPageIndex(index)
			var badMessage string
			for r := range 3 {
				for j := range 4 {
					arm := (r + j) % 4
					mode := arm
					if arm == 3 {
						mode = 0
					}
					pagedGrowthMA4844.Store(int32(mode))
					ma4844Sink = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					out, body, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, p, nil, nil, 4*maxSnapshotPayload)
					ns := time.Since(start).Nanoseconds()
					if err != nil || out.StatusCode != http.StatusOK {
						t.Fatalf("signed paged show %v %v", out, err)
					}
					ma4844Sink = body
					runtime.ReadMemStats(&b)
					if sha256.Sum256(body) != digest {
						t.Fatal("changed signed body")
					}
					t.Logf("MA4844 complete n=%d round=%d arm=%d alloc=%d ns=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, ns)

					runtime.ReadMemStats(&a)
					got, wire, err := s.decodeStoredSnapshot(partial, nil)
					runtime.ReadMemStats(&b)
					if !errors.Is(err, errSnapshotCorrupt) || wire != nil || len(got.Entries) != n {
						t.Fatalf("wrong partial internal result n=%d frame=%d rows=%d err=%v", n, len(wire), len(got.Entries), err)
					}
					if badMessage == "" {
						badMessage = err.Error()
					} else if badMessage != err.Error() {
						t.Fatal("changed refused-count message")
					}
					t.Logf("MA4844 partial n=%d round=%d arm=%d alloc=%d cap=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, cap(got.Entries))
				}
			}
		})
	}
}
