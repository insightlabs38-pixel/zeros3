package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestDF55ObjectVersionIDRefused (F24-001): a single-object request naming a version, or carrying a
// malformed query, is refused before any state is read or changed. Before DF55, DELETE ?versionId=<any>
// deleted the current object (permanently once history was pruned) and GET/HEAD served the current bytes.
func TestDF55ObjectVersionIDRefused(t *testing.T) {
	store, ts, signer := z209Server(t, "us-east-1")
	mustOK(t, store.CreateBucket("b"))
	for _, v := range []string{"first", "second"} {
		_, err := store.PutObject("b", "k", []byte(v), "", nil)
		mustOK(t, err)
	}
	vs, cur, err := store.ListVersions("b", "k")
	if err != nil || len(vs) != 1 || cur == nil {
		t.Fatalf("history: %v %v %v", vs, cur, err)
	}
	hist, curID := vs[0].versionID, cur.manifestUUID
	ids := []string{hist, curID, "nonexistent-0000", "", "NULL", "null%00", url.QueryEscape("a&versionId=null"), url.QueryEscape(hist)}
	for _, id := range ids {
		for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodDelete, http.MethodPut} {
			code, body := z209Do(t, ts, signer, m, "/b/k?versionId="+id, []byte("overwrite"))
			if code != 400 || (m != http.MethodHead && !strings.Contains(body, "InvalidArgument")) {
				t.Fatalf("%s versionId=%q: %d %q", m, id, code, body)
			}
		}
	}
	for _, q := range []string{"versionId=null&versionId=" + hist, "versionId=null&versionId=null", "versionId", "tagging&versionId=" + hist} {
		if code, _ := z209Do(t, ts, signer, http.MethodDelete, "/b/k?"+q, nil); code != 400 {
			t.Fatalf("DELETE ?%s: %d", q, code)
		}
	}
	after, cur2, err := store.ListVersions("b", "k")
	if err != nil || len(after) != 1 || after[0].versionID != hist || cur2 == nil || cur2.manifestUUID != curID {
		t.Fatalf("a refused request changed state: %v %v %v", after, cur2, err)
	}
	if _, data, err := store.GetObject("b", "k"); err != nil || string(data) != "second" {
		t.Fatalf("current object: %q %v", data, err)
	}
	// "null" names the current object of an unversioned key.
	if code, body := z209Do(t, ts, signer, http.MethodGet, "/b/k?versionId=null", nil); code != 200 || body != "second" {
		t.Fatalf("GET versionId=null: %d %q", code, body)
	}
	if code, _ := z209Do(t, ts, signer, http.MethodHead, "/b/k?versionId=null", nil); code != 200 {
		t.Fatalf("HEAD versionId=null: %d", code)
	}
	if code, _ := z209Do(t, ts, signer, http.MethodDelete, "/b/k?versionId=null", nil); code != 204 {
		t.Fatalf("DELETE versionId=null: %d", code)
	}
	if _, _, err := store.HeadObject("b", "k"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("DELETE versionId=null kept the current object: %v", err)
	}
	if after, _, _ := store.ListVersions("b", "k"); len(after) != 2 {
		t.Fatalf("DELETE versionId=null did not archive the deleted object: %d rows", len(after))
	}
}

