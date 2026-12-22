package main

// DF126: confirmed defects after the DF125 consolidation. A commit whose reply was lost is settled from the
// destination under its original precondition wherever a client sends one; maintenance drains a backlog of loose
// chunks without waiting for its interval.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// TestDF126BatchCanceledBeforeItRan: a namespace batch whose connection broke after it was admitted and before its
// first entry ran attempted nothing, and the retry replays exactly that. Its entries must be sent again, not failed.
func TestDF126BatchCanceledBeforeItRan(t *testing.T) {
	r := newDF121Run(t)
	r.rt.fault = func(req *http.Request, n int) (*http.Response, error, bool) {
		if req.URL.Path != nativeBatchNamespace || n != 2 {
			return nil, nil, false
		}
		// What net/http does when it notices the broken connection: the handler's context ends.
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		body, _ := io.ReadAll(req.Body)
		in := req.Clone(ctx)
		in.RequestURI, in.Body = req.URL.RequestURI(), io.NopCloser(bytes.NewReader(body))
		in.Host = req.URL.Host
		rec := httptest.NewRecorder()
		r.srv.ServeHTTP(rec, in)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"skip"`) {
			t.Errorf("premise: %d %s", rec.Code, rec.Body)
		}
		return nil, errors.New("connection reset"), true
	}
	res := r.fork(t, 10)
	if !res.OK() || res.Replicated != 30 {
		t.Fatalf("a batch that ran nothing failed its entries: %s", df121Result(res))
	}
	for i, v := range r.versions(t, r.srv.store) {
		if v != 1 {
			t.Fatalf("k%03d has %d versions", i, v)
		}
	}
	r.inOrder(t)
}

// TestDF126BatchGatewayAnswer: a 502 or 504 from between the peers does not say whether the batch ran. The run
// asks for that attempt's outcome; it does not run the entries again on the per-entry path.
func TestDF126BatchGatewayAnswer(t *testing.T) {
	for _, code := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusGatewayTimeout} {
		for _, ran := range []bool{true, false} {
			t.Run(fmt.Sprintf("%d ran=%v", code, ran), func(t *testing.T) {
				r := newDF121Run(t)
				for i := range 30 { // equivalent destinations: the per-entry path would publish each again
					putObj(t, r.srv, "dst", fmt.Sprintf("k%03d", i), []byte(fmt.Sprintf("source object %d", i)))
				}
				r.rt.fault = func(req *http.Request, n int) (*http.Response, error, bool) {
					if req.URL.Path != nativeBatchNamespace || n != 2 {
						return nil, nil, false
					}
					if ran {
						resp, err := r.rt.base.RoundTrip(req)
						if err != nil {
							return nil, err, true
						}
						io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
					}
					return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader("<html>gateway</html>")), Header: http.Header{}}, nil, true
				}
				res := r.fork(t, 10)
				if !res.OK() || res.Replicated != 30 || r.rt.paths[zeros3SyncCommitPath] != 0 {
					t.Fatalf("%s, paths %v", df121Result(res), r.rt.paths)
				}
				for i, v := range r.versions(t, r.srv.store) {
					if v != 2 {
						t.Fatalf("k%03d has %d versions, want its old one and one publication", i, v)
					}
				}
			})
		}
	}
}

// df126Drop runs a request on inner and drops its reply.
func df126Drop(t *testing.T, w http.ResponseWriter, r *http.Request, inner http.Handler) {
	rec := httptest.NewRecorder()
	inner.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Errorf("%s: premise: the request was to succeed: %d %s", r.URL.Path, rec.Code, rec.Body)
	}
	panic(http.ErrAbortHandler)
}

// TestDF126WindowCommitReplyLost: recursive replication loses the reply of a window's commit, which was applied.
// Every object is reported replicated, with one new version, and a destination someone else wrote in between is
// left alone and reported as a conflict, not overwritten under a refreshed precondition.
func TestDF126WindowCommitReplyLost(t *testing.T) {
	for _, tc := range []struct {
		name           string
		applied, other bool
	}{{"applied", true, false}, {"never arrived", false, false}, {"applied, then written", true, true}, {"never arrived, written", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			p := newDF86ReplPeers(t, 4)
			bodies := df86ReplObjects(t, p.src, 12)
			const key = "replica/005" // in the second window
			for i := range 12 {
				_, err := p.dst.store.PutObject("destination", fmt.Sprintf("replica/%03d", i), []byte("old"), "text/plain", nil)
				mustOK(t, err)
			}
			toDst := strings.TrimPrefix(p.cfg.Dest.Endpoint, "http://")
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Host != toDst || r.URL.Path != nativeBatchCommit || p.count("destination "+nativeBatchCommit) != 2 {
					return false
				}
				if tc.applied {
					rec := httptest.NewRecorder()
					p.dst.ServeHTTP(rec, r)
				}
				if tc.other {
					_, err := p.dst.store.PutObject("destination", key, []byte("someone else"), "text/plain", nil)
					mustOK(t, err)
				}
				panic(http.ErrAbortHandler)
			}
			res, err := replicateNamespace(p.cfg)
			mustOK(t, err)
			want := btoi(tc.other)
			if res.Failed != want || res.Replicated != 12-want {
				t.Fatalf("replicated %d failed %d (%v)", res.Replicated, res.Failed, res.Failures)
			}
			if tc.other {
				if f := res.Failures[0]; f.Dest != key || !errors.Is(f.Err, errSyncRemoteConflict) {
					t.Fatalf("failure %s: %v", f.Dest, f.Err)
				}
				if _, got, err := p.dst.store.GetObject("destination", key); err != nil || string(got) != "someone else" {
					t.Fatalf("another writer's object was replaced by %q (%v)", got, err)
				}
				delete(bodies, "objects/005")
			}
			df86CheckReplica(t, p.dst, bodies)
			for k := range bodies {
				k = "replica/" + strings.TrimPrefix(k, "objects/")
				if hist, _, err := p.dst.store.ListVersions("destination", k); err != nil || len(hist) != 1 {
					t.Fatalf("%s: %d archived versions (%v), want the old one: a lost reply published it twice", k, len(hist), err)
				}
			}
			var logical int64
			for _, b := range bodies {
				logical += int64(len(b))
			}
			if res.Stats.LogicalBytes != logical {
				t.Fatalf("logical bytes %d, want %d", res.Stats.LogicalBytes, logical)
			}
		})
	}
}

// TestDF126RestoreCommitReplyLost: a per-entry restore loses the reply of one commit that was applied, with and
// without the snapshot witness in the commit: the entry is settled from the destination, once.
func TestDF126RestoreCommitReplyLost(t *testing.T) {
	defer func(w int, c bool) { nsBatchWidth, restoreCommitWitness = w, c }(nsBatchWidth, restoreCommitWitness)
	nsBatchWidth = 0
	for _, witness := range []bool{true, false} {
		for _, how := range []string{"reset", "502"} {
			t.Run(fmt.Sprintf("witness=%v/%s", witness, how), func(t *testing.T) {
				restoreCommitWitness = witness
				srv, _, cfg, closeFn := newSnapshotTestServer(t, "b", "d")
				defer closeFn()
				for i := range 20 {
					_, err := srv.store.PutObject("b", fmt.Sprintf("k%03d", i), genRandomBytes(int64(12600+i), 5000), "text/x", map[string]string{"i": fmt.Sprint(i)})
					mustOK(t, err)
				}
				snap, err := createSnapshotRemote(cfg, "b", "")
				mustOK(t, err)
				base := cfg.HTTPClient.Transport
				commits := 0
				cfg.HTTPClient = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
					if r.URL.Path != zeros3SyncCommitPath {
						return base.RoundTrip(r)
					}
					commits++
					resp, err := base.RoundTrip(r)
					if commits != 12 || err != nil {
						return resp, err
					}
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if how == "502" {
						return &http.Response{StatusCode: http.StatusBadGateway, Body: io.NopCloser(strings.NewReader("bad gateway")), Header: http.Header{}}, nil
					}
					return nil, errors.New("connection reset")
				})}
				dst := cfg
				dst.Bucket = "d"
				res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cfg, SnapshotID: snap.SnapshotID, Dest: dst})
				mustOK(t, err)
				if !res.OK() || res.Replicated != 20 || commits != 20 {
					t.Fatalf("%d commits; %s", commits, df121Result(res))
				}
				for i := range 20 {
					hist, cur, err := srv.store.ListVersions("d", fmt.Sprintf("k%03d", i))
					if err != nil || cur == nil || len(hist) != 0 {
						t.Fatalf("k%03d: %d archived versions, current %v (%v)", i, len(hist), cur != nil, err)
					}
				}
			})
		}
	}
}

// TestDF126ImportReplyLost: an authority import sent on its own loses its reply after the destination published
// it. The destination answers a repeated import idempotently, so the run sends it again.
func TestDF126ImportReplyLost(t *testing.T) {
	if authCommitHook != nil {
		t.Skip("authority-off fixture: retired manifests export no closures")
	}
	src, cur, newDest := df99Chains(t, 3)
	dst := newDest(true)
	keys := slices.Sorted(maps.Keys(cur))
	before := map[string]int{}
	for _, k := range keys {
		before[k] = df88Versions(dst.s, k)
	}
	lost := false
	res, _, attempts := df99Replicate(t, src, dst, 1, nil, func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
		if r.URL.Path != zeros3AuthImportPath || lost {
			return false
		}
		lost = true
		df126Drop(t, w, r, inner)
		return true
	})
	if !lost || !res.OK() || res.Replicated != len(keys) {
		t.Fatalf("lost %v, imports %v: %+v", lost, attempts, res)
	}
	for _, k := range keys {
		if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
			t.Fatalf("%s differs: %v", k, err)
		}
		if n := df88Versions(dst.s, k); n != before[k]+1 {
			t.Fatalf("%s has %d versions, was %d", k, n, before[k])
		}
	}
}
