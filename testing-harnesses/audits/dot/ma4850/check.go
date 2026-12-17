package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var ma4850Body []byte

func TestMA4850ColdCatalog(t *testing.T) {
	old := coldPagesMA4850.Load()
	defer func() { coldPagesMA4850.Store(old); ma4850Body = nil }()
	for _, shared := range []bool{false, true} {
		t.Run(fmt.Sprintf("shared=%v", shared), func(t *testing.T) {
			srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
			defer cleanup()
			s := srv.store
			mustOK(t, s.enableSnapshotPages())
			_, err := s.PutObject("b", "seed", []byte("verified catalog leaf"), "text/plain", nil)
			mustOK(t, err)
			seeds, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seeds) != 1 {
				t.Fatal("need one real manifest")
			}
			var summaries []snapshotSummary
			for i := range 16 {
				rows := make([]snapshotEntryV1, 1024)
				for j := range rows {
					rows[j] = seeds[0]
					rows[j].Key = fmt.Sprintf("p/%09d", j)
					if !shared {
						rows[j].Key = fmt.Sprintf("p/%03d/%09d", i, j)
					}
				}
				id := newUUIDv7()
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}
				mustOK(t, s.publishSnapshot(d))
				summaries = append(summaries, summarizeSnapshot(d))
			}
			slices.SortFunc(summaries, func(a, b snapshotSummary) int { return strings.Compare(a.SnapshotID, b.SnapshotID) })
			expected, err := json.Marshal(snapshotListResponse{Snapshots: summaries})
			mustOK(t, err)
			var verifiedBaseline int64
			for r := range 3 {
				for j := range 3 {
					arm := (r + j) % 3
					mode := int32(1)
					if arm == 1 {
						mode = 2
					}
					coldPagesMA4850.Store(mode)
					for _, e := range summaries {
						s.snapMemoForget(e.SnapshotID)
					}
					ma4850Body = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					r0, d0 := coldReadsMA4850.Load(), coldDecodesMA4850.Load()
					start := time.Now()
					resp, body, err := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
					ns := time.Since(start).Nanoseconds()
					if err != nil || resp.StatusCode != http.StatusOK {
						t.Fatalf("signed listing failed %v %v", resp, err)
					}
					ma4850Body = body
					runtime.ReadMemStats(&b)
					if !bytes.Equal(body, expected) {
						t.Fatal("cold signed listing changed")
					}
					nr, nd := coldReadsMA4850.Load()-r0, coldDecodesMA4850.Load()-d0
					if verifiedBaseline == 0 {
						verifiedBaseline = nr
					}
					if nr != verifiedBaseline || nr == 0 || (mode == 1 && nd != nr) || (!shared && nd != nr) || (shared && mode == 2 && nd >= nr) {
						t.Fatalf("unexpected verification/decode geometry reads=%d decodes=%d base=%d", nr, nd, verifiedBaseline)
					}
					t.Logf("MA4850 shared=%t round=%d arm=%d reads=%d decodes=%d alloc=%d ns=%d", shared, r, arm, nr, nd, b.TotalAlloc-a.TotalAlloc, ns)
					// A genuinely warm repeat still recognizes existing memo state.
					r0 = coldReadsMA4850.Load()
					resp, body, err = cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
					if err != nil || resp.StatusCode != http.StatusOK || !bytes.Equal(body, expected) || coldReadsMA4850.Load() != r0 {
						t.Fatal("warm response fell through to the cold decoder")
					}
				}
			}
		})
	}
}

func TestMA4850CurrentPageStillRequired(t *testing.T) {
	srv, _, _, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	mustOK(t, s.enableSnapshotPages())
	_, err := s.PutObject("b", "seed", []byte("representative snapshot"), "text/plain", nil)
	mustOK(t, err)
	rows, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: rows}))
	stored, err := os.ReadFile(s.snapshotPath(id))
	mustOK(t, err)
	idx, err := decodeSnapshotPageIndex(stored)
	mustOK(t, err)
	cached := &decodedCatalogPagesMA4850{enabled: true}
	for range 2 {
		_, _, err := s.decodeStoredSnapshotWithPagesMA4850(stored, nil, cached)
		mustOK(t, err)
	}
	if _, ok := cached.cache[idx.root]; !ok {
		t.Fatal("fixture did not prime verified parse")
	}
	path := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(idx.root[:]))
	good, err := os.ReadFile(path)
	mustOK(t, err)
	bad := bytes.Clone(good)
	bad[len(bad)-1] ^= 1
	mustOK(t, os.WriteFile(path, bad, 0600))
	var message string
	for _, decoder := range []*decodedCatalogPagesMA4850{nil, cached} {
		_, raw, e := s.decodeStoredSnapshotWithPagesMA4850(stored, nil, decoder)
		if !errors.Is(e, errSnapshotCorrupt) || raw != nil {
			t.Fatalf("invalid current page yielded %v", e)
		}
		if message == "" {
			message = e.Error()
		} else if message != e.Error() {
			t.Fatal("changed page refusal")
		}
	}
	mustOK(t, os.WriteFile(path, good, 0600))
	_, _, err = s.decodeStoredSnapshotWithPagesMA4850(stored, nil, cached)
	mustOK(t, err)
}
