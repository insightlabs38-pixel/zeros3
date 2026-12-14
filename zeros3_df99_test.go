package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func df99SHA(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

// df99Replicate replicates src's cur/ into dst's cur/ with the given lookahead. hook (optional) is
// authImportHook for the run; front (optional) sees every destination request first and may answer it.
// It returns the result, the number of batched-import requests, and the keys imports were attempted for,
// in order (per-object and batched alike).
func df99Replicate(t *testing.T, src, dst *authLab, lookahead int, hook func(string) error, front func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool) (nsReplicateResult, int, []string) {
	t.Helper()
	old := authReplLookahead
	authReplLookahead = lookahead
	defer func() { authReplLookahead = old }()
	var mu sync.Mutex
	var attempts []string
	authImportHook = func(key string) error {
		mu.Lock()
		attempts = append(attempts, key)
		mu.Unlock()
		if hook != nil {
			return hook(key)
		}
		return nil
	}
	defer func() { authImportHook = nil }()
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	sts := httptest.NewServer(NewServer(src.s, creds, defaultRegion))
	defer sts.Close()
	inner := NewServer(dst.s, creds, defaultRegion)
	batches := 0
	dts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == zeros3AuthImportBatchPath {
			mu.Lock()
			batches++
			mu.Unlock()
		}
		if front != nil && front(w, r, inner) {
			return
		}
		inner.ServeHTTP(w, r)
	}))
	defer dts.Close()
	res, err := replicateNamespace(namespaceReplicateConfig{
		Source:       syncClientConfig{Endpoint: sts.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
		SourcePrefix: "cur",
		Dest:         syncClientConfig{Endpoint: dts.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
		DestPrefix:   "cur", PreferAuthority: true, NativeBatch: true,
	})
	mustOK(t, err)
	return res, batches, attempts
}

// df99Chains is a namespace whose objects all import as closures into a destination holding their bases.
func df99Chains(t *testing.T, chains int) (*authLab, map[string][]byte, func(bool) *authLab) {
	return df88AuthNamespace(t, chains)
}

// TestDF99AuthorityBatchEquivalent: batched imports publish what the sequential loop publishes, with the
// same stats, one new version per key and imports attempted in listing order, with and without bases;
// an identical rerun neither imports nor negotiates (every object is unchanged); a destination that does
// not offer batches gets per-object imports with the same outcome.
func TestDF99AuthorityBatchEquivalent(t *testing.T) {
	src, cur, newDest := df99Chains(t, 12)
	keys := slices.Sorted(maps.Keys(cur))
	noBatch := func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
		if r.URL.Path != zeros3SyncInfoPath {
			return false
		}
		rec := httptest.NewRecorder()
		inner.ServeHTTP(rec, r)
		w.WriteHeader(rec.Code)
		w.Write(bytes.Replace(rec.Body.Bytes(), []byte(`"authority_import_batch"`), []byte(`"authority_import_batch_unknown"`), 1))
		return true
	}
	for _, base := range []bool{true, false} {
		t.Run(fmt.Sprintf("base=%v", base), func(t *testing.T) {
			var stats []syncStats
			for _, run := range []struct {
				la    int
				front func(http.ResponseWriter, *http.Request, http.Handler) bool
			}{{1, nil}, {32, nil}, {32, noBatch}} {
				dst := newDest(base)
				before := map[string]int{}
				for _, k := range keys {
					before[k] = df88Versions(dst.s, k)
				}
				res, batches, attempts := df99Replicate(t, src, dst, run.la, nil, run.front)
				if !res.OK() || res.Replicated != len(keys) {
					t.Fatalf("la %d: %+v", run.la, res)
				}
				if wantBatches := run.la > 1 && run.front == nil && base && authCommitHook == nil; (batches > 0) != wantBatches {
					t.Fatalf("la %d: %d batched imports", run.la, batches)
				}
				if !slices.IsSorted(attempts) {
					t.Fatalf("la %d: imports out of listing order: %v", run.la, attempts)
				}
				for _, k := range keys {
					if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
						t.Fatalf("la %d: %s differs: %v", run.la, k, err)
					}
					if n := df88Versions(dst.s, k); n != before[k]+1 {
						t.Fatalf("la %d: %s has %d versions, was %d", run.la, k, n, before[k])
					}
				}
				stats = append(stats, res.Stats)
				again, batches, attempts := df99Replicate(t, src, dst, run.la, nil, run.front)
				if !again.OK() {
					t.Fatalf("la %d rerun: %+v", run.la, again)
				}
				if base && authCommitHook == nil && (again.Stats.Unchanged != len(keys) || batches != 0 || len(attempts) != 0) {
					t.Fatalf("la %d rerun: %+v, %d batches, imports %v", run.la, again, batches, attempts)
				}
			}
			if stats[0] != stats[1] || stats[0] != stats[2] {
				t.Fatalf("stats differ:\nsequential %+v\nbatched    %+v\nper-object %+v", stats[0], stats[1], stats[2])
			}
		})
	}
}

