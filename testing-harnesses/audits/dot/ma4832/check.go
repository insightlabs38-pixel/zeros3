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

var ma4832BodySink []byte

func TestMA4832DescriptorAndSignedView(t *testing.T) {
	old := boundedPortableViewMA4832
	defer func() { boundedPortableViewMA4832 = old; ma4832BodySink = nil }()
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
						boundedPortableViewMA4832 = arm == 1
						ma4832BodySink = nil
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						begin := time.Now()
						response, body, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
						elapsed := time.Since(begin).Nanoseconds()
						if err != nil || response.StatusCode != 200 {
							t.Fatalf("signed view failed: %v %v", response, err)
						}
						ma4832BodySink = body
						runtime.ReadMemStats(&b)
						digest := sha256.Sum256(body)
						if want == [32]byte{} {
							want = digest
						}
						if digest != want {
							t.Fatal("changed signed view")
						}
						t.Logf("MA4832 paged=%t n=%d round=%d arm=%d ns=%d allocated=%d digest=%x",
							paged, n, r, arm, elapsed, b.TotalAlloc-a.TotalAlloc, digest)
					}
				}
				boundedPortableViewMA4832 = false
				_, rawBase, e := s.readSnapshotFrame(id)
				mustOK(t, e)
				boundedPortableViewMA4832 = true
				_, rawCandidate, e := s.readSnapshotFrame(id)
				mustOK(t, e)
				if !bytes.Equal(rawBase, rawCandidate) {
					t.Fatal("portable frame caller lost bytes")
				}
				_, withoutFrame, _, e := s.readSnapshotFrameNeedMA4832(id, false)
				mustOK(t, e)
				if (paged && n >= 4096) != (withoutFrame == nil) {
					t.Fatalf("wrong frame materialization path rows=%d paged=%v", n, paged)
				}
				if paged && n >= 4096 {
					physical, e := os.ReadFile(s.snapshotPath(id))
					mustOK(t, e)
					idx, e := decodeSnapshotPageIndex(physical)
					mustOK(t, e)
					idx.legacy[0] ^= 1
					mustOK(t, os.WriteFile(s.snapshotPath(id), encodeSnapshotPageIndex(idx), 0600))
					for _, choice := range []bool{false, true} {
						boundedPortableViewMA4832 = choice
						_, e = s.readSnapshot(id)
						if !errors.Is(e, errSnapshotCorrupt) {
							t.Fatalf("portable identity mismatch accepted choice=%v err=%v", choice, e)
						}
						response, _, e := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
						if e != nil || response.StatusCode == http.StatusOK {
							t.Fatalf("invalid descriptor used for signed show: %v %v", response, e)
						}
					}
					mustOK(t, os.WriteFile(s.snapshotPath(id), physical, 0600))
				}
			}
		})
	}
}
func TestMA4832SignedRestoreViews(t *testing.T) {
	old := boundedPortableViewMA4832
	boundedPortableViewMA4832 = true
	defer func() { boundedPortableViewMA4832 = old }()
	t.Run("restore-differential", TestDF121RestoreDifferential)
	t.Run("snapshot-witness", TestDF100RestoreCommitWitness)
}
