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
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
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
// without the snapshot witness in the commit: the entry is settled from the destination, once. A destination
// with operation receipts (DF146) gets that commit again under its ID and answers it from the receipt.
func TestDF126RestoreCommitReplyLost(t *testing.T) {
	defer func(w int, c bool) { nsBatchWidth, restoreCommitWitness = w, c }(nsBatchWidth, restoreCommitWitness)
	nsBatchWidth = 0
	for _, witness := range []bool{true, false} {
		for _, how := range []string{"reset", "502", "reset+receipts", "502+receipts"} {
			t.Run(fmt.Sprintf("witness=%v/%s", witness, how), func(t *testing.T) {
				how, receipts := strings.CutSuffix(how, "+receipts")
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
					if r.URL.Path == zeros3SyncInfoPath && !receipts {
						resp, err := base.RoundTrip(r)
						if err == nil {
							b, _ := io.ReadAll(resp.Body)
							resp.Body.Close()
							b = df124HideOperations(b)
							resp.Body, resp.ContentLength = io.NopCloser(bytes.NewReader(b)), int64(len(b))
						}
						return resp, err
					}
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
				if !res.OK() || res.Replicated != 20 || commits != 20+btoi(receipts) {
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
	g1CDCSpecific(t, "cdcbaseline") // retired manifests export no closures, and this is about one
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

// df126Loose is a packed-format store holding n objects of size bytes as loose chunks: text where text(i) holds,
// random bytes elsewhere. It returns the text objects' chunk count too.
func df126Loose(t *testing.T, n, size int, text func(i int) bool) (string, *Store, map[string][]byte, int) {
	t.Helper()
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	mustOK(t, s.CreateBucket("b"))
	want := map[string][]byte{}
	df85Put(t, s, want, "seed", df72Text(1, 2<<10))
	s.sealSegments()
	defer func(a bool, b int64) { smallObjectSegments, directPackMinBytes = a, b }(smallObjectSegments, directPackMinBytes)
	smallObjectSegments, directPackMinBytes = false, 0
	r, texts := rand.New(rand.NewPCG(126, 1)), 0
	for i := range n {
		b := df72Text(500+i, size)[:size]
		if text(i) {
			texts++
		} else {
			for j := range b {
				b[j] = byte(r.Uint32())
			}
		}
		df85Put(t, s, want, fmt.Sprintf("k%03d", i), b)
	}
	return dir, s, want, texts
}

// TestDF126LooseMixPacked: loose chunks that compress join a pack whatever share of the store does not.
func TestDF126LooseMixPacked(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts loose chunk files
	for _, c := range []struct{ size, every int }{{34768, 4}, {34768, 8}, {32768, 5}, {60000, 6}} {
		t.Run(fmt.Sprintf("%d/%d", c.size, c.every), func(t *testing.T) {
			dir, s, want, texts := df126Loose(t, 64, c.size, func(i int) bool { return i%c.every == 0 })
			df101Age(t, dir, 1000*time.Hour)
			rep := df85Pass(t, s, df72TestOpts())
			if rep.LoosePacked < texts || rep.LoosePacked > 2*texts+2 {
				t.Errorf("packed %d loose files, %d objects compress", rep.LoosePacked, texts)
			}
			b4Check(t, s, want)
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// TestDF126LooseProbeMemo: a mix is probed file by file once per process, in bounded steps, and a uniform store of
// either kind only by its sample.
func TestDF126LooseProbeMemo(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func(n int) { looseProbeFiles = n }(looseProbeFiles)
	looseProbeFiles = 300
	defer func(v bool) { maintPackOpaqueOn = v }(maintPackOpaqueOn)
	maintPackOpaqueOn = false                                                              // counts probes; what does not compress is packed for another reason (TestDF195OpaqueLoosePacked)
	dir, s, want, texts := df126Loose(t, 400, 12000, func(i int) bool { return i%5 == 0 }) // one chunk each
	defer s.Close()
	df101Age(t, dir, 1000*time.Hour)
	n := df101LiveLoose(t, s, dir)
	a := df85Pass(t, s, df72TestOpts())
	b := df85Pass(t, s, df72TestOpts())
	c := df85Pass(t, s, df72TestOpts())
	t.Logf("%d loose files, %d objects compress: probed %d+%d+%d, deferred %d+%d+%d, packed %d+%d+%d", n, texts, a.LooseProbed, b.LooseProbed,
		c.LooseProbed, a.LooseDeferred, b.LooseDeferred, c.LooseDeferred, a.LoosePacked, b.LoosePacked, c.LoosePacked)
	if a.LooseProbed != 300 || a.LooseDeferred != n-300 || !a.continuation() || b.LooseProbed != n-300 || b.LooseDeferred != 0 ||
		c.LooseProbed != 0 || c.LoosePacked != 0 || a.LoosePacked+b.LoosePacked != texts {
		t.Errorf("a mix probed 300 files at a time: %+v\n%+v\n%+v", a, b, c)
	}
	b4Check(t, s, want)
	for _, text := range []bool{true, false} {
		dir, s, _, _ := df126Loose(t, 160, 12000, func(int) bool { return text })
		df101Age(t, dir, 1000*time.Hour)
		n := df101LiveLoose(t, s, dir)
		rep := df85Pass(t, s, df72TestOpts())
		if rep.LooseProbed != looseProbeSample || rep.LooseDeferred != 0 || text != (rep.LoosePacked == n) || !text && rep.LoosePacked != 0 {
			t.Errorf("uniform (text %v): probed %d, deferred %d, packed %d of %d", text, rep.LooseProbed, rep.LooseDeferred, rep.LoosePacked, n)
		}
		mustOK(t, s.Close())
	}
}

// TestDF126LooseBacklogContinues: loose files past one pass's bounds are packed after a short gap, not one bound an
// interval (512 MiB an hour by default), and the drained store schedules nothing more.
func TestDF126LooseBacklogContinues(t *testing.T) {
	g1CDCSpecific(t, "layout")
	defer func(d time.Duration) { maintContinueMinGap = d }(maintContinueMinGap)
	maintContinueMinGap = 10 * time.Millisecond
	dir, s, want, _ := df126Loose(t, 200, 40000, func(int) bool { return true })
	defer s.Close()
	df101Age(t, dir, 1000*time.Hour)
	opt := df72TestOpts()
	opt.TargetBytes, opt.MaxSourcePacks = 1<<20, 1
	mustOK(t, s.startMaintenance(opt, time.Hour, -1)) // no duty limit: the pass has no checkpoint
	defer s.stopMaintenance()
	s.triggerMaintenance()
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if st := s.maintenanceStatus(); st.Last != nil && !st.Running && st.ContinueAt == nil {
			t.Logf("%d passes, %d continued, %d loose left", st.Passes, st.Continued, df101LiveLoose(t, s, dir))
			break
		}
		if time.Now().After(end) {
			t.Fatalf("still continuing: %+v", s.maintenanceStatus())
		}
	}
	if n, st := df101LiveLoose(t, s, dir), s.maintenanceStatus(); n > 2 || st.Passes < 3 {
		t.Errorf("%d loose files left with no continuation due", n)
	}
	b4Check(t, s, want)
}

// TestDF126DeadBacklogContinues: the same for dead files past MaxDeletes.
func TestDF126DeadBacklogContinues(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir, s, want, _ := df126Loose(t, 40, 40000, func(int) bool { return false })
	defer s.Close()
	for i := range 30 {
		k := fmt.Sprintf("k%03d", i)
		mustOK(t, s.DeleteObject("b", k))
		delete(want, k)
	}
	df92Prune(t, s, "b")
	time.Sleep(10 * time.Millisecond) // every file predates the mark
	opt := df72TestOpts()
	opt.MaxDeletes = 10
	rep := df85Pass(t, s, opt)
	if n := rep.filesDeleted(); n != 10 || !rep.DeadDeferred || !rep.continuation() {
		t.Fatalf("a pass bounded to 10 of at least 30 dead files: %d deleted, deferred %v, continues %v; retained %d, %d loose, %d live", n, rep.DeadDeferred, rep.continuation(), rep.RetainedPinned, len(df101LooseFiles(t, dir)), df101LiveLoose(t, s, dir))
	}
	for i := 0; rep.continuation(); i++ {
		if rep = df85Pass(t, s, opt); i > 20 {
			t.Fatalf("no end: %+v", rep)
		}
	}
	if n, live := len(df101LooseFiles(t, dir)), df101LiveLoose(t, s, dir); n != live {
		t.Errorf("%d loose files, %d live", n, live)
	}
	b4Check(t, s, want)
}
