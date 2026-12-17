package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA4802SnapshotCloseBudget(t *testing.T) {
	mount := os.Getenv("MA4802_FS")
	if mount == "" {
		t.Fatal("missing ext4 stores")
	}
	old := snapshotCloseBudgetMA4802
	defer func() { snapshotCloseBudgetMA4802 = old }()
	root, err := os.MkdirTemp(mount, "src-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	c := Credentials{AccessKeyID: "MA4802FIXTURE", SecretAccessKey: "MA4802LocalFixtureOnly0123456789"}
	srv := NewServer(s, c, "us-east-1")
	body := []byte("real signed snapshot close fixture")
	digest := sha256.Sum256(body)
	r := httptest.NewRequest(http.MethodPut, "/b/sample", bytes.NewReader(body))
	if err = signSigV4Request(r, c, "us-east-1", hex.EncodeToString(digest[:]), time.Now()); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("seed signed PUT status %d: %s", w.Code, w.Body.Bytes())
	}
	entries, err := s.captureSnapshotEntries("b", "")
	if err != nil || len(entries) != 1 {
		t.Fatalf("capture %d: %v", len(entries), err)
	}
	id := newUUIDv7()
	if err = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"healthy", "reply-delayed", "before-dispatch"} {
		for _, limited := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", mode, limited), func(t *testing.T) {
				defer func() { snapshotCloseBudgetMA4802 = 0 }()
				var calls atomic.Int32
				handlerResult := make(chan int, 1)
				delay := 220 * time.Millisecond
				hold := func(r *http.Request) bool {
					timer := time.NewTimer(delay)
					defer timer.Stop()
					select {
					case <-timer.C:
						return true
					case <-r.Context().Done():
						return false
					}
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodDelete || r.URL.Path != zeros3SnapshotSessionPath {
						srv.ServeHTTP(w, r)
						return
					}
					calls.Add(1)
					if mode == "before-dispatch" && !hold(r) {
						handlerResult <- 0
						return
					}
					rr := httptest.NewRecorder()
					srv.ServeHTTP(rr, r)
					handlerResult <- rr.Code
					if mode == "reply-delayed" && !hold(r) {
						return
					}
					for k, vv := range rr.Header() {
						for _, v := range vv {
							w.Header().Add(k, v)
						}
					}
					w.WriteHeader(rr.Code)
					w.Write(rr.Body.Bytes())
				}))
				defer server.Close()
				cfg := syncClientConfig{Endpoint: server.URL, Creds: c, Region: "us-east-1", HTTPClient: server.Client()}
				token := openSnapshotSession(cfg, id)
				if token == "" {
					t.Fatal("session did not open")
				}
				has := func() bool {
					srv.snapSessions.mu.Lock()
					defer srv.snapSessions.mu.Unlock()
					return srv.snapSessions.sessions[token] != nil && srv.snapSessions.bytes > 0
				}
				if !has() {
					t.Fatal("did not retain actual session index")
				}
				if limited {
					snapshotCloseBudgetMA4802 = 65 * time.Millisecond
				}
				st := time.Now()
				closeSnapshotSession(cfg, token)
				elapsed := time.Since(st)
				var code int
				select {
				case code = <-handlerResult:
				case <-time.After(time.Second):
					t.Fatal("close did not get to peer")
				}
				if calls.Load() != 1 {
					t.Fatalf("cleanup resent %d times", calls.Load())
				}
				leftovers := has()
				wantLeft := limited && mode == "before-dispatch"
				if leftovers != wantLeft || code == 0 && !wantLeft || code != 0 && code/100 != 2 {
					t.Fatalf("cleanup outcome=%d retained=%v", code, leftovers)
				}
				if mode != "healthy" && ((!limited && elapsed < delay) || (limited && elapsed >= delay)) {
					t.Fatalf("cleanup timing did not distinguish controlled delay: %v", elapsed)
				}
				if leftovers {
					srv.snapSessions.mu.Lock()
					ix := srv.snapSessions.sessions[token]
					pruneAt := ix.used.Add(snapshotSessionIdle + time.Nanosecond)
					srv.snapSessions.pruneLocked(pruneAt)
					srv.snapSessions.mu.Unlock()
					if has() {
						t.Fatal("expected existing idle-prune policy to clear the retained index")
					}
				}
				d, err := fetchSnapshotObjectDescriptor(cfg, id, "sample")
				if err != nil || d.Size != int64(len(body)) {
					t.Fatalf("snapshot descriptor changed: %d %v", d.Size, err)
				}
				t.Logf("MA4802 mode=%s limited=%v elapsed=%s applied=%v retained=%v", mode, limited, elapsed, code != 0, leftovers)
			})
		}
	}
}