// TestDF55UnsupportedSubresourcesRefused: S3 subresources ZeroS3 does not implement select a different
// operation on the same method and path. Each is refused before dispatch instead of being reinterpreted
// as the plain object or bucket operation (DELETE ?tagging deleted the object, PUT ?acl replaced its
// bytes, DELETE ?cors deleted an empty bucket, PUT ?versioning reported success).
func TestDF55UnsupportedSubresourcesRefused(t *testing.T) {
	store, ts, signer := z209Server(t, "us-east-1")
	mustOK(t, store.CreateBucket("b"))
	mustOK(t, store.CreateBucket("e"))
	_, err := store.PutObject("b", "k", []byte("payload"), "", nil)
	mustOK(t, err)
	doc := []byte("<Tagging><TagSet/></Tagging>")
	for _, sub := range unsupportedObjectSubresources {
		for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodPost} {
			code, body := z209Do(t, ts, signer, m, "/b/k?"+sub, doc)
			if code != 501 || (m != http.MethodHead && !strings.Contains(body, "NotImplemented")) {
				t.Fatalf("%s /b/k?%s: %d %q", m, sub, code, body)
			}
		}
	}
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPut} {
		if code, _ := z209Do(t, ts, signer, m, "/b/k?partNumber=1", doc); code != 501 {
			t.Fatalf("%s ?partNumber=1 without uploadId: %d", m, code)
		}
	}
	for _, sub := range unsupportedBucketSubresources {
		for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete} {
			if sub == "versioning" && (m == http.MethodGet || m == http.MethodPut) || sub == "versions" && m == http.MethodGet {
				want := map[string]int{http.MethodGet: 200, http.MethodPut: 400}[m] // operations of their own since DF196; doc is no body for one
				if code, _ := z209Do(t, ts, signer, m, "/e?"+sub, doc); code != want || store.keepsVersions("e") {
					t.Fatalf("%s /e?%s: %d", m, sub, code)
				}
				continue
			}
			want := 501
			if sub == "lifecycle" && m != http.MethodHead { // operations since DF203: there are no rules, doc is none, and to delete none is no error
				want = map[string]int{http.MethodGet: 404, http.MethodPut: 400, http.MethodDelete: 204}[m]
			}
			if code, _ := z209Do(t, ts, signer, m, "/e?"+sub, doc); code != want {
				t.Fatalf("%s /e?%s: %d", m, sub, code)
			}
		}
	}
	if _, data, err := store.GetObject("b", "k"); err != nil || string(data) != "payload" {
		t.Fatalf("object changed by a refused request: %q %v", data, err)
	}
	if vs, _, _ := store.ListVersions("b", "k"); len(vs) != 0 {
		t.Fatalf("a refused request archived a version: %d", len(vs))
	}
	if err := store.HeadBucket("e"); err != nil {
		t.Fatalf("empty bucket removed by a refused request: %v", err)
	}
	// Ordinary parameters still dispatch: SDK x-id, ListObjectsV2, location, multipart.
	if code, body := z209Do(t, ts, signer, http.MethodGet, "/b/k?x-id=GetObject", nil); code != 200 || body != "payload" {
		t.Fatalf("GET ?x-id: %d %q", code, body)
	}
	if code, body := z209Do(t, ts, signer, http.MethodGet, "/b?list-type=2&prefix=k", nil); code != 200 || !strings.Contains(body, "<Key>k</Key>") {
		t.Fatalf("ListObjectsV2: %d %q", code, body)
	}
	if code, _ := z209Do(t, ts, signer, http.MethodGet, "/b?location", nil); code != 200 {
		t.Fatalf("location: %d", code)
	}
}

// TestDF55MalformedQueryRefused: a query that does not parse is refused, not dispatched on the pairs that
// did parse (a dropped pair could be the one naming a version or subresource).
func TestDF55MalformedQueryRefused(t *testing.T) {
	for _, raw := range []string{"versionId=%zz", "tagging=%", "a=1;versionId=x", "versionId=x%G1"} {
		q, err := url.ParseQuery(raw)
		if code, _ := refuseUnsupportedQuery("k", q, err); code != "InvalidArgument" {
			t.Fatalf("%q: code %q", raw, code)
		}
	}
	for _, tc := range []struct{ key, raw, want string }{
		{"k", "", ""}, {"k", "versionId=null", ""}, {"k", "versionId=null&x-id=GetObject", ""},
		{"k", "uploadId=u&partNumber=3", ""}, {"", "versionId=x", ""}, {"", "list-type=2", ""},
		{"k", "versionId=", "InvalidArgument"}, {"k", "versionId=v1", "InvalidArgument"},
		{"k", "partNumber=1", "NotImplemented"}, {"", "versions", "NotImplemented"}, {"k", "acl", "NotImplemented"},
	} {
		q, err := url.ParseQuery(tc.raw)
		if code, _ := refuseUnsupportedQuery(tc.key, q, err); code != tc.want {
			t.Fatalf("key %q query %q: code %q, want %q", tc.key, tc.raw, code, tc.want)
		}
	}
}

