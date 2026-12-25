package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df186Policy parses a policy written as the scopes' JSON.
func df186Policy(t testing.TB, scopes string) BudgetPolicy {
	t.Helper()
	p, err := parseBudgetPolicy([]byte(`{"version":1,"scopes":[` + scopes + `]}`))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func df186Store(t *testing.T, scopes string, buckets ...string) (*Store, *Server, testSigner) {
	t.Helper()
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	for _, b := range buckets {
		mustOK(t, s.CreateBucket(b))
	}
	mustOK(t, s.attachBudgets(df186Policy(t, scopes)))
	srv, signer := newTestServerAndSignerFor(t, s)
	return s, srv, signer
}

// df186Want asserts one request's answer.
func df186Want(t *testing.T, srv *Server, signer testSigner, method, target string, body []byte, status int, code string) {
	t.Helper()
	st, got, read := df26Do(t, srv, signer, method, target, body)
	if st != status || got != code {
		t.Fatalf("%s %s (%d bytes): %d %s, want %d %s", method, target, len(body), st, got, status, code)
	}
	if code != "" && read != 0 {
		t.Fatalf("%s %s: refused after reading %d bytes", method, target, read)
	}
}

func df186Use(s *Store, name string) (used, held budgetVec) {
	b := s.budgets.Load()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, sc := range b.cur.scopes {
		if sc.Name == name {
			return sc.used, sc.held
		}
	}
	panic(name)
}

// df186Count is the oracle: the amounts of the keys that match, from the namespace alone, and the distinct chunk bytes
// of their manifests, snapshots' and parts' included.
func df186Count(t *testing.T, s *Store, match func(bucket, key string) bool) (v budgetVec) {
	t.Helper()
	seen := map[string]bool{}
	chunks := func(refs []chunkRef) {
		for _, c := range refs {
			if !seen[c.SHA256] {
				seen[c.SHA256] = true
				v[budUnique] += c.Length
			}
		}
	}
	root := func(uuid string, sha [32]byte) {
		m, err := s.readVerifiedManifest(uuid, sha)
		mustOK(t, err)
		chunks(m.Chunks)
	}
	objs, err := s.snapshotNamespace()
	mustOK(t, err)
	for _, o := range objs {
		if match(o.bucket, o.key) {
			v.add(budgetVec{budBytes: o.entry.size, budObjects: 1, budRetained: o.entry.size})
			root(o.entry.manifestUUID, o.entry.manifestSHA256)
		}
	}
	hist, err := s.snapshotHistory()
	mustOK(t, err)
	for _, o := range hist {
		if match(o.bucket, o.key) {
			v[budRetained] += o.entry.size
			root(o.entry.manifestUUID, o.entry.manifestSHA256)
		}
	}
	for _, up := range s.snapshotUploads() {
		if match(up.bucket, up.key) {
			v[budObjects]++
			for _, p := range up.parts {
				v.add(budgetVec{budBytes: p.size, budRetained: p.size, budStaged: p.size})
				chunks(p.chunks)
			}
		}
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	for _, d := range snaps {
		for _, e := range d.Entries {
			if match(d.SourceBucket, e.Key) {
				sha, err := decodeHexSHA256(e.ManifestSHA256)
				mustOK(t, err)
				root(e.ManifestUUID, sha)
			}
		}
	}
	return v
}

func df186Snap(s *Store, bucket string) (snapshotSummary, error) {
	return s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: bucket}, s.publishSnapshotData)
}

const df186Scopes = `{"name":"a","members":["one","two/x/"],"max_unique_bytes":"1TB"},{"name":"b","members":["two/x/deep"]},{"name":"rest","members":["*"]}`

func df186Match(name string) func(bucket, key string) bool {
	return func(bucket, key string) bool {
		scope := "rest"
		switch {
		case bucket == "one":
			scope = "a"
		case bucket == "two" && strings.HasPrefix(key, "x/deep"):
			scope = "b"
		case bucket == "two" && strings.HasPrefix(key, "x/"):
			scope = "a"
		}
		return scope == name
	}
}

func df186Agree(t *testing.T, s *Store, when string) {
	t.Helper()
	for _, name := range []string{"a", "b", "rest"} {
		measured := s.budgets.Load().status().Scopes[0].UniqueAt != nil // before the account is read: a scan may end now
		used, held := df186Use(s, name)
		want := df186Count(t, s, df186Match(name))
		if held != (budgetVec{}) {
			t.Fatalf("%s: %s still holds %v", when, name, held)
		}
		if measured && name == "a" && used[budUnique] < want[budUnique] {
			t.Fatalf("%s: %s: unique bound %d is below the truth %d", when, name, used[budUnique], want[budUnique])
		}
		used[budUnique], want[budUnique] = 0, 0
		if used != want {
			t.Fatalf("%s: %s: account %v, namespace %v", when, name, used, want)
		}
	}
}

func df186Measure(t *testing.T, s *Store) {
	t.Helper()
	b := s.budgets.Load()
	b.mu.Lock()
	done := b.measureLocked()
	b.mu.Unlock()
	<-done
	if e := b.status().MeasureError; e != "" {
		t.Fatal(e)
	}
}

