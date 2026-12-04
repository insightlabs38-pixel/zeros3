package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ma26CatalogPeer(t testing.TB, n, copies int) (syncClientConfig, []snapshotDescriptorV1) {
	t.Helper()
	s, docs := ma26WriteSnapshots(t, n, copies, true, false)
	creds := Credentials{AccessKeyID: "ma26-fixture", SecretAccessKey: "ma26-local-key"}
	server := httptest.NewServer(NewServer(s, creds, defaultRegion))
	t.Cleanup(server.Close)
	return syncClientConfig{Endpoint: server.URL, Creds: creds, Region: defaultRegion, HTTPClient: server.Client()}, docs
}
func TestMA26SignedCatalog(t *testing.T) {
	for _, count := range []int{0, 4, 12} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			cfg, d := ma26CatalogPeer(t, 128, count)
			resp, body, e := cfg.signAndDoLimit(context.Background(), http.MethodGet, zeros3SnapshotListPath, nil, nil, 2<<20)
			if e != nil || resp.StatusCode != http.StatusOK {
				t.Fatal(resp, e)
			}
			entries := make([]snapshotSummary, len(d))
			for i, row := range d {
				entries[i] = summarizeSnapshot(row)
			}
			wanted, e := json.Marshal(snapshotListResponse{Snapshots: entries})
			if e != nil || !bytes.Equal(bytes.TrimSpace(body), wanted) {
				t.Fatalf("native signed catalog body mismatch with exact summaries: %v", e)
			}
			t.Logf("CATALOG,%d,%d,%x", count, len(body), sha256.Sum256(body))
		})
	}
}
func BenchmarkMA26SignedCatalog(b *testing.B) {
	for _, n := range []int{64, 1024, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			cfg, _ := ma26CatalogPeer(b, n, 8)
			if got, e := listSnapshotsRemote(cfg); e != nil || len(got) != 8 {
				b.Fatalf("catalog setup: %v", e)
			}
			b.ReportAllocs()
			for b.Loop() {
				got, e := listSnapshotsRemote(cfg)
				if e != nil || len(got) != 8 || got[0].ObjectCount != n {
					b.Fatalf("signed catalog: %v", e)
				}
			}
		})
	}
}
