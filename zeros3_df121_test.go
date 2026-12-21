package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// ---- DF121: ordered namespace batches for fork and snapshot restore -------------------------------------------------
//
// Fork (replicate -recursive with DestMustBeAbsent) and snapshot restore within one store send their entries in listing
// order through nativeBatchNamespace. These tests compare every observable of a run with the per-entry path
// (nsBatchWidth = 0): the run's result and failure texts, and each destination key's content, manifest identity,
// current version and archived history.

// df121State is what a run leaves in one bucket, without the fields every publication makes anew.
type df121State map[string]string

func df121Snapshot(t *testing.T, srv *Server, bucket string) df121State {
	t.Helper()
	out := df121State{}
	page, err := srv.store.ListObjectsV2(bucket, "", "", "", 100000)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range page.contents {
		entry, body, err := srv.store.GetObject(bucket, e.key)
		if err != nil {
			t.Fatal(err)
		}
		man := mustManifestFor(t, srv.store, entry)
		var chunks []string
		for _, c := range man.Chunks {
			chunks = append(chunks, c.SHA256[:12])
		}
		hist, _, err := srv.store.ListVersions(bucket, e.key)
		if err != nil {
			t.Fatal(err)
		}
		var h []string
		for _, v := range hist {
			h = append(h, fmt.Sprintf("%s/%d/%s/%s", v.reason, v.size, v.etag, v.contentType))
		}
		out[e.key] = fmt.Sprintf("body=%x len=%d sha=%s etag=%s ct=%q md=%v verified=%v chunks=%v versions=%v",
			sha256Short(body), man.TotalLength, man.ObjectSHA256, man.ETag, man.ContentType, man.Metadata, man.VerifiedIngest, chunks, h)
	}
	return out
}

func sha256Short(b []byte) []byte { s := sha256.Sum256(b); return s[:8] }

// df121Result is a run's result as a caller sees it.
func df121Result(r nsReplicateResult) string {
	var f []string
	for _, x := range r.Failures {
		f = append(f, fmt.Sprintf("%s->%s: %v", x.Key, x.Dest, x.Err))
	}
	sort.Strings(f)
	return fmt.Sprintf("discovered=%d replicated=%d failed=%d stats=%+v failures=%q", r.Discovered, r.Replicated, r.Failed, r.Stats, f)
}

func df121Rand(seed uint64, n int) []byte {
	rng := rand.New(rand.NewPCG(seed, 121))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return b
}

