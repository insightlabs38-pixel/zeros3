package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

type snapshotShowWritesMA4828 struct {
	http.ResponseWriter
	calls, maxBytes int
}

func (w *snapshotShowWritesMA4828) Write(p []byte) (int, error) {
	w.calls++
	w.maxBytes = max(w.maxBytes, len(p))
	return w.ResponseWriter.Write(p)
}
func TestMA4828GuardedSnapshotShow(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srv.store
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("show fixture"), "text/plain", nil)
			mustOK(t, err)
			seed, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seed) != 1 {
				t.Fatal("missing seed")
			}
			for _, n := range []int{0, 64, 8000} {
				rows := make([]snapshotEntryV1, n)
				for i := range rows {
					rows[i] = seed[0]
					rows[i].Key = fmt.Sprintf("p/%08d-é<&", i)
				}
				id := newUUIDv7()
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 7).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: rows}))
				d, err := s.readSnapshot(id)
				mustOK(t, err)
				expected, err := json.Marshal(snapshotShowResponse{snapshotSummary: summarizeSnapshot(d), Entries: d.Entries})
				mustOK(t, err)
				path := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
				local := httptest.NewRequest(http.MethodGet, path, nil)
				sum := sha256.Sum256(nil)
				mustOK(t, signSigV4Request(local, cfg.Creds, cfg.Region, hex.EncodeToString(sum[:]), time.Now()))
				recorder := httptest.NewRecorder()
				counts := &snapshotShowWritesMA4828{ResponseWriter: recorder}
				srv.ServeHTTP(counts, local)
				if recorder.Code != http.StatusOK || !bytes.Equal(recorder.Body.Bytes(), expected) {
					t.Fatalf("canonical show output changed at %d: %d body=%d want=%d", n, recorder.Code, recorder.Body.Len(), len(expected))
				}
				if (n < snapshotShowBoundedRows && counts.calls != 1) ||
					(n >= snapshotShowBoundedRows && (counts.calls < 2 || counts.maxBytes > 32<<10)) {
					t.Fatalf("wrong number or extent of writes: n=%d writes=%d max=%d", n, counts.calls, counts.maxBytes)
				}
				if n >= snapshotShowBoundedRows {
					early, err := cfg.signAndDoStream(t.Context(), http.MethodGet, path, nil, nil)
					mustOK(t, err)
					if early.StatusCode != 200 {
						t.Fatal("partial signed response status", early.StatusCode)
					}
					var prefix [313]byte
					_, err = io.ReadFull(early.Body, prefix[:])
					_ = early.Body.Close()
					mustOK(t, err)
					tls := httptest.NewUnstartedServer(srv)
					tls.EnableHTTP2 = true
					tls.StartTLS()
					defer tls.Close()
					cc := cfg
					cc.Endpoint, cc.HTTPClient = tls.URL, tls.Client()
					rsp, b, err := cc.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
					if err != nil || rsp.StatusCode != http.StatusOK || rsp.ProtoMajor != 2 || !bytes.Equal(b, expected) {
						t.Fatalf("TLS/H2 body after early close differed: %v %v", rsp, err)
					}
				}
			}
		})
	}
}
