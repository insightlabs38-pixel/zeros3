package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var ma4852Sink []byte

func TestMA4852RootHint(t *testing.T) {
	old := pagedGrowthMA4852.Load()
	defer func() { pagedGrowthMA4852.Store(old); ma4852Sink = nil }()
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
					pagedGrowthMA4852.Store(int32(mode))
					ma4852Sink = nil
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					out, body, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, p, nil, nil, 4*maxSnapshotPayload)
					ns := time.Since(start).Nanoseconds()
					if err != nil || out.StatusCode != http.StatusOK {
						t.Fatalf("signed paged show %v %v", out, err)
					}
					ma4852Sink = body
					runtime.ReadMemStats(&b)
					if sha256.Sum256(body) != digest {
						t.Fatal("changed signed body")
					}
					t.Logf("MA4852 complete n=%d round=%d arm=%d alloc=%d ns=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, ns)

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
					t.Logf("MA4852 partial n=%d round=%d arm=%d alloc=%d cap=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, cap(got.Entries))
				}
			}
		})
	}
}

func TestMA4852MissingLatePage(t *testing.T) {
	old := pagedGrowthMA4852.Load()
	defer pagedGrowthMA4852.Store(old)
	srv, _, _, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	mustOK(t, s.enableSnapshotPages())
	_, err := s.PutObject("b", "seed", []byte("later page unavailable"), "text/plain", nil)
	mustOK(t, err)
	seeds, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	if len(seeds) != 1 {
		t.Fatal("missing real seed")
	}
	rows := make([]snapshotEntryV1, 5000)
	for i := range rows {
		rows[i] = seeds[0]
		rows[i].Key = fmt.Sprintf("p/%08d", i)
	}
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}))
	stored, err := os.ReadFile(s.snapshotPath(id))
	mustOK(t, err)
	i, err := decodeSnapshotPageIndex(stored)
	mustOK(t, err)
	var absent string
	var count int
	_, _, err = walkMetadataTree(i.root, func(sum [32]byte) ([]byte, error) {
		path := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(sum[:]))
		data, e := os.ReadFile(path)
		if e != nil {
			return nil, e
		}
		lev, page, e := decodeMetadataPage(data)
		if e != nil {
			return nil, e
		}
		if lev == 0 && len(page) > 0 && count >= 1300 && absent == "" {
			absent = path
		}
		return data, nil
	}, func([]byte, *objectEntry) error { count++; return nil })
	mustOK(t, err)
	if count != len(rows) || absent == "" {
		t.Fatal("fixture didn't locate a late physical leaf")
	}
	mustOK(t, os.Rename(absent, absent+".fixture-missing"))
	defer func() { mustOK(t, os.Rename(absent+".fixture-missing", absent)) }()
	var msg string
	for _, m := range []int32{0, 1, 2} {
		pagedGrowthMA4852.Store(m)
		d, wire, e := s.decodeStoredSnapshot(stored, nil)
		if !errors.Is(e, errSnapshotCorrupt) || wire != nil || len(d.Entries) < 1300 || len(d.Entries) >= len(rows) {
			t.Fatalf("late missing page not refused: mode=%d rows=%d err=%v", m, len(d.Entries), e)
		}
		if msg == "" {
			msg = e.Error()
		} else if msg != e.Error() {
			t.Fatal("changed later-page error")
		}
		if m == 2 && cap(d.Entries) != len(rows) {
			t.Fatal("exact root sizing did not trigger before later missing leaf")
		}
		t.Logf("MA4852 late missing mode=%d refused after=%d capacity=%d", m, len(d.Entries), cap(d.Entries))
	}
}