// df121ForkFixture fills src and dst: inline and multi-chunk objects, shared chunks, an empty object, odd keys, and
// destinations that are equivalent, different, different only in metadata, and of unknown identity.
func df121ForkFixture(t *testing.T, srv *Server) {
	t.Helper()
	put := func(bucket, key string, body []byte, ct string, md map[string]string) {
		if _, err := srv.store.PutObject(bucket, key, body, ct, md); err != nil {
			t.Fatal(err)
		}
	}
	big := df121Rand(1, 3<<20)
	put("src", "a.txt", []byte("alpha"), "text/plain; charset=utf-8", map[string]string{"owner": "alice"})
	put("src", "big.bin", big, "", nil)
	put("src", "share/1", append(bytes.Clone(big[:2<<20]), "one"...), "", nil)
	put("src", "share/2", append(bytes.Clone(big[:2<<20]), "two"...), "", nil)
	put("src", "empty", nil, "", nil)
	put("src", "weird key/ü%#?  //x", []byte("weird"), "", nil)
	put("src", "eq.bin", []byte("same bytes"), "", nil)
	put("dst", "eq.bin", []byte("same bytes"), "", nil)
	put("src", "diff.bin", []byte("source"), "", nil)
	put("dst", "diff.bin", []byte("destination"), "", nil)
	put("src", "meta.bin", []byte("same bytes"), "", map[string]string{"k": "v"})
	put("dst", "meta.bin", []byte("same bytes"), "", nil)
	put("src", "unknown.bin", []byte("unknown identity"), "", nil)
	put("src", "unknown-diff.bin", []byte("unknown identity, source"), "", nil)
	for _, k := range []string{"unknown.bin", "unknown-diff.bin"} {
		put("dst", k, []byte("unknown identity"), "", nil)
		entry, _, err := srv.store.GetObject("dst", k)
		if err != nil {
			t.Fatal(err)
		}
		man := mustManifestFor(t, srv.store, entry)
		sha, _ := decodeHexSHA256(man.ObjectSHA256)
		legacy := buildManifestV1FromRefs(man.Chunks, man.TotalLength, sha, man.ETag, man.ContentType, nil)
		legacy.ObjectSHA256 = ""
		if _, _, err := srv.store.publish(publicationIntent{bucket: "dst", key: k, man: legacy}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 300 { // more than two batches of the default width
		put("src", fmt.Sprintf("many/%04d", i), []byte(fmt.Sprintf("object %d", i)), "", nil)
	}
}

// df121Fork runs one fork of src into dst on a fresh store at the given width.
func df121Fork(t *testing.T, width int, ifUnchanged bool, srcPrefix, dstPrefix string) (string, df121State) {
	r, st, _ := df121ForkCounted(t, width, ifUnchanged, srcPrefix, dstPrefix)
	return r, st
}

func df121ForkCounted(t *testing.T, width int, ifUnchanged bool, srcPrefix, dstPrefix string) (string, df121State, map[string]int) {
	t.Helper()
	defer func(w int) { nsBatchWidth = w }(nsBatchWidth)
	nsBatchWidth = width
	srv, _, cfgFor0, closeFn := newForkTestServer(t, "src", "dst")
	defer closeFn()
	df121ForkFixture(t, srv)
	counter := &df100CountRT{base: cfgFor0("src").HTTPClient.Transport, paths: map[string]int{}}
	cfgFor := func(b string) syncClientConfig {
		c := cfgFor0(b)
		c.HTTPClient = &http.Client{Transport: counter}
		return c
	}
	var results []string
	for range 2 { // the rerun: a new version of each equivalent destination (ADR-POL-01), or none with IfUnchanged
		result, err := replicateNamespace(namespaceReplicateConfig{Source: cfgFor("src"), SourcePrefix: srcPrefix, Dest: cfgFor("dst"),
			DestPrefix: dstPrefix, DestMustBeAbsent: true, IfUnchanged: ifUnchanged})
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, df121Result(result))
	}
	return strings.Join(results, "\n rerun    "), df121Snapshot(t, srv, "dst"), counter.paths
}

func df121Compare(t *testing.T, what string, wantR, gotR string, want, got df121State) {
	t.Helper()
	if wantR != gotR {
		t.Errorf("%s result:\n per-entry %s\n batched   %s", what, wantR, gotR)
	}
	for k := range want {
		if want[k] != got[k] {
			t.Errorf("%s %q:\n per-entry %s\n batched   %s", what, k, want[k], got[k])
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s %q only batched: %s", what, k, got[k])
		}
	}
}

func TestDF121ForkDifferential(t *testing.T) {
	for _, tc := range []struct {
		name               string
		ifUnchanged        bool
		srcPrefix, dstPref string
	}{{"whole", false, "", ""}, {"if-unchanged", true, "", ""}, {"prefixed", false, "many", "copy"}} {
		t.Run(tc.name, func(t *testing.T) {
			wantR, want := df121Fork(t, 0, tc.ifUnchanged, tc.srcPrefix, tc.dstPref)
			t.Log(wantR)
			var requests int
			for _, w := range []int{1, 7, 128} {
				gotR, got, paths := df121ForkCounted(t, w, tc.ifUnchanged, tc.srcPrefix, tc.dstPref)
				df121Compare(t, fmt.Sprintf("width %d", w), wantR, gotR, want, got)
				if paths[nativeBatchNamespace] == 0 || paths[zeros3SyncCommitPath] != 0 {
					t.Fatalf("width %d did not fork through namespace batches: %v", w, paths)
				}
				requests = paths[nativeBatchNamespace]
			}
			defer func(b int64) { nsBatchLogicalBudget = b }(nsBatchLogicalBudget)
			nsBatchLogicalBudget = 1 << 20 // the 3 MiB objects each end a request; the rest is sent again
			gotR, got, paths := df121ForkCounted(t, 128, tc.ifUnchanged, tc.srcPrefix, tc.dstPref)
			df121Compare(t, "budget", wantR, gotR, want, got)
			if tc.srcPrefix == "" && paths[nativeBatchNamespace] <= requests {
				t.Fatalf("the budget did not end any request early: %d requests, %d without it", paths[nativeBatchNamespace], requests)
			}
			if !strings.Contains(wantR, "failed=") {
				t.Fatal(wantR)
			}
		})
	}
}

// TestDF121RestoreDifferential: DF100's four restore rounds (empty, resumed, partial with a conflicting destination,
// and the snapshot deleted after the tenth acknowledgement) through namespace batches are observably the sequential
// restore -- outcomes, error texts, statistics, metadata, history and publication order -- when the deletion falls
// between batches (width 1 and 10). A deletion inside a batch linearizes at the batch boundary: the batch's group
// commit already holds every entry the batch admitted, so the failures start at the next batch.
func TestDF121RestoreDifferential(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			seq, _ := df100RestoreRun(t, 1, paged, false)
			if len(seq[3].fails) != 20 || len(seq[2].fails) == 0 || !strings.Contains(seq[2].fails[0], "conflict") {
				t.Fatalf("fixture does not exercise conflict and deletion: %+v / %+v", seq[2].fails, seq[3].fails)
			}
			for _, batch := range []int{1, 10} {
				got, c := df100RestoreRunBatched(t, 8, paged, true, batch)
				for r := range seq {
					if got[r].result != seq[r].result || !slices.Equal(got[r].fails, seq[r].fails) || !slices.Equal(got[r].objects, seq[r].objects) {
						t.Fatalf("batch %d round %d differs from the sequential restore:\nseq  %s\n     %q\n     %q\ngot  %s\n     %q\n     %q",
							batch, r, seq[r].result, seq[r].fails, seq[r].objects, got[r].result, got[r].fails, got[r].objects)
					}
				}
				if c.paths[nativeBatchNamespace] == 0 || c.paths["/_zeros3/v1/commit"] != 0 {
					t.Fatalf("batch %d did not restore through namespace batches: %v", batch, c.paths)
				}
			}
			got, _ := df100RestoreRunBatched(t, 8, paged, true, 7) // deletion at ack 10, inside the second batch (7..13)
			for r := range 3 {
				if got[r].result != seq[r].result || !slices.Equal(got[r].fails, seq[r].fails) || !slices.Equal(got[r].objects, seq[r].objects) {
					t.Fatalf("batch 7 round %d differs:\n%s\n%s", r, seq[r].result, got[r].result)
				}
			}
			if len(got[3].fails) != 16 || got[3].fails[0] != seq[3].fails[4] {
				t.Fatalf("batch 7: deletion must fail exactly the entries after the second batch: %q", got[3].fails)
			}
		})
	}
}

