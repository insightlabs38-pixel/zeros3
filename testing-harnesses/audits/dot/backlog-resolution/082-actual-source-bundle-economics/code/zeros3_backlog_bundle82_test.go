package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func bundle82Source(t *testing.T, s *Store, folder string) (string, []byte, sourceResponse, int) {
	t.Helper()
	rraw, e := os.ReadFile(filepath.Join(folder, "receipt.json"))
	if e != nil {
		t.Fatal(e)
	}
	var r struct {
		Data, Recipe, SHA256 string
		Bytes                int64
	}
	if e = json.Unmarshal(rraw, &r); e != nil {
		t.Fatal(e)
	}
	recipe, e := os.ReadFile(filepath.Join(folder, r.Recipe))
	if e != nil {
		t.Fatal(e)
	}
	var sp SourceSpec
	if e = json.Unmarshal(recipe, &sp); e != nil {
		t.Fatal(e)
	}
	// File digest independent of the description and existing native body.
	f, e := os.Open(filepath.Join(folder, r.Data))
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	f.Close()
	if e != nil || n != r.Bytes || hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
		t.Fatal("fixture mismatch")
	}
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer ts.Close()
	req := sourceRequest{Version: srcVersionAPI, Bucket: "source", Key: "large", SHA256: r.SHA256, Source: sp}
	raw, e := json.Marshal(req)
	if e != nil {
		t.Fatal(e)
	}
	out, e := postSource(syncClientConfig{Endpoint: ts.URL, Bucket: "source", Key: "large", Region: defaultRegion, Creds: creds}, &req)
	if e != nil || out.Stored != "source" {
		t.Fatal("native source not retained", e, out.Stored)
	}
	return r.SHA256, recipe, out, len(raw)
}
func bundle82Check(t *testing.T, s *Store, m manifestV1, want string) {
	t.Helper()
	rd := s.openObjectReader(m, byteRange{0, m.TotalLength - 1})
	defer rd.close()
	h := sha256.New()
	var n int64
	for {
		p, e := rd.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(p)
		n += int64(len(p))
	}
	if n != m.TotalLength || hex.EncodeToString(h.Sum(nil)) != want {
		t.Fatal("whole digest differs")
	}
}
func TestBacklogBundle82(t *testing.T) {
	root := os.Getenv("ZEROS3_BUNDLE82_ROOT")
	if root == "" {
		t.Fatal("actual 64MiB producer required")
	}
	folder := filepath.Join(root, "producer79/generated/go-large-64MiB")
	orig, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer orig.Close()
	if e = orig.CreateBucket("source"); e != nil {
		t.Fatal(e)
	}
	want, recipe, receipt, requestBytes := bundle82Source(t, orig, folder)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	ts := httptest.NewServer(NewServer(orig, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
	snap, e := createSnapshotRemote(cfg, "source", "")
	if e != nil {
		t.Fatal(e)
	}
	d, frame, e := orig.readSnapshotFrame(snap.SnapshotID)
	if e != nil || len(d.Entries) != 1 {
		t.Fatal(e)
	}
	f, e := os.Create(filepath.Join(t.TempDir(), "stock.bundle"))
	if e != nil {
		t.Fatal(e)
	}
	st, e := orig.exportBundle(snap.SnapshotID, f, true)
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	info, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	dest, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dest.Close()
	if _, e = dest.importBundle(f); e != nil {
		f.Close()
		t.Fatal(e)
	}
	f.Close()
	d2, frame2, e := dest.readSnapshotFrame(snap.SnapshotID)
	if e != nil || len(d2.Entries) != 1 || !bytes.Equal(frame, frame2) {
		t.Fatal("stock snapshot not exact", e)
	}
	ent := d2.Entries[0]
	sum, e := decodeHexSHA256(ent.ManifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	m, e := dest.readVerifiedManifest(ent.ManifestUUID, sum)
	if e != nil {
		t.Fatal(e)
	}
	bundle82Check(t, dest, m, want)
	if v, e := dest.Verify(true); e != nil || !v.OK() {
		t.Fatalf("stock deep verify %v %v", e, v.Issues)
	}
	// Source recipe re-declaration is byte-exact but creates a different
	// manifest and snapshot ID. It cannot stand in for exact bundle restore.
	semantic, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer semantic.Close()
	if e = semantic.CreateBucket("source"); e != nil {
		t.Fatal(e)
	}
	want2, _, out2, request2 := bundle82Source(t, semantic, folder)
	if want2 != want || request2 != requestBytes {
		t.Fatal("source proof mismatch")
	}
	_, newman, e := semantic.HeadObject("source", "large")
	if e != nil || newman.ManifestUUID == m.ManifestUUID {
		t.Fatal("unexpected identity", e)
	}
	bundle82Check(t, semantic, newman, want)
	if v, e := semantic.Verify(true); e != nil || !v.OK() {
		t.Fatal("redeclared deep verify", e, v.Issues)
	}
	t.Logf("actual_stock_snapshot_bundle_bytes=%d stats=%+v source_recipe_json=%d signed_body_bytes=%d native_source_record_price=%d redeclared_source_record_price=%d exact_stock_snapshot=true redeclaration_identity_differs=true", info.Size(), st, len(recipe), requestBytes, receipt.SourceBytes, out2.SourceBytes)
}
