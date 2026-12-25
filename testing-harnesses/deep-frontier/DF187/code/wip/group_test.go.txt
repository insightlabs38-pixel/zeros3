package main

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df187Versions is every retained version of a bucket: its row, and the SHA-256 the manifest gives its bytes after they were read.
func df187Versions(t *testing.T, s *Store, bucket string) (out []string) {
	t.Helper()
	h, err := s.snapshotHistory()
	mustOK(t, err)
	for _, x := range h {
		if x.bucket != bucket {
			continue
		}
		man, err := s.readVerifiedManifest(x.entry.manifestUUID, x.entry.manifestSHA256)
		mustOK(t, err)
		b := []byte{}
		if man.TotalLength > 0 {
			b, err = s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			mustOK(t, err)
		}
		if int64(len(b)) != x.entry.size {
			t.Fatalf("%s: %d bytes of %d", x.key, len(b), x.entry.size)
		}
		out = append(out, x.key+" "+df187Row(x.entry)+" "+df187MD5(string(b)))
	}
	slices.Sort(out)
	return out
}

func df187Scope(s *Store, name string) BudgetScopeStatus {
	st := s.budgets.Load().status()
	return st.Scopes[slices.IndexFunc(st.Scopes, func(x BudgetScopeStatus) bool { return x.Name == name })]
}