// df121Run is a store with src/k000..k029 and a fork of src into dst through a counting, faultable transport.
type df121Run struct {
	srv    *Server
	dir    string
	cfgFor func(string) syncClientConfig
	rt     *df121RT
}

// df121RT counts requests by path and can lose or rewrite answers.
type df121RT struct {
	base  http.RoundTripper
	mu    sync.Mutex
	paths map[string]int
	fault func(r *http.Request, n int) (*http.Response, error, bool) // n: this path's count; true: answered
}

func (c *df121RT) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.paths[r.URL.Path]++
	n, fault := c.paths[r.URL.Path], c.fault
	c.mu.Unlock()
	if fault != nil {
		if resp, err, ok := fault(r, n); ok {
			return resp, err
		}
	}
	return c.base.RoundTrip(r)
}

func newDF121Run(t *testing.T) *df121Run {
	t.Helper()
	srv, dir, cfgFor0, closeFn := newForkTestServer(t, "src", "dst")
	t.Cleanup(closeFn)
	rt := &df121RT{base: cfgFor0("src").HTTPClient.Transport, paths: map[string]int{}}
	for i := range 30 {
		putObj(t, srv, "src", fmt.Sprintf("k%03d", i), []byte(fmt.Sprintf("source object %d", i)))
	}
	return &df121Run{srv: srv, dir: dir, rt: rt, cfgFor: func(b string) syncClientConfig {
		c := cfgFor0(b)
		c.HTTPClient = &http.Client{Transport: rt}
		return c
	}}
}

