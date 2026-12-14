package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

var ma3155Peak atomic.Int64

func ma3155Observe(cache map[[32]byte][]byte) {
	var used int64
	for _, b := range cache {
		used += int64(cap(b))
	}
	for old := ma3155Peak.Load(); used > old; old = ma3155Peak.Load() {
		if ma3155Peak.CompareAndSwap(old, used) {
			break
		}
	}
}

func TestMA3155RepeatedSignedDonors(t *testing.T) {
	type driver func(*Store, context.Context, packScrubReport, func(context.Context, string) ([]byte, error)) (packScrubRepairReport, error)
	var actual [2]int64
	for i, variant := range []struct {
		name string
		fn   driver
	}{{"owner", (*Store).ma3155_stock_report}, {"lifetime", (*Store).ma3155_trial_report}} {
		t.Run(variant.name, func(t *testing.T) {
			root := t.TempDir()
			s := b4OpenMaint(t, root)
			defer s.Close()
			_, server, creds, region := newSyncTestServer(t)
			donors := make([][]byte, 13)
			var allBytes int64
			for j := range donors {
				donors[j] = b4Body(315500+j, (33+j)<<10)
				_, err := server.store.casWrite(donors[j])
				mustOK(t, err)
				allBytes += int64(len(donors[j]))
			}
			var signed atomic.Int64
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, zeros3SyncChunksPrefix) {
					signed.Add(1)
				}
				server.ServeHTTP(w, r)
			}))
			defer peer.Close()
			conf := mustPeerConfig(peer, creds, region)
			fetch := func(ctx context.Context, digest string) ([]byte, error) {
				return fetchRepairChunk(ctx, conf, digest)
			}
			cases := []int{0, 12, 1, 2, 12, 3, 4, 5, 12, 6, 7, 8, 9, 12, 10, 11}
			original := map[string][]byte{}
			for j, d := range cases {
				info, rows := fb07AddRawPack(t, s, donors[d], b4Body(315580+j, 3600+j*97))
				data, err := os.ReadFile(info.path)
				mustOK(t, err)
				original[info.path] = data
				fb07FlipPackByte(t, info.path, int64(rows[0].off)+6)
			}
			report, err := scrubSealedPacks(root, s.formatSnapshot().StoreFormatVersion, 0, 4, "")
			mustOK(t, err)
			if report.Packs != len(cases) || report.IssueCount != 2*len(cases) {
				t.Fatalf("missing repair fixture checks: packs=%d issues=%d", report.Packs, report.IssueCount)
			}
			ma3155Peak.Store(0)
			out, err := variant.fn(s, t.Context(), report, fetch)
			mustOK(t, err)
			if len(out.Unresolved) != 0 || out.PacksRepaired != len(cases) || out.RecordsRepaired != len(cases) || out.PeerRecords != len(donors) || out.PeerPayloadBytes != allBytes || signed.Load() != int64(len(donors)) {
				t.Fatalf("wrong repaired set or transfer accounting: %+v signed=%d", out, signed.Load())
			}
			actual[i] = ma3155Peak.Load()
			again, err := variant.fn(s, t.Context(), report, fetch)
			mustOK(t, err)
			if len(again.Unresolved) != 0 || again.PacksRepaired != 0 || again.PeerRecords != 0 || signed.Load() != int64(len(donors)) {
				t.Fatal("healthy retry changed transfer set")
			}
			mustOK(t, s.Close())
			re, err := OpenStore(root)
			mustOK(t, err)
			defer re.Close()
			for path, want := range original {
				got, err := os.ReadFile(path)
				mustOK(t, err)
				if !bytes.Equal(got, want) {
					t.Fatal("restored pack bytes differ", path)
				}
			}
			t.Logf("MA3155_LANE arm=%s packs=%d signed_donors=%d donor_bytes=%d peak_retained=%d", variant.name, len(cases), signed.Load(), allBytes, actual[i])
		})
	}
	if actual[0] == 0 || actual[1] == 0 || actual[1]*4 >= actual[0] {
		t.Fatalf("retained donor capacities were not meaningfully separated: %v", actual)
	}
	t.Log("MA3155 exact real donor lanes=2")
}