// TestDF99AuthorityBatchPartialFailure: inside batches, another writer replaces one key after it was
// observed (its import fails its precondition and the batch goes on) and another key's import fails (the
// batch stops; the items after it are imported again on their own). The changed key keeps the other
// writer's version and reports a conflict; the failed key reports its error; every other key replicates
// with exactly one new version; publication stays in listing order.
func TestDF99AuthorityBatchPartialFailure(t *testing.T) {
	src, cur, newDest := df99Chains(t, 12)
	dst := newDest(true)
	keys := slices.Sorted(maps.Keys(cur))
	before := map[string]int{}
	for _, k := range keys {
		before[k] = df88Versions(dst.s, k)
	}
	changed, broken := "cur/c02", "cur/c06"
	failedOnce := false
	var published []string
	res, batches, attempts := df99Replicate(t, src, dst, 32, func(key string) error {
		switch {
		case key == changed:
			if _, err := dst.s.PutObject("b", changed, []byte("another writer"), "text/plain", nil); err != nil {
				t.Error(err)
			}
		case key == broken:
			failedOnce = true
			return errors.New("injected")
		default:
			published = append(published, key)
		}
		return nil
	}, nil)
	if authCommitHook != nil {
		// Every manifest retired: no closure is used, nothing is imported, every key replicates by chunks.
		df99AllReplicated(t, res, batches, attempts, dst, cur, before)
		return
	}
	if batches == 0 || !failedOnce {
		t.Fatalf("no batch exercised the failure: %d batches, attempts %v", batches, attempts)
	}
	if res.Replicated != len(keys)-2 || res.Failed != 2 || res.Failures[0].Key != changed || res.Failures[1].Key != broken ||
		!errors.Is(res.Failures[0].Err, errSyncRemoteConflict) || !strings.Contains(res.Failures[1].Err.Error(), "injected") {
		t.Fatalf("%+v", res)
	}
	if !slices.IsSorted(published) {
		t.Fatalf("publication out of listing order: %v", published)
	}
	for _, k := range keys {
		_, got, err := dst.s.GetObject("b", k)
		switch k {
		case changed:
			if string(got) != "another writer" {
				t.Fatalf("%s: the other writer's version was replaced", k)
			}
		case broken:
			if err == nil && bytes.Equal(got, cur[k]) {
				t.Fatalf("%s replicated although its import failed", k)
			}
		default:
			if err != nil || !bytes.Equal(got, cur[k]) {
				t.Fatalf("%s differs: %v", k, err)
			}
			if n := df88Versions(dst.s, k); n != before[k]+1 {
				t.Fatalf("%s has %d versions, was %d", k, n, before[k])
			}
		}
	}
}

