package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"testing"
	"time"
)

var ma4840Sink []byte

func TestMA4840SignedWarmCatalog(t *testing.T) {
	old := reuseSnapshotScratchMA4840
	defer func() { reuseSnapshotScratchMA4840 = old; ma4840Sink = nil }()
	for _, shape := range []string{"legacy", "shared", "spread"} {
		t.Run(shape, func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srv.store
			if shape != "legacy" {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("verified snapshot catalogue"), "text/plain", nil)
			mustOK(t, err)
			seed, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seed) != 1 {
				t.Fatal("missing real seed")
			}
			for _, count := range []int{2, 96} {
				var published []string
				for i := len(published); i < count; i++ {
					id := newUUIDv7()
					rows := make([]snapshotEntryV1, 32)
					for j := range rows {
						rows[j] = seed[0]
						if shape == "spread" {
							rows[j].Key = fmt.Sprintf("p/%04d/%04d", i, j)
						} else {
							rows[j].Key = fmt.Sprintf("p/%04d", j)
						}
					}
					mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
						CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}))
					published = append(published, id)
				}
				for _, id := range published {
					_, err := s.readSnapshot(id)
					mustOK(t, err)
				}
				var digest [32]byte
				for round := range 3 {
					for j := range 3 {
						arm := (round + j) % 3
						reuseSnapshotScratchMA4840 = arm == 1
						ma4840Sink = nil
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						res, raw, err := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
						ns := time.Since(start).Nanoseconds()
						if err != nil || res.StatusCode != 200 {
							t.Fatalf("signed list %v %v", res, err)
						}
						ma4840Sink = raw
						runtime.ReadMemStats(&b)
						got := sha256.Sum256(raw)
						if digest == [32]byte{} {
							digest = got
							var reply snapshotListResponse
							mustOK(t, json.Unmarshal(raw, &reply))
							if len(reply.Snapshots) != count {
								t.Fatalf("got %d want %d", len(reply.Snapshots), count)
							}
						}
						if got != digest {
							t.Fatal("signed list changed")
						}
						t.Logf("MA4840 shape=%s n=%d round=%d arm=%d alloc=%d ns=%d digest=%x", shape, count, round, arm, b.TotalAlloc-a.TotalAlloc, ns, got)
					}
				}
				for _, id := range published {
					mustOK(t, s.deleteSnapshot(id))
				}
			}
		})
	}
}

func TestMA4840OwnerMemo(t *testing.T) {
	old := reuseSnapshotScratchMA4840
	reuseSnapshotScratchMA4840 = true
	defer func() { reuseSnapshotScratchMA4840 = old }()
	t.Run("stored", TestDF89SnapshotMemoFollowsStoredBytes)
	t.Run("page", TestDF89SnapshotMemoRereadsPages)
	t.Run("graph", TestDF89GraphMarkUsesMemo)
	t.Run("roots", TestDF93SnapshotRootMemo)
}
