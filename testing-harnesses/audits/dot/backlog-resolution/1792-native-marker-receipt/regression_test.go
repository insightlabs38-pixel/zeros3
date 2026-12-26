package main

import (
	"net/http/httptest"
	"slices"
	"testing"
)

func TestBacklogNativeVersionedMarkerReceipt1792(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	old, e := s.PutObject("versioned", "key", []byte("old"), "", nil)
	ok(e)
	creds := Credentials{AccessKeyID: "LOCAL1792", SecretAccessKey: "NativeVersionMarkerReceiptOnly"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer func() { server.Close() }()
	cfg := syncClientConfig{Endpoint: server.URL, Region: "us-east-1", Creds: creds}
	vol := newUUIDv7()
	op := newUUIDv7()
	q := TransactionRequest{Version: 2, If: []TransactionCondition{{Object: "s3://versioned/key", VersionID: old.manifestUUID}}, Do: []TransactionChange{{Delete: "s3://versioned/key"}, {Delete: "s3://versioned/absent"}, {Put: "s3://ordinary/key", Base64: []byte("side")}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20}}}
	a, e := postTransaction(cfg, &q, op)
	ok(e)
	if len(a.Markers) != 2 || a.Removed != 1 || len(a.Roots) != 1 || a.Transaction == "" {
		t.Fatal(a)
	}
	ids := map[string]string{}
	for _, x := range a.Markers {
		ids[x.Object] = x.VersionID
	}
	checkReceipt := func(b TransactionResult) {
		if b.Transaction != a.Transaction || !slices.Equal(b.Markers, a.Markers) || !slices.Equal(b.Objects, a.Objects) || !slices.Equal(b.Roots, a.Roots) || b.Removed != a.Removed {
			t.Fatal("receipt mismatch", a, b)
		}
	}
	checkState := func() {
		for k, n := range map[string]int{"key": 2, "absent": 1} {
			rows, cur, e := s.ListVersions("versioned", k)
			ok(e)
			if cur != nil || len(rows) != n || !versionMarker(rows[n-1]) || rows[n-1].versionID != ids["s3://versioned/"+k] {
				t.Fatal(rows, cur)
			}
			if k == "key" && rows[0].versionID != old.manifestUUID {
				t.Fatal(rows)
			}
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	b, e := postTransaction(cfg, &q, op)
	ok(e)
	checkReceipt(b)
	checkState()
	changed := q
	changed.Do = slices.Clone(q.Do)
	changed.Do[2].Base64 = []byte("another")
	if _, e = postTransaction(cfg, &changed, op); e == nil {
		t.Fatal("same op changed payload")
	}
	ok(s.nsConsolidate(true))
	server.Close()
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	server = httptest.NewServer(NewServer(s, creds, "us-east-1"))
	cfg.Endpoint = server.URL
	b, e = postTransaction(cfg, &q, op)
	ok(e)
	checkReceipt(b)
	checkState()
	q2 := TransactionRequest{Version: 2, Do: []TransactionChange{{Delete: "s3://versioned/absent"}}}
	c, e := postTransaction(cfg, &q2, newUUIDv7())
	ok(e)
	if len(c.Markers) != 1 || c.Markers[0].VersionID == ids["s3://versioned/absent"] || c.Removed != 0 {
		t.Fatal(c)
	}
	rows, cur, e := s.ListVersions("versioned", "absent")
	ok(e)
	if cur != nil || len(rows) != 2 || rows[0].versionID != ids["s3://versioned/absent"] || rows[1].versionID != c.Markers[0].VersionID {
		t.Fatal(rows, cur)
	}
	t.Log("exact signed marker receipts before/after reopen, replay no duplicate marker, new operation creates fresh marker")
}