// Whatever writers do, side by side, the accounts are what the namespace says: while they run a policy is attached anew,
// and after a reopen. The bound of unique bytes is never below the truth and is the truth after a scan.
func TestDF186AccountIsTheNamespace(t *testing.T) {
	defer func(d int) { budgetMeasureDuty = d }(budgetMeasureDuty)
	budgetMeasureDuty = 0
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	for _, b := range []string{"one", "two", "three"} {
		mustOK(t, s.CreateBucket(b))
	}
	// Half of what there is precedes the policy.
	work := func(s *Store, seed uint64, steps int) {
		srv, signer := newTestServerAndSignerFor(t, s)
		var wg sync.WaitGroup
		for w := range 4 {
			wg.Go(func() {
				rng := rand.New(rand.NewPCG(seed, uint64(w)))
				body := func() []byte { // few contents, so that much is shared
					n := []int{0, 100, 5000, 200 << 10}[rng.IntN(4)]
					return genRandomBytes(int64(rng.IntN(3)), n)
				}
				type upload struct{ target, id string }
				var ups []upload
				for i := range steps {
					target := "/" + []string{"one/k", "two/x/k", "two/x/deep/k", "two/y", "three/k"}[rng.IntN(5)] + fmt.Sprint(rng.IntN(4))
					bucket, key, _ := strings.Cut(target[1:], "/")
					switch op := rng.IntN(12); op {
					default:
						df26Do(t, srv, signer, "PUT", target, body())
					case 4, 5:
						df26Do(t, srv, signer, "DELETE", target, nil)
					case 6:
						if id, err := s.CreateMultipartUpload(bucket, key, "text/plain", nil); err == nil {
							ups = append(ups, upload{target, id})
						} else {
							t.Error(err)
						}
					case 7, 8:
						if len(ups) > 0 {
							u := ups[rng.IntN(len(ups))]
							df26Do(t, srv, signer, "PUT", fmt.Sprintf("%s?partNumber=%d&uploadId=%s", u.target, 1+rng.IntN(2), u.id), body())
						}
					case 9:
						if len(ups) > 0 {
							u := ups[0]
							ups = ups[1:]
							bucket, key, _ := strings.Cut(u.target[1:], "/")
							parts, err := s.ListParts(bucket, key, u.id)
							if err != nil {
								t.Error(err)
							}
							if len(parts) == 0 || rng.IntN(3) == 0 {
								if err := s.AbortMultipartUpload(bucket, key, u.id); err != nil {
									t.Error(err)
								}
								continue
							}
							text := "<CompleteMultipartUpload>" // only the last part, so that one may be left out
							p := parts[len(parts)-1]
							text += fmt.Sprintf("<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part></CompleteMultipartUpload>", p.partNumber, p.etag)
							if st, code, _ := df26Do(t, srv, signer, "POST", u.target+"?uploadId="+u.id, []byte(text)); st != 200 {
								t.Errorf("complete: %d %s", st, code)
							}
						}
					case 10:
						if cur, err := s.lookupObject(bucket, key); err == nil {
							req, raw, q := mustAuthTestRequest("PUT", target, []byte("tail"))
							req.Header.Set(appendOffsetHeader, fmt.Sprint(cur.size))
							signTestRequest(t, req, signer, raw, q, []byte("tail"), time.Now(), nil)
							srv.ServeHTTP(httptest.NewRecorder(), req) // another writer may be first
						}
					case 11:
						switch rng.IntN(4) {
						case 0:
							keep := 1
							res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: bucket, KeepLast: &keep})
							if err == nil {
								err = s.ApplyHistoryPrune(&res)
							}
							if err != nil {
								t.Error(err)
							}
						case 1:
							if rows, _, err := s.ListVersions(bucket, key); err == nil && len(rows) > 0 {
								s.RestoreObjectVersion(bucket, key, rows[0].versionID) // may be pruned meanwhile
							}
						case 2:
							s.CopyObject(CopyObjectRequest{SrcBucket: bucket, SrcKey: key, DstBucket: "one", DstKey: "copy", Directive: metadataDirectiveCopy})
						case 3:
							if _, err := df186Snap(s, bucket); err != nil {
								t.Error(err)
							}
						}
					}
					if w == 0 && i%20 == 19 && s.budgets.Load() != nil { // other scopes, then these again: summed under writers
						mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"all","members":["*"]}`)))
						mustOK(t, s.attachBudgets(df186Policy(t, df186Scopes)))
					}
				}
			})
		}
		wg.Wait()
	}
	work(s, 1, 60)
	mustOK(t, s.attachBudgets(df186Policy(t, df186Scopes)))
	df186Agree(t, s, "attached")
	df186Measure(t, s)
	work(s, 2, 60)
	df186Agree(t, s, "after writers")
	df186Measure(t, s)
	used, _ := df186Use(s, "a")
	if want := df186Count(t, s, df186Match("a")); used != want {
		t.Fatalf("measured: %v, want %v", used, want)
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.attachBudgets(df186Policy(t, df186Scopes)))
	df186Agree(t, s, "reopened")
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res.Issues)
	}
}

// What is committed while the namespace is summed, or scanned for unique bytes, is not lost.
func TestDF186CommitsMeanwhile(t *testing.T) {
	for _, point := range []string{hookBudgetAttach, hookBudgetMeasured} {
		t.Run(point, func(t *testing.T) {
			s, srv, signer := df186Store(t, df186Scopes, "one", "two", "three")
			df186Measure(t, s)
			df186Want(t, srv, signer, "PUT", "/one/gone", genRandomBytes(1, 3000), 200, "")
			df186Want(t, srv, signer, "PUT", "/one/kept", genRandomBytes(2, 5000), 200, "")
			var once sync.Once
			testHook = func(p string) {
				if p == point {
					once.Do(func() {
						for i, body := range [][]byte{genRandomBytes(3, 7000), genRandomBytes(4, 300000)} {
							df186Want(t, srv, signer, "PUT", fmt.Sprintf("/one/new%d", i), body, 200, "")
						}
						df186Want(t, srv, signer, "DELETE", "/one/gone", nil, 204, "")
						df186Want(t, srv, signer, "PUT", "/two/x/deep/k", genRandomBytes(5, 100), 200, "")
					})
				}
			}
			defer func() { testHook = nil }()
			if point == hookBudgetAttach {
				mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"all","members":["*"]}`)))
				used, _ := df186Use(s, "all")
				want := df186Count(t, s, func(string, string) bool { return true })
				if used[budUnique], want[budUnique] = 0, 0; used != want {
					t.Fatalf("used %v, want %v", used, want)
				}
				return
			}
			df186Measure(t, s)
			df186Agree(t, s, "after the scan")
		})
	}
}

