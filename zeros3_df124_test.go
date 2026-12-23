package main

// DF124: client request ownership after a fault. Replay-safe peer requests
// (reads, negotiation, content-addressed chunk transfers) are retried a
// bounded number of times; commits are never resent: a lost commit reply is
// reconciled against the destination under the commit's precondition, or
// reported as an unknown outcome. Discovery with no answer is an error, not
// a cue to fall back to a full PutObject.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// df124Fault wraps a handler and injects one kind of fault into the first n
// requests whose path contains sub: "reset" drops the request unanswered,
// "lost" applies it and drops the reply, "cut" sends half the reply body,
// "busy" answers 503 SlowDown without applying it.
type df124Fault struct {
	h         http.Handler
	kind, sub string
	n         int
	noOps     bool // hide operation receipts (DF146), as a server without them
	mu        sync.Mutex
	hits      int
	seen      []string
}

func (f *df124Fault) count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := 0
	for _, s := range f.seen {
		if strings.HasPrefix(s, prefix) {
			c++
		}
	}
	return c
}

func (f *df124Fault) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.seen = append(f.seen, r.Method+" "+r.URL.Path)
	hit := f.sub != "" && strings.Contains(r.URL.Path, f.sub) && f.hits < f.n
	if hit {
		f.hits++
	}
	f.mu.Unlock()
	if !hit && f.noOps && r.URL.Path == zeros3SyncInfoPath {
		rec := httptest.NewRecorder()
		f.h.ServeHTTP(rec, r)
		w.WriteHeader(rec.Code)
		w.Write(df124HideOperations(rec.Body.Bytes()))
		return
	}
	if !hit {
		f.h.ServeHTTP(w, r)
		return
	}
	switch f.kind {
	case "reset":
		panic(http.ErrAbortHandler)
	case "busy":
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("<Error><Code>SlowDown</Code></Error>"))
		return
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	if f.kind == "lost" {
		panic(http.ErrAbortHandler)
	}
	for k, v := range rec.Header() {
		w.Header()[k] = v
	}
	w.Header().Del("Content-Length")
	w.WriteHeader(rec.Code)
	b := rec.Body.Bytes()
	w.Write(b[:len(b)/2])
	http.NewResponseController(w).Flush()
	panic(http.ErrAbortHandler)
}

// df124HideOperations makes a discovery reply that of a server without operation receipts.
func df124HideOperations(info []byte) []byte {
	return bytes.Replace(info, []byte(`"operation_window_seconds"`), []byte(`"operation_other"`), 1)
}

func df124FastRetry(t *testing.T) {
	old := peerRetryDelay
	peerRetryDelay = time.Millisecond
	t.Cleanup(func() { peerRetryDelay = old })
}

// df124Setup starts a sync server behind a fault and writes a fresh local file.
func df124Setup(t *testing.T, kind, sub string, n int, size int) (*Server, *df124Fault, syncClientConfig, []byte) {
	t.Helper()
	df124FastRetry(t)
	_, srv, creds, region := newSyncTestServer(t)
	if err := srv.store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	f := &df124Fault{h: srv, kind: kind, sub: sub, n: n}
	ts := httptest.NewServer(f)
	t.Cleanup(ts.Close)
	body := genRandomBytes(int64(124000+size), size)
	path := writeSyncTempFile(t, t.TempDir(), "f.bin", body)
	cfg := syncClientConfig{LocalPath: path, Endpoint: ts.URL, Bucket: "b", Key: "f.bin",
		Creds: creds, Region: region, HTTPClient: ts.Client(), Workers: 4}
	return srv, f, cfg, body
}

func df124Exact(t *testing.T, srv *Server, key string, want []byte, retained int) {
	t.Helper()
	_, got, err := srv.store.GetObject("b", key)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("destination %s: err=%v equal=%v", key, err, bytes.Equal(got, want))
	}
	hist, _, err := srv.store.ListVersions("b", key)
	if err != nil || len(hist) != retained {
		t.Fatalf("%s: %d retained versions (err %v), want %d: a commit was applied more than once", key, len(hist), err, retained)
	}
}