func (r *df121Run) fork(t *testing.T, width int) nsReplicateResult {
	t.Helper()
	defer func(w int) { nsBatchWidth = w }(nsBatchWidth)
	nsBatchWidth = width
	res, err := replicateNamespace(namespaceReplicateConfig{Source: r.cfgFor("src"), Dest: r.cfgFor("dst"), DestMustBeAbsent: true})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// versions is each dst key's number of versions, current included.
func (r *df121Run) versions(t *testing.T, s *Store) []int {
	t.Helper()
	out := make([]int, 30)
	for i := range 30 {
		hist, cur, err := s.ListVersions("dst", fmt.Sprintf("k%03d", i))
		if err != nil {
			t.Fatal(err)
		}
		out[i] = len(hist) + btoi(cur != nil)
	}
	return out
}

// inOrder fails unless the dst keys published by the run (all but skip) carry increasing journal sequence numbers.
func (r *df121Run) inOrder(t *testing.T, skip ...string) {
	t.Helper()
	var last uint64
	for i := range 30 {
		e, err := r.srv.store.lookupObject("dst", fmt.Sprintf("k%03d", i))
		if err != nil || slices.Contains(skip, fmt.Sprintf("k%03d", i)) {
			continue
		}
		if e.seq <= last {
			t.Fatalf("k%03d published out of listing order", i)
		}
		last = e.seq
	}
}

// TestDF121ConcurrentWriters: a destination written by someone else between the batch's read and its commit
// point fails that entry alone with the per-entry path's precondition failure, as a write between the per-entry
// describe and commit does; the other entries publish in listing order. An unknown-identity destination replaced by
// an equivalent object is left unchanged (the store's idempotent hit), by a different one refused.
func TestDF121ConcurrentWriters(t *testing.T) {
	conflict := fmt.Sprintf("replicate: %v", errSyncRemoteConflict)
	for _, tc := range []struct {
		name   string
		before func(r *df121Run) // destination state before the fork
		during []byte            // what the writer puts at k005 just before the commit point
		failed bool
		body   string
		unch   int
	}{
		{"absent then created", nil, []byte("writer"), true, "writer", 0},
		// a killed run's admitted batch landing between this run's read and its commit
		{"absent then equivalent", nil, []byte("source object 5"), false, "source object 5", 1},
		{"equivalent then overwritten", func(r *df121Run) { putObj(t, r.srv, "dst", "k005", []byte("source object 5")) }, []byte("writer"), true, "writer", 0},
		{"unknown then equivalent", func(r *df121Run) { df121Legacy(t, r.srv, "dst", "k005", "old") }, []byte("source object 5"), false, "source object 5", 1},
		{"unknown then different", func(r *df121Run) { df121Legacy(t, r.srv, "dst", "k005", "old") }, []byte("writer"), true, "writer", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newDF121Run(t)
			if tc.before != nil {
				tc.before(r)
			}
			var calls atomic.Int32
			withTestHook(t, func(point string) {
				if point == hookAfterManifestPublished && calls.Add(1) == 6 { // entry k005, before its group commits
					putObj(t, r.srv, "dst", "k005", tc.during)
				}
			})
			res := r.fork(t, 128)
			withTestHook(t, nil)
			if r.rt.paths[nativeBatchNamespace] != 1 {
				t.Fatalf("paths %v", r.rt.paths)
			}
			if tc.failed != (res.Failed == 1) || res.Replicated != 30-res.Failed || res.Stats.Unchanged != tc.unch {
				t.Fatalf("result %s", df121Result(res))
			}
			if tc.failed && (res.Failures[0].Key != "k005" || res.Failures[0].Err.Error() != conflict) {
				t.Fatalf("failure %v", res.Failures[0].Err)
			}
			if _, body, err := r.srv.store.GetObject("dst", "k005"); err != nil || string(body) != tc.body {
				t.Fatalf("k005: %q %v", body, err)
			}
			r.inOrder(t, "k005") // the writer's
		})
	}
}

