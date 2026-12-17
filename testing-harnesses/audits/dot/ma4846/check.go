package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA4846SignedConcurrentCatalog(t *testing.T) {
	for _, shape := range []string{"legacy", "shared", "spread"} {
		t.Run(shape, func(t *testing.T) {
			srv, _, cfg, done := newSnapshotTestServer(t, "b")
			defer done()
			s := srv.store
			if shape != "legacy" {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("actual snapshot manifest"), "text/plain", nil)
			mustOK(t, err)
			seeds, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seeds) != 1 {
				t.Fatalf("unexpected seeds: %d", len(seeds))
			}
			var expected []snapshotSummary
			for i := range 48 {
				rows := make([]snapshotEntryV1, 42)
				for j := range rows {
					rows[j] = seeds[0]
					rows[j].Key = fmt.Sprintf("p/%04d", j)
					if shape == "spread" {
						rows[j].Key = fmt.Sprintf("p/%04d/%04d", i, j)
					}
				}
				id := newUUIDv7()
				d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}
				mustOK(t, s.publishSnapshot(d))
				_, err := s.readSnapshot(id)
				mustOK(t, err)
				expected = append(expected, summarizeSnapshot(d))
			}
			slices.SortFunc(expected, func(a, b snapshotSummary) int { return strings.Compare(a.SnapshotID, b.SnapshotID) })
			warm0, warm1 := s.snapMemoGet(expected[0].SnapshotID), s.snapMemoGet(expected[1].SnapshotID)
			if warm0 == nil || warm1 == nil {
				t.Fatal("missing warmed memo")
			}
			if shape != "legacy" {
				if len(warm0.pages) == 0 || len(warm1.pages) == 0 || slices.Equal(warm0.pages, warm1.pages) != (shape == "shared") {
					t.Fatalf("bad page sharing fixture: %s", shape)
				}
			}
			want, err := json.Marshal(snapshotListResponse{Snapshots: expected})
			mustOK(t, err)
			for repeat := range 3 {
				var wg sync.WaitGroup
				failed := make([]error, 4)
				for i := range failed {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						resp, b, err := cfg.signAndDo(t.Context(), http.MethodGet, zeros3SnapshotListPath, nil, nil)
						if err != nil {
							failed[i] = err
							return
						}
						if resp.StatusCode != http.StatusOK || !bytes.Equal(b, want) {
							failed[i] = fmt.Errorf("reply differs status=%d body=%d", resp.StatusCode, len(b))
						}
					}(i)
				}
				wg.Wait()
				for _, e := range failed {
					mustOK(t, e)
				}
				t.Logf("MA4846 %s round=%d exact 4× signed catalog", shape, repeat)
			}
			q := zeros3SnapshotShowPath + "?" + (url.Values{"id": {expected[0].SnapshotID}}).Encode()
			res, raw, err := cfg.signAndDo(t.Context(), http.MethodGet, q, nil, nil)
			mustOK(t, err)
			show, err := json.Marshal(snapshotShowResponse{snapshotSummary: expected[0]})
			mustOK(t, err)
			if res.StatusCode != http.StatusOK || !bytes.Equal(raw, show) {
				t.Fatal("single summary path changed")
			}
		})
	}
}

func TestMA4846ScratchHashControls(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "frame")
	buf := make([]byte, 256<<10)
	for i, size := range []int{262145, 0, 65537, 65536, 7, 262144, 1, 262143, 65535, 0} {
		x := make([]byte, size)
		for j := range x {
			x[j] = byte(73*j + 31*i)
		}
		mustOK(t, os.WriteFile(path, x, 0600))
		a, an, ae := hashBoundedFile(path, 262144)
		b, bn, be := hashBoundedFileScratch(path, 262144, buf)
		if a != b || an != bn || fmt.Sprint(ae) != fmt.Sprint(be) {
			t.Fatalf("size=%d descriptor result differs", size)
		}
		for _, limit := range []int{64, metaPageLimit} {
			base, e := hashFileInto(path, make([]byte, limit+1))
			got, g := hashFileInto(path, buf[:limit+1])
			if got != base || fmt.Sprint(e) != fmt.Sprint(g) {
				t.Fatalf("size=%d limit=%d page result differs", size, limit)
			}
		}
	}
	t.Log("verified zero, boundary, and shrinking reads on one previously used buffer")
}