// TestDF99AuthorityBatchLostReply: the destination imports and publishes a whole batch but its reply is
// lost. The client imports each item again with its original precondition; the destination answers
// idempotently, so every key replicates with exactly one new version and no duplicate history.
func TestDF99AuthorityBatchLostReply(t *testing.T) {
	src, cur, newDest := df99Chains(t, 8)
	dst := newDest(true)
	keys := slices.Sorted(maps.Keys(cur))
	before := map[string]int{}
	for _, k := range keys {
		before[k] = df88Versions(dst.s, k)
	}
	lost := 0
	res, batches, attempts := df99Replicate(t, src, dst, 32, nil, func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
		if r.URL.Path != zeros3AuthImportBatchPath {
			return false
		}
		rec := httptest.NewRecorder()
		inner.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Errorf("batch failed: %d %s", rec.Code, rec.Body)
		}
		lost++
		conn, _, err := w.(http.Hijacker).Hijack() // the reply never arrives
		mustOK(t, err)
		conn.Close()
		return true
	})
	if authCommitHook != nil {
		df99AllReplicated(t, res, batches, attempts, dst, cur, before)
		return
	}
	if batches == 0 || lost == 0 {
		t.Fatal("no batch was sent")
	}
	if !res.OK() || res.Replicated != len(keys) {
		t.Fatalf("%+v", res)
	}
	for _, k := range keys {
		if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
			t.Fatalf("%s differs: %v", k, err)
		}
		if n := df88Versions(dst.s, k); n != before[k]+1 {
			t.Fatalf("%s has %d versions, was %d: a lost reply published twice", k, n, before[k])
		}
	}
}

// df99AllReplicated checks a run with every manifest retired (ZEROS3_G1_RETIRE_ALL): no closure was used,
// so nothing was imported or batched, and every key replicated by chunks with exactly one new version.
func df99AllReplicated(t *testing.T, res nsReplicateResult, batches int, attempts []string, dst *authLab, cur map[string][]byte, before map[string]int) {
	t.Helper()
	if !res.OK() || res.Replicated != len(cur) || batches != 0 || len(attempts) != 0 || res.Stats.AuthorityBytes != 0 {
		t.Fatalf("retired manifests: %+v, %d batches, imports %v", res, batches, attempts)
	}
	for k, want := range cur {
		if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s differs: %v", k, err)
		}
		if n := df88Versions(dst.s, k); n != before[k]+1 {
			t.Fatalf("%s has %d versions, was %d", k, n, before[k])
		}
	}
}

// df99Prepared plans and exports one object's closure (everything up to the import) against a destination.
func df99Prepared(t *testing.T, srcURL, dstURL, key string) (replicationPlan, *authPrepared) {
	t.Helper()
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	cfg := replicateConfig{Source: syncClientConfig{Endpoint: srcURL, Bucket: "b", Key: key, Creds: creds, Region: defaultRegion},
		Dest:            syncClientConfig{Endpoint: dstURL, Bucket: "b", Key: key, Creds: creds, Region: defaultRegion},
		PreferAuthority: true, session: newSyncSession(), authPrefix: true}
	p, err := planReplication(cfg)
	mustOK(t, err)
	prep, _, _, err := prepareAuthorityReplication(p)
	mustOK(t, err)
	if prep == nil {
		t.Fatalf("%s: no closure prepared", key)
	}
	t.Cleanup(prep.close)
	return p, prep
}

