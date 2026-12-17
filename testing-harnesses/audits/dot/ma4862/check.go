package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"syscall"
	"testing"
	"time"
)

var ma4862Body []byte

func ma4862CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4862EarlyAdmission(t *testing.T) {
	old := coldPagesMA4850.Load()
	defer func() { coldPagesMA4850.Store(old); ma4862Body = nil }()
	for _, shape := range []string{"mixed", "late", "spread"} {
		t.Run(shape, func(t *testing.T) {
			srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
			defer cleanup()
			s := srv.store
			mustOK(t, s.enableSnapshotPages())
			_, err := s.PutObject("b", "seed", []byte("verified physical fold"), "text/plain", nil)
			mustOK(t, err)
			seeds, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seeds) != 1 {
				t.Fatal("need one real manifest")
			}
			var summaries []snapshotSummary
			for i := range 16 {
				rows := make([]snapshotEntryV1, 2048)
				for j := range rows {
					rows[j] = seeds[0]
					switch {
					case shape == "mixed" && j < 1536, shape == "late" && i >= 10:
						rows[j].Key = fmt.Sprintf("p/%09d", j)
					default:
						rows[j].Key = fmt.Sprintf("z/%03d/%09d", i, j)
					}
				}
				id := fmt.Sprintf("018f0abc-%04x-7000-8000-%012x", i, i)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: rows}
				mustOK(t, s.publishSnapshot(d))
				summaries = append(summaries, summarizeSnapshot(d))
			}
			expected, err := json.Marshal(snapshotListResponse{Snapshots: summaries})
			mustOK(t, err)
			var checkedBase int64
			for r := range 3 {
				for j := range 4 {
					arm := (r + j) % 4
					mode := int32(1)
					if arm == 1 {
						mode = 2
					} else if arm == 2 {
						mode = 3
					}
					coldPagesMA4850.Store(mode)
					for _, e := range summaries {
						s.snapMemoForget(e.SnapshotID)
					}
					ma4862Body = nil
					runtime.GC()
					maxDecodedHeldMA4856.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					r0, d0 := coldReadsMA4850.Load(), coldDecodesMA4850.Load()
					cpu, start := ma4862CPU(t), time.Now()
					resp, body, err := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
					ns := time.Since(start).Nanoseconds()
					cpu = ma4862CPU(t) - cpu
					if err != nil || resp.StatusCode != 200 || !bytes.Equal(body, expected) {
						t.Fatalf("signed exact list failed: %v %v", resp, err)
					}
					ma4862Body = body
					runtime.ReadMemStats(&b)
					nr, nd := coldReadsMA4850.Load()-r0, coldDecodesMA4850.Load()-d0
					h := maxDecodedHeldMA4856.Load()
					if checkedBase == 0 {
						checkedBase = nr
					}
					if nr != checkedBase || nr == 0 || nd > nr || h > 1<<20 || ((mode == 1 || shape == "spread") && (nd != nr || h != 0)) {
						t.Fatalf("unexpected geometry fresh=%d decodes=%d held=%d", nr, nd, h)
					}
					if mode == 3 {
						if (shape == "late" || shape == "spread") && (h != 0 || nd != nr) {
							t.Fatal("gate failed to revert this roster")
						}
						if shape == "mixed" && (h == 0 || nd >= nr) {
							t.Fatal("gate discarded mixed sharing")
						}
					}
					t.Logf("MA4862 shape=%s r=%d arm=%d checked=%d decodes=%d held=%d alloc=%d cpu_ns=%d ns=%d", shape, r, arm, nr, nd, h, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