// TestDF55OfflineSealFailureFails (F24-004): an offline maintenance command that could not seal a segment
// reports errMaintenanceIncomplete instead of succeeding; the records stay readable and the next open
// maintains them.
func TestDF55OfflineSealFailureFails(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "small", []byte("segment-resident"), "", nil)
	mustOK(t, err)
	if !s.segmentsEnabled() {
		t.Skip("segments disabled in this build")
	}
	s.segs.mu.Lock()
	act := s.segs.active
	s.segs.mu.Unlock()
	if act == nil {
		t.Fatal("no active segment after a small PUT")
	}
	act.noSeal = true // the seal fails, as it does on a full filesystem
	s.sealSegments()
	var cerr error
	closeOfflineMaintenance(s, "gc", &cerr)
	if !errors.Is(cerr, errMaintenanceIncomplete) {
		t.Fatalf("close after a failed seal: %v", cerr)
	}
	res, err := gcCollect(dir, true)
	if err != nil {
		t.Fatalf("gc after reopen: %v (%+v)", err, res)
	}
	s2, err := OpenStore(dir)
	mustOK(t, err)
	defer s2.Close()
	if _, data, err := s2.GetObject("b", "small"); err != nil || string(data) != "segment-resident" {
		t.Fatalf("object after failed seal and gc: %q %v", data, err)
	}
}

// TestDF55AbandonedPackStagingRemovedAtOpen (F24-008): a pack staging file older than stalePackStagingAge
// is removed when a process takes segment ownership; a fresh one (a writer of another process) is kept.
func TestDF55AbandonedPackStagingRemovedAtOpen(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", []byte("x"), "", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	tmp := filepath.Join(dir, "tmp")
	old, fresh := filepath.Join(tmp, "pack-1.tmp"), filepath.Join(tmp, "pack-2.tmp")
	other := filepath.Join(tmp, "cas-1.tmp")
	for _, p := range []string{old, fresh, other} {
		mustOK(t, os.WriteFile(p, []byte("staged"), 0o600))
	}
	past := time.Now().Add(-2 * stalePackStagingAge)
	mustOK(t, os.Chtimes(old, past, past))
	mustOK(t, os.Chtimes(other, past, past))
	s2, err := OpenStore(dir)
	mustOK(t, err)
	defer s2.Close()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("abandoned staging file kept: %v", err)
	}
	for _, p := range []string{fresh, other} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s removed: %v", p, err)
		}
	}
	if _, data, err := s2.GetObject("b", "k"); err != nil || string(data) != "x" {
		t.Fatalf("object: %q %v", data, err)
	}
}

// TestDF55SpaceBallastLifecycle (F24-003): a server with the floor off keeps a ballast while there is room,
// a pass on a nearly full filesystem releases it first, and it comes back once there is room again. A
// store without the ballast setting never creates one.
func TestDF55SpaceBallastLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	p := filepath.Join(dir, spaceBallastName)
	avail := int64(1 << 30)
	s.space.statfs = func(string) (int64, int64, error) { return avail, 1 << 40, nil }
	s.keepBallast()
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("ballast created without the setting: %v", err)
	}
	s.space.ballast = true
	s.keepBallast()
	if fi, err := os.Stat(p); err != nil || fi.Size() != spaceBallastBytes {
		t.Fatalf("ballast: %v %v", fi, err)
	}
	s.relieveSpace() // plenty free: kept
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("ballast released with room to spare: %v", err)
	}
	avail = spaceBallastBytes - 1
	s.relieveSpace()
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("ballast kept on a full filesystem: %v", err)
	}
	s.keepBallast() // still too little room: not recreated
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("ballast recreated without room: %v", err)
	}
	if s.releaseBallast("again") {
		t.Fatal("released a ballast that is not there")
	}
	avail = 4 * spaceBallastBytes
	s.keepBallast()
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("ballast not recreated: %v", err)
	}
	if left, _ := filepath.Glob(p + ".tmp"); len(left) != 0 {
		t.Fatalf("staging left: %v", left)
	}
}

