package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"testing"
	"time"
)

var ma4838BodySink []byte

func TestMA4838DescriptorAndSignedView(t *testing.T) {
	old := reserveVerifiedRowsMA4838
	defer func() { reserveVerifiedRowsMA4838 = old; ma4838BodySink = nil }()
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srv.store
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("portable descendant fixture"), "text/plain", nil)
			mustOK(t, err)
			seeds, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seeds) != 1 {
				t.Fatal("missing captured seed")
			}
			for _, n := range []int{64, 24000} {
				entries := make([]snapshotEntryV1, n)
				for i := range entries {
					entries[i] = seeds[0]
					entries[i].Key = fmt.Sprintf("p/%09d", i)
					if i%32 == 0 {
						entries[i].Key += "-é<&"
					}
				}
				id := newUUIDv7()
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 9).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: entries}))
				path := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
				var want [32]byte
				for r := range 3 {
					for k := range 3 {
						arm := (r + k) % 3
						reserveVerifiedRowsMA4838 = arm == 1
						ma4838BodySink = nil
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						begin := time.Now()
						response, body, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
						elapsed := time.Since(begin).Nanoseconds()
						if err != nil || response.StatusCode != 200 {
							t.Fatalf("signed view failed: %v %v", response, err)
						}
						ma4838BodySink = body
						runtime.ReadMemStats(&b)
						digest := sha256.Sum256(body)
						if want == [32]byte{} {
							want = digest
						}
						if digest != want {
							t.Fatal("changed signed view")
						}
						t.Logf("MA4838 paged=%t n=%d round=%d arm=%d ns=%d allocated=%d digest=%x",
							paged, n, r, arm, elapsed, b.TotalAlloc-a.TotalAlloc, digest)
					}
				}
				reserveVerifiedRowsMA4838 = false
				_, rawBase, e := s.readSnapshotFrame(id)
				mustOK(t, e)
				reserveVerifiedRowsMA4838 = true
				_, rawCandidate, e := s.readSnapshotFrame(id)
				mustOK(t, e)
				if !bytes.Equal(rawBase, rawCandidate) {
					t.Fatal("portable frame caller lost bytes")
				}
				if paged && n >= 4096 {
					physical, e := os.ReadFile(s.snapshotPath(id))
					mustOK(t, e)
					idx, e := decodeSnapshotPageIndex(physical)
					mustOK(t, e)
					for _, count := range []uint64{1024, uint64(n) + 1} {
						idx.rows = count
						mustOK(t, os.WriteFile(s.snapshotPath(id), encodeSnapshotPageIndex(idx), 0600))
						var message string
						for _, choice := range []bool{false, true} {
							reserveVerifiedRowsMA4838 = choice
							_, e = s.readSnapshot(id)
							if !errors.Is(e, errSnapshotCorrupt) {
								t.Fatalf("inconsistent count accepted count=%d choice=%v err=%v", count, choice, e)
							}
							if message == "" {
								message = e.Error()
							} else if message != e.Error() {
								t.Fatal("count error changed")
							}
							response, _, e := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
							if e != nil || response.StatusCode == http.StatusOK {
								t.Fatalf("invalid descriptor used for signed show: %v %v", response, e)
							}
						}
						t.Logf("same signed count refusal count=%d", count)
					}
					mustOK(t, os.WriteFile(s.snapshotPath(id), physical, 0600))
				}
			}
		})
	}
}
func TestMA4838SignedRestoreViews(t *testing.T) {
	old := reserveVerifiedRowsMA4838
	reserveVerifiedRowsMA4838 = true
	defer func() { reserveVerifiedRowsMA4838 = old }()
	t.Run("restore-differential", TestDF121RestoreDifferential)
	t.Run("snapshot-witness", TestDF100RestoreCommitWitness)
}