// df121Legacy publishes body at bucket/key as a manifest without an object digest: an identity only the store can
// compare.
func df121Legacy(t *testing.T, srv *Server, bucket, key, body string) {
	t.Helper()
	putObj(t, srv, bucket, key, []byte(body))
	entry, _, err := srv.store.GetObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	man := mustManifestFor(t, srv.store, entry)
	sha, _ := decodeHexSHA256(man.ObjectSHA256)
	legacy := buildManifestV1FromRefs(man.Chunks, man.TotalLength, sha, man.ETag, man.ContentType, nil)
	legacy.ObjectSHA256 = ""
	if _, _, err := srv.store.publish(publicationIntent{bucket: bucket, key: key, man: legacy}); err != nil {
		t.Fatal(err)
	}
}

// TestDF121LostReplies: a batch whose answer was lost is asked for again and replayed, never run twice; a server
// that restarted (new epoch) in between answers outcome unknown, which the run reports for that batch's entries
// without trying them again, though they did commit once; a request lost before the server saw it runs on retry;
// SlowDown is retried; and a peer without the endpoint gets the per-entry path for every entry.
func TestDF121LostReplies(t *testing.T) {
	lose := func(base http.RoundTripper, restart *Server) func(r *http.Request, n int) (*http.Response, error, bool) {
		return func(r *http.Request, n int) (*http.Response, error, bool) {
			if r.URL.Path != nativeBatchNamespace || n != 2 {
				return nil, nil, false
			}
			resp, err := base.RoundTrip(r)
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			if restart != nil {
				restart.nsBatches = nsBatchTable{}
			}
			return nil, errors.New("connection reset (answer lost)"), true
		}
	}
	for _, tc := range []struct {
		name     string
		fault    func(r *df121Run) func(*http.Request, int) (*http.Response, error, bool)
		posts    int
		unknown  int
		versions int
	}{
		{"replayed", func(r *df121Run) func(*http.Request, int) (*http.Response, error, bool) { return lose(r.rt.base, nil) }, 4, 0, 1},
		{"restarted", func(r *df121Run) func(*http.Request, int) (*http.Response, error, bool) {
			return lose(r.rt.base, r.srv)
		}, 4, 10, 1},
		{"never sent", func(*df121Run) func(*http.Request, int) (*http.Response, error, bool) {
			return func(r *http.Request, n int) (*http.Response, error, bool) {
				return nil, errors.New("dial: connection refused"), r.URL.Path == nativeBatchNamespace && n == 2
			}
		}, 4, 0, 1},
		{"slow down", func(*df121Run) func(*http.Request, int) (*http.Response, error, bool) {
			return func(r *http.Request, n int) (*http.Response, error, bool) {
				if r.URL.Path != nativeBatchNamespace || n != 2 {
					return nil, nil, false
				}
				return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(`{"code":"SlowDown"}`)), Header: http.Header{}}, nil, true
			}
		}, 4, 0, 1},
		{"old peer", func(*df121Run) func(*http.Request, int) (*http.Response, error, bool) {
			return func(r *http.Request, n int) (*http.Response, error, bool) {
				if r.URL.Path != nativeBatchNamespace {
					return nil, nil, false
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader("not found")), Header: http.Header{}}, nil, true
			}
		}, 1, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newDF121Run(t)
			r.rt.fault = tc.fault(r)
			res := r.fork(t, 10)
			if r.rt.paths[nativeBatchNamespace] != tc.posts || res.Failed != tc.unknown || res.Replicated != 30-tc.unknown {
				t.Fatalf("result %s, paths %v", df121Result(res), r.rt.paths)
			}
			for _, f := range res.Failures {
				if !strings.HasPrefix(f.Err.Error(), "replicate: namespace batch outcome unknown: ") || f.Key < "k010" || f.Key > "k019" {
					t.Fatalf("failure %s: %v", f.Key, f.Err)
				}
			}
			if tc.name == "old peer" && r.rt.paths[zeros3SyncCommitPath] != 30 {
				t.Fatalf("the per-entry path did not take over: %v", r.rt.paths)
			}
			for i, v := range r.versions(t, r.srv.store) {
				if v != tc.versions {
					t.Fatalf("k%03d has %d versions", i, v)
				}
			}
			r.inOrder(t)
		})
	}
}