// TestDF99AuthorityBatchProtocol drives the batch endpoint directly: a corrupt closure fails alone and
// stops the batch (later items NotAttempted, nothing after it published); a stale precondition fails
// alone and the batch goes on; a duplicate item is answered unchanged; malformed, unsigned, oversized and
// over-count batches are refused before anything is imported; a stream that ends inside an item keeps
// the items before it and leaves the rest to the client.
func TestDF99AuthorityBatchProtocol(t *testing.T) {
	src, cur, newDest := df99Chains(t, 6)
	dst := newDest(true)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	sts := httptest.NewServer(NewServer(src.s, creds, defaultRegion))
	defer sts.Close()
	dts := httptest.NewServer(NewServer(dst.s, creds, defaultRegion))
	defer dts.Close()
	dcfg := syncClientConfig{Endpoint: dts.URL, Bucket: "b", Creds: creds, Region: defaultRegion}
	// Refused before anything is imported.
	raw := func(stream []byte, signed bool, decoded int64) int {
		r, _ := http.NewRequest(http.MethodPost, dts.URL+zeros3AuthImportBatchPath, nil)
		if !signed {
			r.Body = io.NopCloser(bytes.NewReader(stream))
			r.ContentLength = int64(len(stream))
			mustOK(t, signSigV4Request(r, creds, defaultRegion, df99SHA(stream), time.Now()))
		} else {
			r.Header.Set("Content-Encoding", "aws-chunked")
			r.Header.Set("X-Amz-Decoded-Content-Length", fmt.Sprint(decoded))
			signer, err := newAWSChunkSigner(r, dcfg)
			mustOK(t, err)
			var body bytes.Buffer
			if len(stream) > 0 {
				body.Write(signer.frame(stream))
			}
			body.Write(signer.frame(nil))
			r.Body = io.NopCloser(&body)
			r.ContentLength = int64(body.Len())
		}
		resp, err := http.DefaultClient.Do(r)
		mustOK(t, err)
		resp.Body.Close()
		return resp.StatusCode
	}
	head := func(n uint64) []byte { return binary.AppendUvarint([]byte(authImportBatchMagic), n) }
	for name, c := range map[string]struct {
		stream []byte
		signed bool
		want   int
	}{
		"bad magic":  {append([]byte("ZS3AIB9\n"), 1), true, http.StatusBadRequest},
		"zero items": {head(0), true, http.StatusBadRequest},
		"too many":   {head(maxAuthImportBatchItems + 1), true, http.StatusBadRequest},
		"unsigned":   {head(1), false, http.StatusForbidden},
	} {
		if got := raw(c.stream, c.signed, int64(len(c.stream))); got != c.want {
			t.Fatalf("%s: status %d, want %d", name, got, c.want)
		}
	}
	r, _ := http.NewRequest(http.MethodPost, dts.URL+zeros3AuthImportBatchPath, nil)
	r.Header.Set("Content-Encoding", "aws-chunked")
	r.Header.Set("X-Amz-Decoded-Content-Length", fmt.Sprint(maxAuthImportBatchBytes+1))
	if _, err := newAWSChunkSigner(r, dcfg); err != nil {
		t.Fatal(err)
	}
	r.Body = io.NopCloser(strings.NewReader(""))
	if resp, err := http.DefaultClient.Do(r); err == nil {
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("oversized: status %d", resp.StatusCode)
		}
		resp.Body.Close()
	}

	if authCommitHook != nil {
		return // every manifest retired: no closure to import; the refusals above hold regardless
	}
	keys := slices.Sorted(maps.Keys(cur))
	preps := map[string]*authPrepared{}
	for _, k := range keys[:5] {
		_, preps[k] = df99Prepared(t, sts.URL, dts.URL, k)
	}
	versions := func(k string) int { return df88Versions(dst.s, k) }
	v0 := map[string]int{}
	for _, k := range keys {
		v0[k] = versions(k)
	}
	corrupt := *preps[keys[1]]
	corrupt.body = slices.Clone(corrupt.body)
	corrupt.body[len(corrupt.body)-40] ^= 1 // inside the closure's last component or its digest
	corrupt.file = nil

	reply, err := postAuthorityImportBatch(dcfg, []*authPrepared{preps[keys[0]], &corrupt, preps[keys[2]]})
	mustOK(t, err)
	if o := reply.Items; o[0].Status != http.StatusOK || o[1].Status == http.StatusOK || o[1].Code == authImportBatchNotTried ||
		o[2].Code != authImportBatchNotTried {
		t.Fatalf("corrupt middle item: %+v", reply)
	}
	if versions(keys[0]) != v0[keys[0]]+1 || versions(keys[1]) != v0[keys[1]] || versions(keys[2]) != v0[keys[2]] {
		t.Fatal("corrupt middle item: wrong publications")
	}

	// keys[0] is now published: its precondition is stale. It fails alone; keys[2] still publishes; the
	// duplicate of keys[2] is answered unchanged without a second version.
	reply, err = postAuthorityImportBatch(dcfg, []*authPrepared{preps[keys[1]], preps[keys[2]], preps[keys[2]]})
	mustOK(t, err)
	if o := reply.Items; o[0].Status != http.StatusOK || o[1].Status != http.StatusOK || o[2].Status != http.StatusOK ||
		o[1].Commit.Unchanged || !o[2].Commit.Unchanged {
		t.Fatalf("duplicate: %+v", reply)
	}
	if _, pre := df99Prepared(t, sts.URL, dts.URL, keys[3]); true {
		if _, err := dst.s.PutObject("b", keys[3], []byte("another writer"), "text/plain", nil); err != nil {
			t.Fatal(err)
		}
		reply, err = postAuthorityImportBatch(dcfg, []*authPrepared{pre, preps[keys[4]]})
		mustOK(t, err)
		if o := reply.Items; o[0].Status != http.StatusPreconditionFailed || o[1].Status != http.StatusOK {
			t.Fatalf("stale precondition: %+v", reply)
		}
		if _, got, _ := dst.s.GetObject("b", keys[3]); string(got) != "another writer" {
			t.Fatal("stale precondition replaced the other writer's version")
		}
	}
	for _, k := range []string{keys[1], keys[2], keys[4]} {
		if versions(k) != v0[k]+1 {
			t.Fatalf("%s: %d versions, was %d", k, versions(k), v0[k])
		}
		if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
			t.Fatalf("%s differs", k)
		}
	}

	// A stream whose second item is cut short: the first item publishes, the second and third are left
	// to the client (NotAttempted), and the reply reports the stream error.
	fresh := newDest(true)
	fts := httptest.NewServer(NewServer(fresh.s, creds, defaultRegion))
	defer fts.Close()
	var items []*authPrepared
	for _, k := range keys[:3] {
		_, p := df99Prepared(t, sts.URL, fts.URL, k)
		items = append(items, p)
	}
	var stream bytes.Buffer
	stream.Write(head(3))
	for i, a := range items {
		b, err := io.ReadAll(a.reader())
		mustOK(t, err)
		stream.Write(binary.BigEndian.AppendUint64(nil, uint64(len(b))))
		if i == 1 {
			b = b[:len(b)/2]
		}
		stream.Write(b)
		if i == 1 {
			break
		}
	}
	fv := df88Versions(fresh.s, keys[0])
	r, _ = http.NewRequest(http.MethodPost, fts.URL+zeros3AuthImportBatchPath, nil)
	r.Header.Set("Content-Encoding", "aws-chunked")
	r.Header.Set("X-Amz-Decoded-Content-Length", fmt.Sprint(stream.Len()))
	signer, err := newAWSChunkSigner(r, dcfg)
	mustOK(t, err)
	var wire bytes.Buffer
	wire.Write(signer.frame(stream.Bytes()))
	wire.Write(signer.frame(nil))
	r.Body, r.ContentLength = io.NopCloser(&wire), int64(wire.Len())
	resp, err := http.DefaultClient.Do(r)
	mustOK(t, err)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var cut authImportBatchResponse
	mustOK(t, json.Unmarshal(body, &cut))
	if cut.Error == "" || cut.Items[0].Status != http.StatusOK || cut.Items[1].Code != authImportBatchNotTried || cut.Items[2].Code != authImportBatchNotTried {
		t.Fatalf("truncated stream: %s", body)
	}
	if df88Versions(fresh.s, keys[0]) != fv+1 {
		t.Fatal("truncated stream: the complete first item was not published")
	}
}

