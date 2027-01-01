package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeLenderClassification5049(t *testing.T) {
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", "bytes", "bytes.go"))
	must(e)
	vol, e := s.VolumeCreate(1<<20, VolumeGeometry{})
	must(e)
	w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	_, e = w.WriteAt(source, 0)
	must(e)
	vol, e = w.Commit()
	must(e)
	must(w.Close())
	must(s.CreateBucket("native-lender-lab"))
	_, e = s.PutObject("native-lender-lab", "source", source, "", nil)
	must(e)
	owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "native-lender-owner"})
	must(e)
	_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"bucket:native-lender-lab"}})
	must(e)
	creds := Credentials{AccessKeyID: "local-reference", SecretAccessKey: "local-reference-key"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
	get := func(c syncClientConfig, path string, want []byte) {
		t.Helper()
		r, b, e := c.signAndDo(ctx, http.MethodGet, path, nil, nil)
		must(e)
		if r.StatusCode != 200 || !bytes.Equal(b, want) {
			t.Fatal(path, r.StatusCode, len(b), len(want))
		}
	}
	beforeNative := s.lender.nativeLast.Load()
	beforeS3 := s.lender.last.Load()
	q := volValues("volume", vol.Volume, "generation", vol.Gen, "offset", 0, "length", 4096)
	get(cfg, zeros3VolumePrefix+"read?"+q.Encode(), source[:4096])
	if s.lender.nativeLast.Load() <= beforeNative || s.lender.last.Load() != beforeS3 || s.lender.nativeInflight.Load() != 0 {
		t.Fatal("native read tracking")
	}
	n := s.lender.nativeLast.Load()
	owned := cfg
	owned.Endpoint += zeros3OwnerPrefix + url.PathEscape(owner.ID)
	get(owned, "/native-lender-lab/source", source)
	if s.lender.last.Load() <= beforeS3 || s.lender.nativeLast.Load() != n || s.lender.inflight.Load() != 0 {
		t.Fatal("owned S3 tracking")
	}
	if !lendNativeForeground(http.MethodPost, zeros3TreePrefix+"apply") || !lendNativeForeground(http.MethodPost, zeros3RecordsPrefix+"batch") || !lendNativeForeground(http.MethodPost, zeros3TransactionPath) || lendNativeForeground(http.MethodGet, zeros3ChangesPath) || lendNativeForeground(http.MethodGet, zeros3ExportPath) || lendNativeForeground(http.MethodGet, zeros3PatchPath) {
		t.Fatal("foreground classification")
	}
	d, e := (nbdStore{s: s}).open(vol.Volume, vol.Gen, false)
	must(e)
	b := make([]byte, 4096)
	_, e = d.ReadAt(b, 0)
	must(e)
	if !bytes.Equal(b, source[:4096]) || s.lender.nativeLast.Load() <= n {
		t.Fatal("local NBD tracking")
	}
	n = s.lender.nativeLast.Load()
	_, _, e = d.Extents(0, 4096, 100)
	must(e)
	if s.lender.nativeLast.Load() <= n {
		t.Fatal("NBD extent tracking")
	}
	must(d.Close())
	// Actual write and flush use the same native signal. Use an independent volume.
	v2, e := s.VolumeCreate(1<<20, VolumeGeometry{})
	must(e)
	d, e = (nbdStore{s: s}).open(v2.Volume, v2.Gen, true)
	must(e)
	n = s.lender.nativeLast.Load()
	_, e = d.WriteAt(source[:4096], 0)
	must(e)
	if s.lender.nativeLast.Load() <= n {
		t.Fatal("NBD write tracking")
	}
	n = s.lender.nativeLast.Load()
	must(d.Flush())
	if s.lender.nativeLast.Load() <= n || s.lender.nativeInflight.Load() != 0 {
		t.Fatal("NBD flush tracking")
	}
	must(d.Close())
	// The denial counters remain disjoint; the current native request and quiet
	// interval prevent admission, not cancellation of already lent blocks.
	l := &coreLender{}
	l.init()
	l.fixed = true
	l.cpus = 4
	l.mem = 1 << 40
	oldQuiet := lendQuiet
	defer func() { lendQuiet = oldQuiet }()
	lendQuiet = time.Hour
	done := l.native()
	if _, ok := l.borrow(archGzip); ok {
		t.Fatal("loan during native request")
	}
	done()
	if _, ok := l.borrow(archGzip); ok {
		t.Fatal("loan in native quiet interval")
	}
	bgt := l.budget()
	if bgt.NativeBusy != 2 || bgt.Busy != 0 || l.nativeInflight.Load() != 0 {
		t.Fatalf("%+v", bgt)
	}
	l.nativeLast.Store(0)
	s3 := l.s3()
	if _, ok := l.borrow(archGzip); ok {
		t.Fatal("loan during S3")
	}
	s3()
	bgt = l.budget()
	if bgt.NativeBusy != 2 || bgt.Busy != 1 {
		t.Fatal(bgt)
	}
	t.Logf("signed_native_read=true owner_s3=true local_nbd_read_write_extents_flush=true counters=%+v", bgt)
}
