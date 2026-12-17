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
	"testing"
	"time"
)

func TestMA4868SignedColdAndWarmCatalog(t *testing.T) {
	for _, shape := range []string{"legacy", "mixed", "late", "spread"} {
		t.Run(shape, func(t *testing.T) {
			srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
			defer cleanup()
			s := srv.store
			if shape != "legacy" {
				mustOK(t, s.enableSnapshotPages())
			}
			_, e := s.PutObject("b", "seed", []byte("verified payload"), "text/plain", nil)
			mustOK(t, e)
			seed, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			if len(seed) != 1 {
				t.Fatal("wrong seed")
			}
			want := snapshotListResponse{Snapshots: make([]snapshotSummary, 0, 16)}
			for i := range 16 {
				rows := make([]snapshotEntryV1, 1024)
				for j := range rows {
					rows[j] = seed[0]
					switch {
					case shape == "mixed" && j < 768, shape == "late" && i >= 10:
						rows[j].Key = fmt.Sprintf("p/%09d", j)
					default:
						rows[j].Key = fmt.Sprintf("z/%03d/%09d", i, j)
					}
				}
				id := fmt.Sprintf("018f0abc-%04x-7000-8000-%012x", i, i)
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", Entries: rows}
				mustOK(t, s.publishSnapshot(d))
				want.Snapshots = append(want.Snapshots, summarizeSnapshot(d))
			}
			b, e := json.Marshal(want)
			mustOK(t, e)
			for r := range 3 {
				status, got, e := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
				if e != nil || status.StatusCode != http.StatusOK || !bytes.Equal(b, got) {
					t.Fatalf("catalog changed round=%d %v %v", r, status, e)
				}
			}
			q := zeros3SnapshotShowPath + "?id=" + want.Snapshots[0].SnapshotID
			r, got, e := cfg.signAndDo(t.Context(), http.MethodGet, q, nil, nil)
			mustOK(t, e)
			expect, e := json.Marshal(snapshotShowResponse{snapshotSummary: want.Snapshots[0]})
			mustOK(t, e)
			if r.StatusCode != http.StatusOK || !bytes.Equal(got, expect) {
				t.Fatal("ordinary point summary changed")
			}
		})
	}
}

func TestMA4868CurrentPageStillRequired(t *testing.T) {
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
	cached := &decodedCatalogPages{enabled: true}
	for range 2 {
		_, _, err := s.decodeStoredSnapshotWithPages(stored, nil, cached)
		mustOK(t, err)
	}
	probe := &decodedCatalogPages{enabled: true, probe: true}
	for i := range 9 {
		_, _, e := s.decodeStoredSnapshotWithPages(stored, nil, probe)
		mustOK(t, e)
		if i < 8 && (!probe.probe || probe.retained != 0) {
			t.Fatal("decoded cache admitted before eight matching reads")
		}
	}
	if probe.probe || probe.repeats != 8 || probe.retained == 0 {
		t.Fatal("shared cache did not admit")
	}
	expiring := &decodedCatalogPages{enabled: true, probe: true, probes: 127}
	_, _, e := s.decodeStoredSnapshotWithPages(stored, nil, expiring)
	mustOK(t, e)
	if expiring.enabled || expiring.retained != 0 {
		t.Fatal("probe did not expire without sharing")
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
	for _, decoder := range []*decodedCatalogPages{nil, cached} {
		_, raw, e := s.decodeStoredSnapshotWithPages(stored, nil, decoder)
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
	_, _, err = s.decodeStoredSnapshotWithPages(stored, nil, cached)
	mustOK(t, err)
}