// TestDF99LookaheadAdmission: the authority pipeline admits authReplMinAhead objects whatever their size,
// more only while their listed sizes fit authReplSpoolBytes, and never more than authReplLookahead.
func TestDF99LookaheadAdmission(t *testing.T) {
	admitted := func(sizes ...int64) int { // how many admit without blocking, in order
		g := &authReplGate{}
		g.cond.L = &g.mu
		n := 0
		for _, size := range sizes {
			done := make(chan struct{})
			go func() { g.admit(size); close(done) }()
			select {
			case <-done:
				n++
			case <-time.After(50 * time.Millisecond):
				g.mu.Lock() // unblock the waiter so the goroutine ends
				g.admitted, g.bytes = 0, 0
				g.mu.Unlock()
				g.cond.Broadcast()
				<-done
				return n
			}
		}
		return n
	}
	big := int64(authReplSpoolBytes / 2)
	if n := admitted(big, big, big, big, big, big); n != authReplMinAhead {
		t.Fatalf("large objects: %d admitted, want %d", n, authReplMinAhead)
	}
	small := make([]int64, authReplLookahead+4)
	for i := range small {
		small[i] = 1 << 20
	}
	if n := admitted(small...); n != authReplLookahead {
		t.Fatalf("small objects: %d admitted, want %d", n, authReplLookahead)
	}
	mixed := []int64{1, 1, 1, 1, authReplSpoolBytes - 8, 1, 5, 1}
	if n := admitted(mixed...); n != 6 {
		t.Fatalf("mixed: %d admitted, want 6", n)
	}
}

