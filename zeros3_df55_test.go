package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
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
			if code, _ := z209Do(t, ts, signer, m, "/e?"+sub, doc); code != 501 {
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