func TestDF124PeerReplaySafe(t *testing.T) {
	for _, c := range []struct {
		method, path string
		want         bool
	}{
		{http.MethodGet, zeros3SyncInfoPath, true},
		{http.MethodHead, "/b/k", true},
		{http.MethodPut, zeros3SyncChunksPrefix + "00", true},
		{http.MethodPut, "/b/k", false},
		{http.MethodPost, zeros3SyncNegotiatePath, true},
		{http.MethodPost, zeros3BulkNegotiatePath, true},
		{http.MethodPost, zeros3BulkFetchPath, true},
		{http.MethodPost, zeros3BulkUploadPath, true},
		{http.MethodPost, nativeBatchDescribe, true},
		{http.MethodPost, nativeBatchNegotiate, true},
		{http.MethodPost, zeros3SyncCommitPath, false},
		{http.MethodPost, nativeBatchCommit, false},
		{http.MethodPost, nativeBatchStream, false},
		{http.MethodPost, zeros3AuthImportPath, false},
		{http.MethodDelete, "/b/k", false},
	} {
		if got := peerReplaySafe(c.method, c.path); got != c.want {
			t.Errorf("peerReplaySafe(%s %s) = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}

// A replay-safe request that fails once is sent again and the sync completes
// exactly, with the file's bytes counted once.
func TestDF124SyncRetriesReplaySafeFaults(t *testing.T) {
	for _, c := range []struct{ kind, sub string }{
		{"reset", zeros3SyncInfoPath},
		{"reset", zeros3BulkUploadPath},
		{"lost", zeros3BulkUploadPath},
		{"busy", zeros3BulkUploadPath},
		{"cut", zeros3BulkNegotiatePath},
		{"reset", zeros3BulkNegotiatePath},
	} {
		t.Run(c.kind+c.sub, func(t *testing.T) {
			srv, f, cfg, body := df124Setup(t, c.kind, c.sub, 1, 3<<20)
			stats, err := syncFile(cfg)
			if err != nil {
				t.Fatalf("syncFile: %v", err)
			}
			if f.hits != 1 {
				t.Fatalf("fault never fired (paths %v)", f.seen)
			}
			if stats.FellBackToPlainPut || stats.UploadedBytes != int64(len(body)) || stats.LogicalBytes != int64(len(body)) {
				t.Fatalf("stats = %+v, want one native upload of %d bytes", stats, len(body))
			}
			df124Exact(t, srv, "f.bin", body, 0)
		})
	}
}

// A replay-safe request that keeps failing is given up after peerAttempts.
func TestDF124RetryIsBounded(t *testing.T) {
	_, f, cfg, _ := df124Setup(t, "cut", zeros3BulkNegotiatePath, 100, 1<<20)
	if _, err := syncFile(cfg); err == nil {
		t.Fatal("syncFile succeeded though every negotiate reply was cut")
	}
	if got := f.count("POST " + zeros3BulkNegotiatePath); got != peerAttempts {
		t.Fatalf("negotiate sent %d times, want %d", got, peerAttempts)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if peerBackoff(ctx, 1) {
		t.Fatal("backoff on a canceled context should stop the retries")
	}
}

// Discovery with no answer is an error: a reachable ZeroS3 endpoint must not
// receive a full, unconditional PutObject because one request was lost.
func TestDF124DiscoveryNoAnswerDoesNotFallBack(t *testing.T) {
	srv, f, cfg, _ := df124Setup(t, "reset", zeros3SyncInfoPath, 100, 64<<10)
	stats, err := syncFile(cfg)
	if err == nil || !errors.Is(err, errPeerNoAnswer) || stats.FellBackToPlainPut {
		t.Fatalf("syncFile = %+v, %v; want a no-answer discovery error", stats, err)
	}
	if n := f.count("PUT /b/"); n != 0 {
		t.Fatalf("%d object PUTs sent after an unanswered discovery", n)
	}
	if _, _, err := srv.store.GetObject("b", "f.bin"); err == nil {
		t.Fatal("object written after an unanswered discovery")
	}
}

// A commit whose reply is lost is reconciled from the destination, never sent
// again: one commit request, one current version, nothing retained. A destination
// with operation receipts (DF146) is asked again under the same ID instead: two
// requests, and still one version.
func TestDF124LostCommitReplyReconciles(t *testing.T) {
	for _, receipts := range []bool{false, true} {
		t.Run(fmt.Sprintf("receipts=%v", receipts), func(t *testing.T) { df124LostCommitReply(t, receipts) })
	}
}

func df124LostCommitReply(t *testing.T, receipts bool) {
	srv, f, cfg, body := df124Setup(t, "lost", zeros3SyncCommitPath, 1, 2<<20)
	f.noOps = !receipts
	want := 1 + btoi(receipts)
	stats, err := syncFile(cfg)
	if err != nil {
		t.Fatalf("syncFile: %v", err)
	}
	if n := f.count("POST " + zeros3SyncCommitPath); n != want {
		t.Fatalf("commit sent %d times, want %d", n, want)
	}
	if stats.UploadedBytes != int64(len(body)) {
		t.Fatalf("stats = %+v", stats)
	}
	df124Exact(t, srv, "f.bin", body, 0)

	// An overwrite (ETag precondition) whose reply is lost: the old version is
	// retained once and the new one is current.
	next := genRandomBytes(124999, 1<<20)
	if err := os.WriteFile(cfg.LocalPath, next, 0o644); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.hits = 0
	f.mu.Unlock()
	if _, err := syncFile(cfg); err != nil {
		t.Fatalf("overwrite syncFile: %v", err)
	}
	df124Exact(t, srv, "f.bin", next, 1)
}

// A commit that never reached the server, or that the server refused, is not
// applied and not resent: the outcome is reported, never guessed as success. Only
// to a destination with operation receipts (DF146) is it sent again, and applied once.
func TestDF124UnappliedCommitIsNotResent(t *testing.T) {
	for _, kind := range []string{"reset", "busy"} {
		t.Run(kind, func(t *testing.T) {
			srv, f, cfg, _ := df124Setup(t, kind, zeros3SyncCommitPath, 1, 1<<20)
			f.noOps = true
			_, err := syncFile(cfg)
			if err == nil {
				t.Fatal("syncFile succeeded though its commit was not applied")
			}
			if kind == "reset" && !errors.Is(err, errSyncCommitUnknown) {
				t.Fatalf("err = %v, want an unknown commit outcome", err)
			}
			if n := f.count("POST " + zeros3SyncCommitPath); n != 1 {
				t.Fatalf("commit sent %d times, want 1", n)
			}
			if _, _, err := srv.store.GetObject("b", "f.bin"); err == nil {
				t.Fatal("object exists though the commit was never applied")
			}
		})
		t.Run(kind+"/receipts", func(t *testing.T) {
			srv, f, cfg, body := df124Setup(t, kind, zeros3SyncCommitPath, 1, 1<<20)
			if _, err := syncFile(cfg); err != nil {
				t.Fatal(err)
			}
			if n := f.count("POST " + zeros3SyncCommitPath); n != 2 {
				t.Fatalf("commit sent %d times, want 2", n)
			}
			df124Exact(t, srv, "f.bin", body, 0)
		})
	}
}

// A directory sync whose window describe or bulk upload fails once keeps its
// windows (no per-file fallback) and every file lands once.
func TestDF124DirectoryWindowRetries(t *testing.T) {
	for _, sub := range []string{nativeBatchDescribe, zeros3BulkNegotiatePath, zeros3BulkUploadPath} {
		t.Run(sub, func(t *testing.T) {
			srv, f, cfg, _ := df124Setup(t, "reset", sub, 1, 1)
			root := t.TempDir()
			want := map[string][]byte{}
			for i := range 24 {
				name := filepath.Join("d", string(rune('a'+i))+".bin")
				want[filepath.ToSlash(name)] = genRandomBytes(int64(125000+i), 40_000+i*3000)
				os.MkdirAll(filepath.Join(root, "d"), 0o755)
				writeSyncTempFile(t, root, name, want[filepath.ToSlash(name)])
			}
			res, err := syncDirectory(root, "b", "p", cfg)
			if err != nil || res.Failed != 0 || res.Synced != len(want) {
				t.Fatalf("syncDirectory = %+v, %v", res, err)
			}
			if f.hits != 1 {
				t.Fatalf("fault never fired (paths %v)", f.seen)
			}
			if n := f.count("POST " + zeros3SyncCommitPath); n != 0 {
				t.Fatalf("%d per-file commits: the window fell back after a retryable fault", n)
			}
			var logical int64
			for rel, b := range want {
				df124Exact(t, srv, "p/"+rel, b, 0)
				logical += int64(len(b))
			}
			if res.Stats.UploadedBytes != logical {
				t.Fatalf("uploaded %d, want %d (each byte counted once)", res.Stats.UploadedBytes, logical)
			}
		})
	}
}