// TestDF121BatchProtocol: an original arriving again is refused (DuplicateRequest), a retry replays the
// admitted reply byte for byte, a retry naming another epoch is refused as outcome unknown, and malformed
// requests are refused before anything runs.
func TestDF121BatchProtocol(t *testing.T) {
	r := newDF121Run(t)
	srv := r.srv
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := r.cfgFor("dst")
	signer := testSigner{accessKey: cfg.Creds.AccessKeyID, secretKey: cfg.Creds.SecretAccessKey, region: cfg.Region}
	epoch := srv.nsBatches.currentEpoch()
	send := func(req nsBatchRequest) (int, string) {
		b, _ := json.Marshal(req)
		status, body := doSyncRequest(t, ts.Client(), ts.URL, signer, http.MethodPost, nativeBatchNamespace, b)
		return status, string(body)
	}
	req := nsBatchRequest{Version: nativeBatchVersion, Op: "fork", Token: "t1", Seq: 1, Epoch: epoch, SourceBucket: "src", DestBucket: "dst",
		Items: []nsBatchEntry{{Source: "k000", Dest: "k000"}, {Source: "nope", Dest: "nope"}}}
	status, first := send(req)
	if status != http.StatusOK || !strings.Contains(first, `"done"`) || !strings.Contains(first, `"source"`) {
		t.Fatalf("%d %s", status, first)
	}
	if status, body := send(req); status != http.StatusConflict || !strings.Contains(body, "DuplicateRequest") {
		t.Fatalf("original again: %d %s", status, body)
	}
	req.Attempt = 1
	if status, body := send(req); status != http.StatusOK || body != first {
		t.Fatalf("retry: %d %s", status, body)
	}
	req.Epoch = "another"
	if status, body := send(req); status != http.StatusConflict || !strings.Contains(body, "CommitOutcomeUnknown") {
		t.Fatalf("other epoch: %d %s", status, body)
	}
	if v := r.versions(t, srv.store); v[0] != 1 {
		t.Fatalf("k000 has %d versions", v[0])
	}
	for _, bad := range []nsBatchRequest{
		{Version: nativeBatchVersion, Op: "copy", Token: "t2", Seq: 1, SourceBucket: "src", DestBucket: "dst", Items: req.Items},
		{Version: nativeBatchVersion, Op: "fork", Token: "t2", Seq: 1, SourceBucket: "src", DestBucket: "dst"},
		{Version: nativeBatchVersion, Op: "fork", Token: "t2", Seq: 1, SourceBucket: "src", DestBucket: "dst", Items: []nsBatchEntry{{"a", "x"}, {"b", "x"}}},
		{Version: nativeBatchVersion, Op: "restore", Token: "t2", Seq: 1, DestBucket: "dst", Items: req.Items},
		{Version: nativeBatchVersion, Op: "fork", Seq: 1, SourceBucket: "src", DestBucket: "dst", Items: req.Items},
	} {
		if status, body := send(bad); status != http.StatusBadRequest {
			t.Fatalf("%+v: %d %s", bad, status, body)
		}
	}
}