// Each limit admits up to its last byte and refuses the next with 403, before the body is read. What does not grow the
// scope is always admitted, deleting and pruning give room back, and what is stored stays as it was.
func TestDF186Limits(t *testing.T) {
	s, srv, signer := df186Store(t, `{"name":"team","members":["b"],"max_bytes":1000,"max_objects":3,"max_retained_bytes":2500,"max_staged_bytes":600}`, "b", "free")
	do := func(method, target string, n, status int, code string) {
		t.Helper()
		var body []byte
		if n >= 0 {
			body = genRandomBytes(int64(n), n)
		}
		df186Want(t, srv, signer, method, target, body, status, code)
	}
	const full = "QuotaExceeded"
	do("PUT", "/b/a", 600, 200, "")
	do("PUT", "/b/b", 401, 403, full)
	do("PUT", "/b/b", 400, 200, "") // exactly full
	do("PUT", "/free/x", 5000, 200, "")
	do("PUT", "/b/c", 1, 403, full)
	do("PUT", "/b/c", 0, 200, "") // an empty third object
	do("PUT", "/b/d", 0, 403, full)
	do("PUT", "/b/a", 601, 403, full)
	do("PUT", "/b/a", 600, 200, "") // replaces as much
	do("PUT", "/b/a", 500, 200, "") // retained: 600 600 500 400
	do("DELETE", "/b/a", -1, 204, "")
	do("DELETE", "/b/b", -1, 204, "")
	do("PUT", "/b/a", 401, 403, full) // retained_bytes now: 2100 of 2500
	do("PUT", "/b/a", 400, 200, "")
	do("PUT", "/b/a", 1, 403, full)
	keep := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	do("PUT", "/b/a", 401, 200, "")

	id, err := s.CreateMultipartUpload("b", "m", "text/plain", nil) // the third object, with c
	mustOK(t, err)
	if _, err := s.CreateMultipartUpload("b", "n", "text/plain", nil); err == nil || !strings.Contains(err.Error(), "max_objects") {
		t.Fatalf("a fourth object by upload: %v", err)
	}
	part := func(n int) string { return fmt.Sprintf("/b/m?partNumber=%d&uploadId=%s", n, id) }
	do("PUT", part(1), 599, 200, "") // 401 + 599: full
	do("PUT", part(2), 1, 403, full)
	do("PUT", part(1), 599, 200, "") // the same part again
	do("DELETE", "/b/a", -1, 204, "")
	do("PUT", part(2), 2, 403, full) // staged
	do("PUT", part(2), 1, 200, "")
	do("PUT", "/b/a", 400, 200, "") // all full but retained
	// Everything is full and then lowered below the use: the upload still completes, and deletes work.
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"team","members":["b"],"max_bytes":10,"max_objects":0,"max_retained_bytes":10,"max_staged_bytes":0}`)))
	parts, err := s.ListParts("b", "m", id)
	mustOK(t, err)
	text := "<CompleteMultipartUpload>"
	for _, p := range parts[:1] { // the other part is left out, and its room is free again
		text += fmt.Sprintf("<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", p.partNumber, p.etag)
	}
	df186Want(t, srv, signer, "POST", "/b/m?uploadId="+id, []byte(text+"</CompleteMultipartUpload>"), 200, "")
	do("PUT", "/b/a", 0, 200, "") // smaller
	do("DELETE", "/b/a", -1, 204, "")
	do("PUT", "/b/a", 0, 403, full)
	got, err := io.ReadAll(df186Get(t, srv, signer, "/b/m"))
	if want := genRandomBytes(599, 599); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the completed object differs: %v", err)
	}
	used, held := df186Use(s, "team")
	want := df186Count(t, s, func(b, _ string) bool { return b == "b" })
	want[budUnique], used[budUnique] = 0, 0
	if used != want || held != (budgetVec{}) {
		t.Fatalf("used %v held %v, want %v", used, held, want)
	}
	if st := s.budgets.Load().status(); len(st.Scopes[0].Over) != 3 || st.Scopes[0].Refused["max_objects"] != 3 || st.Scopes[0].Refused["max_staged_bytes"] != 1 {
		t.Fatalf("status %+v", st)
	}
}

func df186Get(t *testing.T, srv *Server, signer testSigner, target string) io.Reader {
	t.Helper()
	req, raw, q := mustAuthTestRequest("GET", target, nil)
	signTestRequest(t, req, signer, raw, q, nil, time.Now(), nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("GET %s: %d", target, rec.Code)
	}
	return rec.Body
}

// df186Body is a request body that stops half way until it is told to go on, or fails.
type df186Body struct {
	r    io.Reader
	at   chan struct{} // closed when the first half was read
	goOn chan error
	n    int
	once sync.Once
}

func (b *df186Body) Read(p []byte) (int, error) {
	if b.n > 0 {
		n, err := b.r.Read(p[:min(len(p), b.n)])
		b.n -= n
		return n, err
	}
	var err error
	b.once.Do(func() { close(b.at); err = <-b.goOn })
	if err != nil {
		return 0, err
	}
	return b.r.Read(p)
}

func df186Start(t *testing.T, srv *Server, signer testSigner, target string, body []byte, length int64) (*df186Body, chan int) {
	req, raw, q := mustAuthTestRequest("PUT", target, body)
	signTestRequest(t, req, signer, raw, q, body, time.Now(), nil)
	b := &df186Body{r: bytes.NewReader(body), at: make(chan struct{}), goOn: make(chan error, 1), n: len(body) / 2}
	req.Body, req.ContentLength = io.NopCloser(b), length
	done := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		done <- rec.Code
	}()
	return b, done
}

// An upload in progress holds its size. Another that fits only without it is told to retry, one that never fits is
// refused. A failed upload gives everything back, an admitted one is not refused at its commit even if the limit
// was lowered meanwhile, and a policy with other scopes takes the reservation over.
func TestDF186Reservations(t *testing.T) {
	s, srv, signer := df186Store(t, `{"name":"team","members":["b"],"max_bytes":100000}`, "b")
	big := genRandomBytes(1, 60000)
	up, done := df186Start(t, srv, signer, "/b/big", big, int64(len(big)))
	<-up.at
	df186Want(t, srv, signer, "PUT", "/b/x", big, 503, "SlowDown")
	df186Want(t, srv, signer, "PUT", "/b/x", genRandomBytes(2, 100001), 403, "QuotaExceeded")
	df186Want(t, srv, signer, "PUT", "/b/small", big[:40000], 200, "")
	df186Want(t, srv, signer, "PUT", "/b/copyless", big[:1], 503, "SlowDown")
	if _, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "small", DstBucket: "b", DstKey: "c", Directive: metadataDirectiveCopy}); err == nil || !strings.Contains(err.Error(), "reserved by uploads") {
		t.Fatalf("a copy into reserved room: %v", err)
	}
	up.goOn <- errors.New("connection lost")
	if st := <-done; st != 400 {
		t.Fatalf("broken upload: %d", st)
	}
	if used, held := df186Use(s, "team"); held != (budgetVec{}) || used[budBytes] != 40000 || used[budObjects] != 1 {
		t.Fatalf("after a broken upload: used %v held %v", used, held)
	}
	up, done = df186Start(t, srv, signer, "/b/big", big, int64(len(big)))
	<-up.at
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"team","members":["b"],"max_bytes":5}`)))
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"other","members":["b"],"max_bytes":5}`)))
	if _, held := df186Use(s, "other"); held[budBytes] != 60000 {
		t.Fatalf("the new scope holds %v", held)
	}
	up.goOn <- nil
	if st := <-done; st != 200 {
		t.Fatalf("admitted upload: %d", st)
	}
	if used, held := df186Use(s, "other"); held != (budgetVec{}) || used[budBytes] != 100000 {
		t.Fatalf("used %v held %v", used, held)
	}
}

// A body of unknown size reserves as it comes: it may use the last byte, and one byte more ends it with nothing stored.
func TestDF186UnknownSize(t *testing.T) {
	s, srv, signer := df186Store(t, `{"name":"team","members":["b"],"max_bytes":3000000,"max_retained_bytes":6000000}`, "b")
	put := func(n int) int {
		up, done := df186Start(t, srv, signer, "/b/k", genRandomBytes(int64(n), n), -1)
		up.goOn <- nil
		return <-done
	}
	if st := put(3000001); st != 403 {
		t.Fatalf("one byte too many: %d", st)
	}
	if used, held := df186Use(s, "team"); used != (budgetVec{}) || held != (budgetVec{}) {
		t.Fatalf("used %v held %v", used, held)
	}
	up, done := df186Start(t, srv, signer, "/b/k", genRandomBytes(1, 24<<20), -1)
	if st := <-done; st != 403 { // before its first half is read
		t.Fatalf("far too much: %d", st)
	}
	select {
	case <-up.at:
		t.Fatal("a body was read far beyond the limit")
	default:
	}
	if st := put(3000000); st != 200 {
		t.Fatalf("exactly full: %d", st)
	}
	if st := put(2999999); st != 200 { // in its own place
		t.Fatalf("replacement: %d", st)
	}
	if st := put(10); st != 403 {
		t.Fatalf("retained bytes: %d", st)
	}
	if used, held := df186Use(s, "team"); used[budBytes] != 2999999 || used[budRetained] != 5999999 || held != (budgetVec{}) {
		t.Fatalf("used %v held %v", used, held)
	}
}

// Many clients compete for the last room: usage and reservations never pass the limit, nobody who was admitted is
// refused later, and clients that retry on 503 fill the scope exactly.
func TestDF186Contention(t *testing.T) {
	const size, room = 3000, 40
	s, srv, signer := df186Store(t, fmt.Sprintf(`{"name":"team","members":["b"],"max_bytes":%d,"max_uploads":3}`, size*room+size-1), "b", "free")
	var stop atomic.Bool
	var over atomic.Int64
	var watch sync.WaitGroup
	watch.Go(func() {
		for !stop.Load() {
			if used, held := df186Use(s, "team"); used[budBytes]+held[budBytes] > size*room+size-1 {
				over.Add(1)
			}
		}
	})
	var ok, refused atomic.Int64
	var wg sync.WaitGroup
	for w := range 12 {
		wg.Go(func() {
			for i := range 6 {
				for {
					st, code, read := df26Do(t, srv, signer, "PUT", fmt.Sprintf("/b/%d-%d", w, i), genRandomBytes(int64(w*100+i), size))
					if code == "SlowDown" {
						if read != 0 {
							t.Error("admitted, then told to retry")
						}
						continue
					}
					if st == 200 {
						ok.Add(1)
					} else if code == "QuotaExceeded" && read == 0 {
						refused.Add(1)
					} else {
						t.Errorf("%d %s, %d bytes read", st, code, read)
					}
					break
				}
				df186Want(t, srv, signer, "PUT", fmt.Sprintf("/free/%d", w), []byte("x"), 200, "")
			}
		})
	}
	wg.Wait()
	stop.Store(true)
	watch.Wait()
	if ok.Load() != room || refused.Load() != 72-room || over.Load() != 0 {
		t.Fatalf("%d stored, %d refused, over the limit %d times", ok.Load(), refused.Load(), over.Load())
	}
}

// A commit whose journal write fails charges nothing and gives its reservation back.
func TestDF186FailedCommit(t *testing.T) {
	splitJournalWriter(t)
	s, srv, signer := df186Store(t, `{"name":"team","members":["b"],"max_bytes":1000}`, "b")
	df186Want(t, srv, signer, "PUT", "/b/a", []byte("four"), 200, "")
	before, _ := df186Use(s, "team")
	testJournalFault = func(point string, n int) (int, error) {
		if point == faultJournalWrite {
			return 0, errors.New("injected")
		}
		return n, nil
	}
	defer func() { testJournalFault = nil }()
	for _, r := range [][2]string{{"PUT", "/b/b"}, {"PUT", "/b/a"}, {"DELETE", "/b/a"}} {
		if st, _, _ := df26Do(t, srv, signer, r[0], r[1], []byte("body")); st != 500 {
			t.Fatalf("%v: %d", r, st)
		}
	}
	if used, held := df186Use(s, "team"); used != before || held != (budgetVec{}) {
		t.Fatalf("used %v held %v, before %v", used, held, before)
	}
}

// Unique bytes: copies of what the scope has cost nothing in the end, though the bound counts them until a scan. A scope
// that is truly full is refused for good, without scans, until something leaves it. Another scope's content does not matter.
func TestDF186UniqueBytes(t *testing.T) {
	defer func(d int) { budgetMeasureDuty = d }(budgetMeasureDuty)
	budgetMeasureDuty = 0
	s, srv, signer := df186Store(t, `{"name":"team","members":["b"],"max_unique_bytes":1000000}`, "b", "free")
	body := genRandomBytes(1, 400000)
	df186Want(t, srv, signer, "PUT", "/free/same", body, 200, "")
	for i := range 20 { // 8 MB of clients' bytes in 1 MB
		df186Want(t, srv, signer, "PUT", fmt.Sprintf("/b/%d", i), body, 200, "")
	}
	b := s.budgets.Load()
	if n := b.status().Measurements; n < 2 || n > 21 {
		t.Fatalf("%d scans", n)
	}
	df186Want(t, srv, signer, "PUT", "/b/new", genRandomBytes(2, 600001), 403, "QuotaExceeded")
	df186Want(t, srv, signer, "PUT", "/b/new", genRandomBytes(2, 600000), 200, "")
	df186Want(t, srv, signer, "PUT", "/b/new2", []byte("x"), 403, "QuotaExceeded")
	df186Measure(t, s)
	n := b.status().Measurements
	for range 5 {
		df186Want(t, srv, signer, "PUT", "/b/new2", body, 403, "QuotaExceeded")
	}
	if m := b.status().Measurements; m != n {
		t.Fatalf("%d scans for hopeless requests", m-n)
	}
	// Deleted, it is still retained; pruned, it is gone; but a snapshot keeps it.
	snap, err := df186Snap(s, "b")
	mustOK(t, err)
	df186Want(t, srv, signer, "DELETE", "/b/new", nil, 204, "")
	df186Want(t, srv, signer, "PUT", "/b/new2", body, 403, "QuotaExceeded")
	keep := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	df186Want(t, srv, signer, "PUT", "/b/new2", body, 403, "QuotaExceeded")
	mustOK(t, s.deleteSnapshot(snap.SnapshotID))
	df186Want(t, srv, signer, "PUT", "/b/new2", genRandomBytes(3, 600000), 200, "")
	df186Measure(t, s)
	used, _ := df186Use(s, "team")
	if want := df186Count(t, s, func(b, _ string) bool { return b == "b" }); used != want || used[budUnique] != 1000000 {
		t.Fatalf("used %v, want %v", used, want)
	}
	// A full scope completes an upload, though its object counts anew until a scan.
	df186Want(t, srv, signer, "DELETE", "/b/new2", nil, 204, "")
	res, err = s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	id, err := s.CreateMultipartUpload("b", "m", "", nil)
	mustOK(t, err)
	df186Want(t, srv, signer, "PUT", "/b/m?partNumber=1&uploadId="+id, genRandomBytes(4, 600000), 200, "")
	parts, err := s.ListParts("b", "m", id)
	mustOK(t, err)
	df186Want(t, srv, signer, "POST", "/b/m?uploadId="+id, []byte("<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+parts[0].etag+"</ETag></Part></CompleteMultipartUpload>"), 200, "")
	df186Measure(t, s)
	// While a scan is not due, a request that needs one is told to retry.
	budgetMeasureDuty = 1 << 30
	df186Want(t, srv, signer, "DELETE", "/b/m", nil, 204, "")
	res, err = s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	df186Want(t, srv, signer, "PUT", "/b/new2", []byte("x"), 503, "SlowDown")
}

// A free upload slot goes to the scope that holds the fewest for its weight; caps and reservations hold; a waiter that
// gives up holds nothing; and no slot is lost.
func TestDF186SlotShares(t *testing.T) {
	g := &slotGate{n: 4, wait: time.Hour}
	mustOK(t, g.setPolicy(newBudgetTable(df186Policy(t, `{"name":"heavy","members":["h"],"weight":3},{"name":"capped","members":["c"],"max_uploads":1},{"name":"kept","members":["k"],"reserved_uploads":1}`))))
	if err := g.setPolicy(newBudgetTable(df186Policy(t, `{"name":"x","members":["x"],"reserved_uploads":4}`))); !errors.Is(err, errBudgetPolicy) {
		t.Fatalf("all slots reserved: %v", err)
	}
	take := func(owner string) func() {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()
		rel, err := g.acquireFor(ctx, owner)
		if err != nil {
			return nil
		}
		return rel
	}
	type grant struct {
		owner string
		rel   func()
	}
	got := make(chan grant, 16)
	queue := func(owner string) {
		n := g.waits.Load()
		go func() {
			rel, err := g.acquireFor(t.Context(), owner)
			if err != nil {
				t.Error(err)
			}
			got <- grant{owner, rel}
		}()
		for g.waits.Load() == n {
			time.Sleep(time.Millisecond)
		}
	}
	heavy, capped, kept := slotScope("heavy"), slotScope("capped"), slotScope("kept")
	c1 := take(capped)
	if c1 == nil || take(capped) != nil {
		t.Fatal("a cap of one")
	}
	b1, b2 := take("bulk"), take("bulk")
	if b1 == nil || b2 == nil || take("bulk") != nil || take("other") != nil {
		t.Fatal("three slots, the fourth is reserved")
	}
	k1 := take(kept)
	if k1 == nil || take(kept) != nil {
		t.Fatal("the reserved slot")
	}
	for _, o := range []string{"bulk", "bulk", capped, heavy, heavy, "other"} {
		queue(o)
	}
	k1() // reserved again: nobody else may have it
	if k1 = take(kept); k1 == nil {
		t.Fatal("the reserved slot was given away")
	}
	next := func(rel func(), want string) func() {
		t.Helper()
		rel()
		x := <-got
		if x.owner != want {
			t.Fatalf("the slot went to %q, want %q", x.owner, want)
		}
		return x.rel
	}
	h1 := next(b1, heavy) // it holds none, as others, and is the oldest of them that may have one
	b2 = next(b2, "bulk") // now this holds none, and is older
	c1 = next(c1, capped)
	o1 := next(c1, "other")
	h2 := next(o1, heavy) // a third of a share, against bulk's one, though bulk is older
	b2 = next(b2, "bulk")
	for _, rel := range []func(){h1, h2, b2, k1, k1} {
		rel()
	}
	for range 200 { // granted and cancelled at once
		mustOK(t, g.setPolicy(newBudgetTable(df186Policy(t, `{"name":"capped","members":["c"],"max_uploads":1}`))))
		rel := take(capped)
		ctx, cancel := context.WithCancel(t.Context())
		n, done := g.waits.Load(), make(chan struct{})
		go func() {
			defer close(done)
			if rel, err := g.acquireFor(ctx, capped); err == nil {
				rel()
			}
		}()
		for g.waits.Load() == n {
			time.Sleep(time.Microsecond)
		}
		g.mu.Lock() // so that the waiter finds both
		cancel()
		g.held[capped]--
		g.active--
		g.dispatch()
		g.held[capped]++
		g.active++
		g.mu.Unlock()
		rel()
		<-done
	}
	if g.active != 0 || len(g.held) != 0 || len(g.queue) != 0 {
		t.Fatalf("at the end: %d active, held %v, queued %v", g.active, g.held, g.queue)
	}
}

// The policy file: a mistake is an error and never no limit; a changed file is put in force; a bad one changes nothing
// and says so; lifting a limit admits what was refused.
func TestDF186PolicyFile(t *testing.T) {
	for _, bad := range []string{`{}`, `{"version":2}`, `{"version":1,"scopes":[{"name":"a","members":["b"],"max_byte":1}]}`, `{"version":1} {}`,
		`{"version":1,"scopes":[{"name":"a","members":[]}]}`, `{"version":1,"scopes":[{"name":"","members":["b"]}]}`,
		`{"version":1,"scopes":[{"name":"a","members":["b"]},{"name":"a","members":["c"]}]}`, `{"version":1,"scopes":[{"name":"a","members":["b"]},{"name":"c","members":["b/"]}]}`,
		`{"version":1,"scopes":[{"name":"a","members":["b*"]}]}`, `{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":-1}]}`,
		`{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":"10 parsecs"}]}`, `{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":1.5}]}`,
		`{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":"9e9PiB"}]}`, `{"version":1,"scopes":[{"name":"a","members":["b"],"max_uploads":1,"reserved_uploads":2}]}`} {
		if _, err := parseBudgetPolicy([]byte(bad)); !errors.Is(err, errBudgetPolicy) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	p := df186Policy(t, `{"name":"a","members":["b"],"max_bytes":"1.5KiB","max_objects":7,"max_unique_bytes":"2 GB"}`)
	if v := p.Scopes[0].limits(); v != (budgetVec{1536, 7, -1, -1, 2e9}) {
		t.Fatalf("limits %v", v)
	}

	defer func(d time.Duration) { budgetFilePoll = d }(budgetFilePoll)
	budgetFilePoll = 0
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	srv, signer := newTestServerAndSignerFor(t, s)
	get := func() (int, BudgetStatus) {
		req, raw, q := mustAuthTestRequest("GET", zeros3BudgetsPath, nil)
		signTestRequest(t, req, signer, raw, q, nil, time.Now(), nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var st BudgetStatus
		mustOK(t, json.Unmarshal(rec.Body.Bytes(), &st))
		return rec.Code, st
	}
	if code, _ := get(); code != 404 {
		t.Fatalf("without budgets: %d", code)
	}
	path := filepath.Join(t.TempDir(), "budgets.json")
	write := func(text string) {
		mustOK(t, os.WriteFile(path+".new", []byte(text), 0o600))
		mustOK(t, os.Rename(path+".new", path))
	}
	if err := s.loadBudgets(path); err == nil {
		t.Fatal("a missing file is no policy")
	}
	write(`{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":10}]}`)
	mustOK(t, s.loadBudgets(path))
	df186Want(t, srv, signer, "PUT", "/b/k", make([]byte, 11), 403, "QuotaExceeded")
	write(`{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":20,}]}`)
	if code, st := get(); code != 200 || st.Error == "" || *st.Scopes[0].MaxBytes != 10 || st.Scopes[0].Refused["max_bytes"] != 1 {
		t.Fatalf("a broken file: %d %+v", code, st)
	}
	write(`{"version":1,"scopes":[{"name":"a","members":["b"],"max_bytes":20}]}`)
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) { // by the uploads alone
		if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/k", make([]byte, 11)); st == 200 {
			break
		} else if time.Now().After(end) {
			t.Fatal("the new file was not put in force")
		}
	}
	mustOK(t, os.Remove(path))
	if _, st := get(); st.Error == "" || st.Scopes[0].Used.Bytes != 11 {
		t.Fatalf("a missing file: %+v", st)
	}
	write(`{"version":1,"scopes":[{"name":"z","members":["*"]}]}`)
	if _, st := get(); st.Error != "" || st.Scopes[0].Name != "z" || st.Scopes[0].Used.Bytes != 11 || st.Scopes[0].Used.UniqueBytes != nil {
		t.Fatalf("other scopes: %+v", st)
	}
}