// FuzzDF55QueryRefusal: for any raw query, an object request that names a version other than a single
// "null", or carries an unsupported subresource, or does not parse, is refused; nothing panics.
func FuzzDF55QueryRefusal(f *testing.F) {
	for _, seed := range []string{"", "versionId=null", "versionId=v1", "versionId=null&versionId=null", "tagging", "x-id=GetObject",
		"uploadId=u&partNumber=2", "partNumber=1", "versionId=%zz", "a=1;versionId=x", "versionId=nul%6c"} {
		f.Add(seed, true)
		f.Add(seed, false)
	}
	f.Fuzz(func(t *testing.T, raw string, object bool) {
		key := ""
		if object {
			key = "k"
		}
		q, err := url.ParseQuery(raw)
		code, _ := refuseUnsupportedQuery(key, q, err)
		switch {
		case err != nil:
			if code != "InvalidArgument" {
				t.Fatalf("%q: malformed query not refused (%q)", raw, code)
			}
		case object && q.Has("versionId") && (len(q["versionId"]) != 1 || q["versionId"][0] != "null"):
			if code != "InvalidArgument" {
				t.Fatalf("%q: version named but %q", raw, code)
			}
		case object && q.Has("tagging"), !object && q.Has("versioning"):
			if code == "" {
				t.Fatalf("%q: subresource dispatched", raw)
			}
		}
	})
}

// TestDF55ResourceLimitNotCorruption (F24-005): a descriptor or memory limit on a manifest read stays
// matchable and is answered 503 SlowDown; other causes keep their old flattened form.
func TestDF55ResourceLimitNotCorruption(t *testing.T) {
	emfile := &os.PathError{Op: "open", Path: "segments/x.seg", Err: syscall.EMFILE}
	err := manifestUnavailable(fmt.Errorf("pack: %w", emfile))
	if !errors.Is(err, errManifestUnavailable) || !errors.Is(err, syscall.EMFILE) || !isResourceLimit(err) {
		t.Fatalf("resource cause lost: %v", err)
	}
	missing := manifestUnavailable(&os.PathError{Op: "open", Path: "m", Err: fs.ErrNotExist})
	if !errors.Is(missing, errManifestUnavailable) || errors.Is(missing, fs.ErrNotExist) || isResourceLimit(missing) {
		t.Fatalf("non-resource cause changed: %v", missing)
	}
	for _, write := range []func(http.ResponseWriter){
		func(w http.ResponseWriter) { writeGetObjectError(w, "b", "k", err) },
		func(w http.ResponseWriter) { writeInternalError(w, err, "/b/k") },
	} {
		rec := httptest.NewRecorder()
		write(rec)
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SlowDown") || strings.Contains(rec.Body.String(), "corrupt") {
			t.Fatalf("resource limit answered %d %q", rec.Code, rec.Body.String())
		}
	}
}

// TestDF55ManifestReadsReuseDescriptors (D55-F): GETs of small objects whose manifests are segment
// records borrow the cached descriptor instead of opening the segment per request.
func TestDF55ManifestReadsReuseDescriptors(t *testing.T) {
	store, ts, signer := z209Server(t, "us-east-1")
	mustOK(t, store.CreateBucket("b"))
	const n = 40
	for i := range n {
		_, err := store.PutObject("b", fmt.Sprintf("k%d", i), []byte(fmt.Sprintf("small object %d", i)), "", nil)
		mustOK(t, err)
	}
	store.mcache = newManifestCache(manifestCacheBytes()) // cold manifest cache: every GET loads its manifest
	before := packOpens.Load()
	for i := range n {
		if code, body := z209Do(t, ts, signer, http.MethodGet, fmt.Sprintf("/b/k%d", i), nil); code != 200 || body != fmt.Sprintf("small object %d", i) {
			t.Fatalf("GET k%d: %d %q", i, code, body)
		}
	}
	if opens := packOpens.Load() - before; opens > 4 {
		t.Fatalf("%d descriptor opens for %d GETs", opens, n)
	}
}
