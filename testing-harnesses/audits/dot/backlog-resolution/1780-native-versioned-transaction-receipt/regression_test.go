package main

import (
	"net/http/httptest"
	"testing"
)

func TestBacklogNativeVersionedPutReceipt1780(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	old, e := s.PutObject("versioned", "key", []byte("old"), "", nil)
	ok(e)
	creds := Credentials{AccessKeyID: "LOCAL1780", SecretAccessKey: "LocalReceiptTestOnly"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer func() { server.Close() }()
	cfg := syncClientConfig{Endpoint: server.URL, Region: "us-east-1", Creds: creds}
	vol := newUUIDv7()
	id := newUUIDv7()
	q := TransactionRequest{Version: 2, If: []TransactionCondition{{Object: "s3://versioned/key", VersionID: old.manifestUUID}}, Do: []TransactionChange{{Put: "s3://versioned/key", Base64: []byte("new")}, {Put: "s3://ordinary/key", Base64: []byte("other")}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("volume")}}}}}}}
	a, e := postTransaction(cfg, &q, id)
	ok(e)
	if a.Transaction == "" || len(a.Objects) != 2 || len(a.Roots) != 1 {
		t.Fatal(a)
	}
	want := a.Objects[0].VersionID
	if want == "" || want == old.manifestUUID {
		t.Fatal(a)
	}
	check := func(b TransactionResult) {
		if b.Transaction != a.Transaction || len(b.Objects) != 2 || b.Objects[0] != a.Objects[0] || b.Objects[1] != a.Objects[1] || len(b.Roots) != 1 || b.Roots[0] != a.Roots[0] {
			t.Fatal("receipt", a, b)
		}
	}
	b, e := postTransaction(cfg, &q, id)
	ok(e)
	check(b)
	changed := q
	changed.Do = append([]TransactionChange(nil), q.Do...)
	changed.Do[0].Base64 = []byte("different")
	if _, e = postTransaction(cfg, &changed, id); e == nil {
		t.Fatal("changed operation reused ID")
	}
	checkStore := func() {
		rows, cur, e := s.ListVersions("versioned", "key")
		ok(e)
		if len(rows) != 1 || rows[0].versionID != old.manifestUUID || cur.manifestUUID != want {
			t.Fatal(rows, cur)
		}
		_, p, e := s.GetObject("versioned", "key")
		ok(e)
		if string(p) != "new" {
			t.Fatal(p)
		}
		vr, e := s.Verify(true)
		ok(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
	}
	checkStore()
	ok(s.nsConsolidate(true))
	server.Close()
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	server = httptest.NewServer(NewServer(s, creds, "us-east-1"))
	cfg.Endpoint = server.URL
	b, e = postTransaction(cfg, &q, id)
	ok(e)
	check(b)
	checkStore()
	q2 := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://versioned/key", Base64: []byte("new")}}}
	c, e := postTransaction(cfg, &q2, newUUIDv7())
	ok(e)
	if len(c.Objects) != 1 || c.Objects[0].VersionID == want {
		t.Fatal(c)
	}
	rows, cur, e := s.ListVersions("versioned", "key")
	ok(e)
	if len(rows) != 2 || rows[0].versionID != old.manifestUUID || rows[1].versionID != want || cur.manifestUUID != c.Objects[0].VersionID {
		t.Fatal(rows, cur)
	}
	t.Log("signed stable operation receipt replay before and after reopen, changed ID refusal, new independent PUT fresh visible ID")
}