// Native writers meet the same limits with the same codes: sync, compose, native append.
func TestDF186NativeWriters(t *testing.T) {
	s, srv, _ := df186Store(t, `{"name":"team","members":["b"],"max_bytes":100000}`, "b", "free")
	ts := httptest.NewServer(srv)
	defer ts.Close()
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	path := filepath.Join(t.TempDir(), "f")
	data := genRandomBytes(7, 90000)
	mustOK(t, os.WriteFile(path, data, 0o600))
	sync := func(key string) error {
		_, err := syncFile(syncClientConfig{LocalPath: path, Endpoint: ts.URL, Bucket: "b", Key: key, Creds: creds, Region: "us-east-1"})
		return err
	}
	mustOK(t, sync("one"))
	if err := sync("two"); err == nil || !strings.Contains(err.Error(), "max_bytes") {
		t.Fatalf("sync over the limit: %v", err)
	}
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
	post := func(method, path string, body []byte, h map[string]string) (int, string) {
		resp, got, err := cfg.signAndDo(t.Context(), method, path, body, h)
		mustOK(t, err)
		return resp.StatusCode, string(got)
	}
	compose := func(dst string) (int, string) {
		return post("POST", zeros3ComposePath, []byte(`{"compose_version":1,"bucket":"`+dst+`","key":"c","sources":[{"bucket":"b","key":"one"}]}`), nil)
	}
	if st, got := compose("b"); st != 403 || !strings.Contains(got, "QuotaExceeded") {
		t.Fatalf("compose: %d %s", st, got)
	}
	if st, got := compose("free"); st != 200 {
		t.Fatalf("compose elsewhere: %d %s", st, got)
	}
	add := func(n int) (int, string) {
		cur, err := s.lookupObject("b", "one")
		mustOK(t, err)
		return post("PUT", "/b/one", make([]byte, n), map[string]string{appendOffsetHeader: fmt.Sprint(cur.size)})
	}
	if st, got := add(10001); st != 403 || !strings.Contains(got, "QuotaExceeded") {
		t.Fatalf("append over the limit: %d %s", st, got)
	}
	if st, got := add(10000); st != 200 {
		t.Fatalf("append: %d %s", st, got)
	}
	used, held := df186Use(s, "team")
	if used[budBytes] != 100000 || used[budRetained] != 100000 || held != (budgetVec{}) {
		t.Fatalf("used %v held %v", used, held)
	}
	resp, err := http.Get(ts.URL + zeros3BudgetsPath)
	mustOK(t, err)
	if resp.Body.Close(); resp.StatusCode != 403 {
		t.Fatalf("an unsigned status request: %d", resp.StatusCode)
	}
}