// TestDF99AuthorityPartitionMixed: a -authority namespace mixing authority objects with ordinary ones is
// split by one batched source description: ordinary objects go as native windows (batched commits), the
// authority objects through the pipeline. Contents, versions and stats equal the sequential loop's.
func TestDF99AuthorityPartitionMixed(t *testing.T) {
	src, chains, newDest := df99Chains(t, 6)
	cur := maps.Clone(chains) // newDest places bases for chains only
	for i := range 9 {
		key := fmt.Sprintf("cur/plain%02d", i)
		body := genRandomBytes(int64(9900+i), 40_000+i)
		src.put(key, body) // after the migration: served as ordinary objects
		cur[key] = body
	}
	keys := slices.Sorted(maps.Keys(cur))
	var stats []syncStats
	for _, la := range []int{1, 32} {
		dst := newDest(true)
		before := map[string]int{}
		for _, k := range keys {
			before[k] = df88Versions(dst.s, k)
		}
		commits := 0
		res, _, _ := df99Replicate(t, src, dst, la, nil, func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
			if r.URL.Path == nativeBatchCommit {
				commits++
			}
			return false
		})
		if !res.OK() || res.Replicated != len(keys) {
			t.Fatalf("la %d: %+v", la, res)
		}
		if la > 1 && commits == 0 {
			t.Fatalf("la %d: ordinary objects were not committed in native windows", la)
		}
		for _, k := range keys {
			if _, got, err := dst.s.GetObject("b", k); err != nil || !bytes.Equal(got, cur[k]) {
				t.Fatalf("la %d: %s differs: %v", la, k, err)
			}
			if n := df88Versions(dst.s, k); n != before[k]+1 {
				t.Fatalf("la %d: %s has %d versions, was %d", la, k, n, before[k])
			}
		}
		stats = append(stats, res.Stats)
	}
	if stats[0] != stats[1] {
		t.Fatalf("stats differ:\nsequential %+v\npartitioned %+v", stats[0], stats[1])
	}
}

