package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA4858ExactGuardBoundaries(t *testing.T) {
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	s := srv.store
	mustOK(t, s.enableSnapshotPages())
	_, err := s.PutObject("b", "seed", []byte("paged size boundary"), "text/plain", nil)
	mustOK(t, err)
	seeds, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	if len(seeds) != 1 {
		t.Fatal("missing real seed")
	}
	for _, n := range []int{64, 4095, 4096, 24000, 32768, 32769} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := make([]snapshotEntryV1, n)
			for i := range rows {
				rows[i] = seeds[0]
				rows[i].Key = fmt.Sprintf("p/%08d-é", i)
			}
			id := newUUIDv7()
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
				CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}
			mustOK(t, s.publishSnapshot(d))
			want, err := encodeSnapshotDescriptor(d)
			mustOK(t, err)
			got, wire, err := s.readSnapshotFrame(id)
			mustOK(t, err)
			if !bytes.Equal(want, wire) {
				t.Fatal("portable frame bytes changed")
			}
			if n >= 4096 && n <= 32768 && cap(got.Entries) != n {
				t.Fatalf("guarded allocation did not use exact size: n=%d cap=%d", n, cap(got.Entries))
			}
			body, err := json.Marshal(snapshotShowResponse{snapshotSummary: summarizeSnapshot(d), Entries: rows})
			mustOK(t, err)
			q := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
			res, result, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, q, nil, nil, 4*maxSnapshotPayload)
			mustOK(t, err)
			if res.StatusCode != 200 || !bytes.Equal(body, result) {
				t.Fatal("signed body differs")
			}
			if n == 4096 {
				raw, e := os.ReadFile(s.snapshotPath(id))
				mustOK(t, e)
				index, e := decodeSnapshotPageIndex(raw)
				mustOK(t, e)
				index.rows = 32768
				partial, portable, e := s.decodeStoredSnapshot(encodeSnapshotPageIndex(index), nil)
				if !errors.Is(e, errSnapshotCorrupt) || portable != nil || cap(partial.Entries) >= 32768 {
					t.Fatalf("count mismatch result/capacity changed: cap=%d err=%v", cap(partial.Entries), e)
				}
			}
		})
	}
}

func TestMA4858MissingLatePage(t *testing.T) {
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
	d, wire, e := s.decodeStoredSnapshot(stored, nil)
	if !errors.Is(e, errSnapshotCorrupt) || wire != nil || len(d.Entries) < 1300 || len(d.Entries) >= len(rows) {
		t.Fatalf("late missing page not refused: rows=%d err=%v", len(d.Entries), e)
	}
	t.Logf("MA4858 late missing page: refused after=%d capacity=%d", len(d.Entries), cap(d.Entries))
}