// Maintenance collects beside scans for unique bytes and writers at their limit: scans do not fail, nothing live is lost,
// and what maintenance removes was never charged.
func TestDF186Maintenance(t *testing.T) {
	defer func(d int) { budgetMeasureDuty = d }(budgetMeasureDuty)
	budgetMeasureDuty = 1
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	opt := defaultMaintOptions()
	mustOK(t, s.startMaintenanceWith(opt, 20*time.Millisecond, 0, nil))
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"team","members":["b"],"max_unique_bytes":3000000}`)))
	srv, signer := newTestServerAndSignerFor(t, s)
	want := map[string][32]byte{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for w := range 3 {
		wg.Go(func() {
			for i := range 25 {
				key, body := fmt.Sprintf("/b/%d-%d", w, i%3), genRandomBytes(int64(w*1000+i), 200000)
				for {
					st, code, _ := df26Do(t, srv, signer, "PUT", key, body)
					if st == 200 {
						mu.Lock()
						want[key] = sha256.Sum256(body)
						mu.Unlock()
						break
					}
					if code != "SlowDown" && code != "QuotaExceeded" { // the versions that are not pruned yet
						t.Errorf("%d %s", st, code)
						return
					}
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
	wg.Wait()
	st := s.budgets.Load().status()
	if st.MeasureError != "" || st.Measurements == 0 {
		t.Fatalf("%+v", st)
	}
	for key, sum := range maps.All(want) {
		if got, err := io.ReadAll(df186Get(t, srv, signer, key)); err != nil || sha256.Sum256(got) != sum {
			t.Fatalf("%s differs: %v", key, err)
		}
	}
}

// A version that is retired between a pass's prune and its mark is pruned by the next pass, though nothing is written any
// more: a scope at its limit writes nothing until then.
func TestDF186PruneBesideFullScope(t *testing.T) {
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"team","members":["b"],"max_retained_bytes":10}`)))
	srv, signer := newTestServerAndSignerFor(t, s)
	df186Want(t, srv, signer, "PUT", "/b/k", []byte("12345"), 200, "")
	var once sync.Once
	full := make(chan struct{})
	testHook = func(p string) {
		if p == hookMaintPruned {
			once.Do(func() {
				df186Want(t, srv, signer, "PUT", "/b/k", []byte("67890"), 200, "")
				close(full)
			})
		}
	}
	defer func() { s.stopMaintenance(); testHook = nil }()
	mustOK(t, s.startMaintenanceWith(defaultMaintOptions(), 10*time.Millisecond, 0, nil))
	<-full
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if st, _, _ := df26Do(t, srv, signer, "PUT", "/b/k", []byte("abcde")); st == 200 {
			return
		} else if time.Now().After(end) {
			t.Fatal("the scope stays full")
		}
	}
}