// TestDF99AuthorityPartitionConflictAndFailure: in a partitioned -authority run, ordinary objects commit in
// native windows. Another writer replaces one of them after the window observed it, and another's commit
// fails: the first reports a conflict and keeps the other writer's version, the second reports its error,
// every other key replicates with one new version.
func TestDF99AuthorityPartitionConflictAndFailure(t *testing.T) {
	src, chains, newDest := df99Chains(t, 3)
	cur := maps.Clone(chains)
	for i := range 8 {
		key := fmt.Sprintf("cur/plain%02d", i)
		body := genRandomBytes(int64(9700+i), 30_000+i)
		src.put(key, body)
		cur[key] = body
	}
	dst := newDest(true)
	keys := slices.Sorted(maps.Keys(cur))
	before := map[string]int{}
	for _, k := range keys {
		before[k] = df88Versions(dst.s, k)
	}
	changed, broken := "cur/plain02", "cur/plain05"
	res, _, _ := df99Replicate(t, src, dst, 32, nil, func(w http.ResponseWriter, r *http.Request, inner http.Handler) bool {
		if r.URL.Path != nativeBatchCommit {
			return false
		}
		body, err := io.ReadAll(r.Body)
		mustOK(t, err)
		var batch nativeBatchEnvelope[syncCommitRequest]
		mustOK(t, json.Unmarshal(body, &batch))
		for _, item := range batch.Items {
			if item.Key == changed {
				if _, err := dst.s.PutObject("b", changed, []byte("another writer"), "text/plain", nil); err != nil {
					t.Error(err)
				}
			}
		}
		rec := httptest.NewRecorder()
		r.Body = io.NopCloser(bytes.NewReader(body))
		inner.ServeHTTP(rec, r)
		var reply nativeBatchEnvelope[nativeBatchItem]
		mustOK(t, json.Unmarshal(rec.Body.Bytes(), &reply))
		for i, item := range batch.Items {
			if item.Key == broken {
				reply.Items[i] = nativeBatchItem{Status: http.StatusInternalServerError, Body: json.RawMessage(`{"code":"InternalError","message":"injected"}`)}
			}
		}
		writeSyncJSON(w, http.StatusOK, reply)
		return true
	})
	if res.Replicated != len(keys)-2 || res.Failed != 2 {
		t.Fatalf("%+v", res)
	}
	for _, f := range res.Failures {
		if f.Key != changed && f.Key != broken {
			t.Fatalf("unexpected failure %+v", f)
		}
	}
	for _, k := range keys {
		_, got, err := dst.s.GetObject("b", k)
		switch k {
		case changed:
			if string(got) != "another writer" {
				t.Fatalf("%s: the other writer's version was replaced", k)
			}
		case broken:
		default:
			if err != nil || !bytes.Equal(got, cur[k]) {
				t.Fatalf("%s differs: %v", k, err)
			}
			if n := df88Versions(dst.s, k); n != before[k]+1 {
				t.Fatalf("%s has %d versions, was %d", k, n, before[k])
			}
		}
	}
}

// TestDF99AuthorityImportRefusesWitness (pair-3 integration): an authority import, per object or in a
// batch, refuses DF100's restore witness fields instead of publishing without the check they ask for.
func TestDF99AuthorityImportRefusesWitness(t *testing.T) {
	dst := newAuthLab(t)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	dts := httptest.NewServer(NewServer(dst.s, creds, defaultRegion))
	defer dts.Close()
	dcfg := syncClientConfig{Endpoint: dts.URL, Bucket: "b", Key: "k", Creds: creds, Region: defaultRegion}
	// The witness is refused right after the header is read, before any closure byte: the header alone,
	// otherwise valid, is enough.
	for _, w := range []authImportRequest{
		{syncCommitRequest: syncCommitRequest{WitnessSnapshot: "snapshot-that-must-be-checked"}},
		{syncCommitRequest: syncCommitRequest{WitnessSession: "session-that-must-be-checked"}},
	} {
		w.Version, w.SHA256 = authXferVersion, df99SHA([]byte("k"))
		w.Protocol, w.CDC, w.Hash, w.Bucket, w.Key = zeros3SyncProtocolVersion, zeros3SyncCDCFormat, zeros3SyncHashAlgorithm, "b", "k"
		w.Chunks = []syncChunkDescriptor{{SHA256: df99SHA([]byte("k")), Length: 1}}
		header, err := json.Marshal(w)
		mustOK(t, err)
		body := append(binary.BigEndian.AppendUint32(nil, uint32(len(header))), header...)
		a := &authPrepared{body: body, total: int64(len(body)), header: int64(len(body)), digest: df99SHA(body)}
		p := replicationPlan{cfg: replicateConfig{Dest: dcfg}}
		if _, _, err := a.commit(p); err == nil || !strings.Contains(err.Error(), "status 400") || !strings.Contains(err.Error(), "witness") {
			t.Fatalf("per-object import with a witness: %v", err)
		}
		reply, err := postAuthorityImportBatch(dcfg, []*authPrepared{a})
		mustOK(t, err)
		if o := reply.Items[0]; o.Status != http.StatusBadRequest || o.Code != "InvalidArgument" || !strings.Contains(o.Message, "witness") {
			t.Fatalf("batched import with a witness: %+v", reply)
		}
	}
	if df88Versions(dst.s, "k") != 0 {
		t.Fatal("an import carrying a witness was published")
	}
}