// TestDF121Crash: a crash before a group's commit leaves none of the group, one after it all of it, and the
// reopened store verifies clean; the rerun completes the fork as a per-entry rerun would.
func TestDF121Crash(t *testing.T) {
	for _, point := range []string{hookAfterManifestPublished, hookAfterApplyBeforeResponse} {
		t.Run(point, func(t *testing.T) {
			r := newDF121Run(t)
			var calls atomic.Int32
			withTestHook(t, func(p string) {
				if p == point && calls.Add(1) == 6 || p == point && p == hookAfterApplyBeforeResponse {
					panic(simulatedCrash{point: p})
				}
			})
			req := nsBatchRequest{Version: nativeBatchVersion, Op: "fork", Token: "t", Seq: 1, SourceBucket: "src", DestBucket: "dst"}
			for i := range 30 {
				req.Items = append(req.Items, nsBatchEntry{Source: fmt.Sprintf("k%03d", i), Dest: fmt.Sprintf("k%03d", i)})
			}
			runExpectingSimulatedCrash(t, func() { r.srv.namespaceBatch(context.Background(), req) })
			withTestHook(t, nil)
			s, err := OpenStore(r.dir)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			want := 0
			if point == hookAfterApplyBeforeResponse {
				want = 1
			}
			for i, v := range r.versions(t, s) {
				if v != want {
					t.Fatalf("k%03d: %d versions after the crash", i, v)
				}
			}
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}
}

// TestDF121RestoreSnapshotReads: a batched restore decodes the snapshot once for the show and once per batch
// (its session's index when one is open), never per entry, closes its session, and lands exactly what the
// per-entry restore lands.
func TestDF121RestoreSnapshotReads(t *testing.T) {
	for _, sessions := range []bool{true, false} {
		t.Run(fmt.Sprintf("sessions=%v", sessions), func(t *testing.T) {
			srv, _, cfg, id, closeFn := fb02SnapshotFixture(t, 30)
			defer closeFn()
			table := srv.snapSessions
			if !sessions {
				srv.snapSessions = nil
			}
			dest := cfg
			dest.Bucket = "b"
			defer func(w int) { nsBatchWidth = w }(nsBatchWidth)
			for _, run := range []struct {
				prefix  string
				width   int
				decodes int64
			}{{"batched", 10, map[bool]int64{true: 2, false: 4}[sessions]}, {"per-entry", 0, map[bool]int64{true: 2, false: 31}[sessions]}} {
				nsBatchWidth = run.width
				decodes := fb02SnapshotDecodes(t)
				res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: id, Dest: dest, DestPrefix: run.prefix})
				if err != nil || !res.OK() || res.Replicated != 30 {
					t.Fatalf("%s: %+v %v", run.prefix, res, err)
				}
				if got := decodes.Load(); got != run.decodes {
					t.Fatalf("%s restore decoded the snapshot %d times, want %d", run.prefix, got, run.decodes)
				}
				if sessions && fb02Sessions(srv) != 0 {
					t.Fatalf("%s restore left a session open", run.prefix)
				}
			}
			srv.snapSessions = table
			for i := range 30 {
				a, am, _ := srv.store.headServed("b", fmt.Sprintf("batched/k%04d", i))
				b, bm, _ := srv.store.headServed("b", fmt.Sprintf("per-entry/k%04d", i))
				if a == nil || b == nil || a.etag != b.etag || a.size != b.size || a.contentType != b.contentType ||
					am.man.ObjectSHA256 != bm.man.ObjectSHA256 || !slices.Equal(am.man.Metadata, bm.man.Metadata) {
					t.Fatalf("object %d differs between the batched and per-entry restores", i)
				}
			}
		})
	}
}