// TestDF187GroupLifecycle takes an owner (DF184) through its life beside a neighbour that shares content with it: its budget
// (DF186) follows its buckets; the plan of its scopes, its budget and its accounting (DF185) agree; its archive has every
// version as of the checkpoint although clients write on; another store gives it all back, after a cut, and accounts for
// it as the first did; and the first store lets it go only once an archive has it as it is.
func TestDF187GroupLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(filepath.Join(dir, "s"))
	mustOK(t, err)
	mustOK(t, s.attachBudgets(df186Policy(t, `{"name":"alpha","members":["owner:alpha"],"max_unique_bytes":"100MB","max_objects":200},{"name":"rest","members":["*"]}`)))
	rng := rand.New(rand.NewPCG(187, 4))
	shared := df150Bytes(rng, 300_000)
	_, roots := df184Owner(t, s, rng, "alpha", shared)
	_, others := df184Owner(t, s, rng, "beta", shared)
	docs, small := "alpha-docs", "alpha.small"
	put := func(b, k, body string) {
		t.Helper()
		_, err := s.PutObject(b, k, []byte(body), "", nil)
		mustOK(t, err)
	}
	for i := range 12 {
		put(docs, "a/03", strings.Repeat("a version ", 2000+i))
	}
	mustOK(t, s.DeleteObject(docs, "a/04"))
	put(docs, "a/05", "new")
	mustOK(t, s.DeleteObject(docs, "a/05"))
	put(docs, "a/05", "newer")
	put(small, "k", "second")

	// The budget has the owner's buckets, also one that the owner makes now.
	srv, signer := newTestServerAndSignerFor(t, s)
	own := zeros3OwnerPrefix + "alpha/"
	if x := df187Scope(s, "alpha"); !slices.Equal(x.Buckets, []string{docs, small}) || x.Used.Objects != 71 {
		t.Fatalf("%+v", x)
	}
	df186Want(t, srv, signer, "PUT", own+"alpha-new", nil, 200, "")
	for i := range 129 {
		df186Want(t, srv, signer, "PUT", own+"alpha-new/"+string(rune('a'+i%26))+strings.Repeat("x", i), []byte("o"), 200, "")
	}
	df186Want(t, srv, signer, "PUT", own+"alpha-new/more", []byte("o"), 403, "QuotaExceeded")
	df186Want(t, srv, signer, "PUT", "/beta-docs/more", []byte("o"), 200, "")
	for i := range 128 {
		df186Want(t, srv, signer, "DELETE", own+"alpha-new/"+string(rune('a'+i%26))+strings.Repeat("x", i), nil, 204, "")
	}
	df184Do(t, s, OwnerRequest{Op: "release", Owner: "alpha", Roots: []string{"bucket:" + small}})
	if x := df187Scope(s, "alpha"); slices.Contains(x.Buckets, small) {
		t.Fatalf("a released bucket still counts: %+v", x)
	}
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "alpha", Roots: []string{"bucket:" + small}})
	roots = append(roots, "bucket:alpha-new")

	// A scan that the last change of the scopes overtook is followed by another without a request.
	for i := 0; df187Scope(s, "alpha").Used.UniqueBytes == nil; i++ {
		if time.Sleep(10 * time.Millisecond); i == 500 {
			t.Fatal("the budget is not measured")
		}
	}

	// Three ways to the content of the buckets: plans, the budget's scan, and accounting asked by bucket. Accounting counts manifests too.
	df186Measure(t, s)
	plan := func(s *Store, scope string) ArchiveStats {
		t.Helper()
		roots, err := s.archiveSelect(false, nil, []string{scope})
		mustOK(t, err)
		st, err := writeArchive(s, nil, roots, nil, archiveOptions{plan: true})
		mustOK(t, err)
		return st
	}
	var content int64
	for _, b := range []string{docs, small, "alpha-new"} {
		content += plan(s, "s3://"+b).ContentBytes // they share nothing among themselves
	}
	if x := df187Scope(s, "alpha"); x.Used.UniqueBytes == nil || *x.Used.UniqueBytes != content {
		t.Fatalf("the plans have %d bytes, the budget %+v", content, x.Used)
	}
	owner, err := s.recordedOwner()
	mustOK(t, err)
	use, err := s.Usage(UsageOptions{Owner: owner})
	mustOK(t, err)
	mine := *df185Owner(t, use, "owner:alpha")
	h, err := s.snapshotHistory()
	mustOK(t, err)
	if mine.Total.Referenced.Unique < content+50_000 || mine.Total.Exclusive.Unique > mine.Total.Referenced.Unique-300_000 || len(h) < 100 {
		t.Fatalf("accounting: %+v, content %d", mine.Total, content)
	}

	// Below the owner's path only its own scopes leave the store.
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Creds: srv.creds, Region: defaultRegion, HTTPClient: ts.Client()}
	if _, err := fetchArchivePlan(cfg, url.Values{"scope": {"s3://beta-docs"}}); err != nil {
		t.Fatal(err)
	}
	cfg.Endpoint += strings.TrimSuffix(own, "/")
	if st, err := fetchArchivePlan(cfg, url.Values{"scope": {"s3://" + docs}}); err != nil || st.ContentBytes == 0 {
		t.Fatalf("%+v: %v", st, err)
	}
	for _, q := range []url.Values{{"scope": {"s3://beta-docs"}}, {"scope": {"s3://" + docs, "s3://beta-docs/a"}}, {"history": {strings.TrimPrefix(others[4], "snapshot:")}}} {
		if _, err := fetchArchivePlan(cfg, q); err == nil || !strings.Contains(err.Error(), "404") {
			t.Fatalf("%v: %v", q, err)
		}
	}

	// The archive is of the checkpoint, versions included, whatever is written after it.
	r := df184Do(t, s, OwnerRequest{Op: "checkpoint", Owner: "alpha"})
	was, rows := df184State(t, s, roots, nil), map[string][]string{}
	for _, b := range []string{docs, small, "alpha-new"} {
		rows[b] = df187Versions(t, s, b)
	}
	put(docs, "a/03", "after the checkpoint")
	put(docs, "a/03", "and again")
	put(docs, "a/04", "after the checkpoint")
	put(docs, "made later", "x")
	mustOK(t, s.DeleteObject(docs, "made later"))
	mustOK(t, s.DeleteObject(docs, "a/06"))
	q := url.Values{"compression": {"gzip"}}
	for _, x := range r.Archive {
		kind, id, _ := strings.Cut(x, ":")
		q.Add(kind, id)
	}
	if len(q["history"]) != 3 {
		t.Fatalf("%v", r.Archive)
	}
	cfg.Endpoint = ts.URL
	first := filepath.Join(dir, "first.tar")
	_, err = fetchArchive(cfg, q, first)
	mustOK(t, err)
	_, err = verifyArchives([]string{first})
	mustOK(t, err)
	from := df158Open(t, first)

	// Another store gets it, at the second try, with a bucket of another name.
	old := scopeBatch
	scopeBatch = 16
	defer func() { scopeBatch = old }()
	d, err := OpenStore(filepath.Join(dir, "d"))
	mustOK(t, err)
	mustOK(t, d.CreateBucket(small)) // somebody else's
	if _, err := d.ownRestore(from, "", nil, false, false); err == nil || !strings.Contains(err.Error(), "has a bucket "+small) {
		t.Fatal(err)
	}
	if _, err := d.ownRestore(from, "", nil, true, false); err == nil || !strings.Contains(err.Error(), "older versions") {
		t.Fatal(err)
	}
	cuts := 0
	testHook = func(p string) {
		if p == hookScopeBatch {
			if cuts++; cuts == 3 {
				testHook = nil
				panic("cut")
			}
		}
	}
	rename := map[string]string{small: "renamed"}
	func() {
		defer func() {
			testHook = nil
			if recover() == nil {
				t.Fatal("no cut")
			}
		}()
		d.ownRestore(from, "", rename, false, false)
	}()
	mustOK(t, d.Close())
	d, err = OpenStore(filepath.Join(dir, "d"))
	mustOK(t, err)
	got, err := d.ownRestore(from, "", rename, false, false)
	mustOK(t, err)
	if got.State != ownerAttached {
		t.Fatalf("%+v", got)
	}
	there := slices.Clone(roots)
	there[slices.Index(there, "bucket:"+small)] = "bucket:renamed"
	df184Same(t, "restored", df184State(t, d, there, map[string]string{"renamed": small}), was)
	for b, want := range rows {
		if n := rename[b]; n != "" {
			b = n
		}
		if have := df187Versions(t, d, b); !slices.Equal(have, want) {
			t.Fatalf("%s has %d versions, want %d", b, len(have), len(want))
		}
	}
	mustOK(t, d.attachBudgets(df186Policy(t, `{"name":"alpha","members":["owner:alpha"],"max_unique_bytes":"100MB","max_objects":200},{"name":"rest","members":["*"]}`)))
	df186Measure(t, d)
	if x := df187Scope(d, "alpha"); *x.Used.UniqueBytes != content || x.Used.Objects != 72 {
		t.Fatalf("its budget there: %+v, content %d", x.Used, content)
	}
	owner, err = d.recordedOwner()
	mustOK(t, err)
	use, err = d.Usage(UsageOptions{Owner: owner})
	mustOK(t, err)
	if x := df185Owner(t, use, "owner:alpha"); x.Total.Referenced.Unique < content+50_000 || x.Total.Exclusive != x.Total.Referenced {
		t.Fatalf("accounted there %+v, before %+v", x, mine)
	}
	mustOK(t, d.Close())
	df158Verify(t, filepath.Join(dir, "d"))

	// The first store lets it go when an archive has it as it is now, not before.
	ts.Close()
	beta := df184State(t, s, others, nil)
	betaRows := df187Versions(t, s, "beta-docs")
	mustOK(t, s.Close())
	bin := buildZeros3Binary(t)
	run := func(ok bool, args ...string) string {
		t.Helper()
		b, err := exec.Command(bin, append([]string{"owner"}, args...)...).CombinedOutput()
		if (err == nil) != ok {
			t.Fatalf("%v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	store, last := filepath.Join(dir, "s"), filepath.Join(dir, "last.tar")
	if got := run(false, "delete", "-store", store, "-archived", first, "alpha"); !strings.Contains(got, "as it is now") {
		t.Fatal(got)
	}
	run(true, "archive", "-store", store, "-compression", "gzip", "-out", last, "alpha")
	run(true, "delete", "-store", store, "-archived", last, "alpha")
	s, err = OpenStore(store)
	mustOK(t, err)
	df184Same(t, "beta", df184State(t, s, others, nil), beta)
	if !slices.Equal(df187Versions(t, s, "beta-docs"), betaRows) || len(df187Versions(t, s, docs)) > 0 || errors.Is(s.HeadBucket(docs), nil) {
		t.Fatal("too much or too little was deleted")
	}
	mustOK(t, s.Close())
	out, err := exec.Command(bin, "usage", "-store", store).CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("owner:beta")) || bytes.Contains(out, []byte("alpha")) {
		t.Fatalf("%v\n%s", err, out)
	}
	mustOK(t, os.RemoveAll(store))
	run(true, "restore", "-store", filepath.Join(dir, "third"), last)
	df158Verify(t, filepath.Join(dir, "third"))
}

// TestDF187HistoryAt: the history as of a snapshot is what it was then, whatever came after, also for commits that got their time
// before the snapshot and became visible after it; what was pruned since is refused.
func TestDF187HistoryAt(t *testing.T) {
	x := df187New(t)
	x.fill()
	want, err := x.s.scopeNow("own", "team")
	mustOK(t, err)
	snap, err := df187Snap(x.s, "own", "team")
	mustOK(t, err)
	late, err := x.s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC().Add(time.Hour),
		SourceBucket: "own", SourcePrefix: "team"}, x.s.publishSnapshotData)
	mustOK(t, err)
	x.put("team/a", "later", "")
	x.put("team/a", "later still", "")
	x.del("team/one")
	x.put("team/gone", "back", "")
	for _, id := range []string{late.SnapshotID, snap.SnapshotID} {
		if id == snap.SnapshotID { // by the time alone: what is absent before and after leaves no other sign
			x.put("team/zz", "only later", "")
			x.del("team/zz")
		}
		got, err := x.s.historyAt(id)
		mustOK(t, err)
		if got.state != want.state || len(got.rows) != len(want.rows) {
			t.Fatalf("%d versions, want %d", len(got.rows), len(want.rows))
		}
	}
	keep := 0
	p, err := x.s.PlanHistoryPrune(historyPruneOptions{Bucket: "own", Key: "team/one", KeepLast: &keep})
	mustOK(t, err)
	mustOK(t, x.s.ApplyHistoryPrune(&p))
	if _, err := x.s.historyAt(snap.SnapshotID); err == nil {
		t.Fatal("the object of the snapshot has no version any more, and the history was given")
	}
	mustOK(t, x.s.Close())
}
