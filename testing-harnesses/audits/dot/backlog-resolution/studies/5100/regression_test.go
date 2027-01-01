package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecordsRootCaptureTransfer5100(t *testing.T) {
	a, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5100"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	var actual [][]byte
	for len(actual) < 128 && sc.Scan() {
		actual = append(actual, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(actual) != 128 {
		t.Fatal("actual file rows")
	}
	schema := &TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedBinary}, Since: 1}}}
	tr, e := a.TypedCreate(schema, "actual typed transfer")
	must(e)
	pr, e := a.RecordsCreate("actual opaque transfer")
	must(e)
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	var typed []TypedOp
	var opaque []RecordOp
	large := bytes.Join(actual[:64], []byte("\n"))
	for i := 0; i < 64; i++ {
		val := actual[i]
		if i == 0 {
			val = large
		}
		typed = append(typed, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(val)}}})
		opaque = append(opaque, RecordOp{Op: "put", Key: string([]byte{byte(i), 255}), Value: actual[i+64]})
	}
	tw, e := a.TypedCommit(tr.ID, &TypedBatch{Expect: tr.Gen, Ops: typed})
	must(e)
	tr = tw.Root
	pw, e := a.RecordsCommit(pr.ID, &RecordBatch{Expect: pr.Gen, Ops: opaque})
	must(e)
	pr = pw.Root
	vr, e := a.VolumeCreate(4096, VolumeGeometry{})
	must(e)
	w, e := a.VolumeOpenWriter(vr.Volume, vr.Gen)
	must(e)
	block := make([]byte, 4096)
	copy(block, large)
	_, e = w.WriteAt(block, 0)
	must(e)
	vr, e = w.Commit()
	must(e)
	must(w.Close())
	series := newUUIDv7()
	members := []CaptureMember{{Name: "typed", Kind: "records", ID: tr.ID}, {Name: "opaque", Kind: "records", ID: pr.ID}, {Name: "disk", Kind: "volume", ID: vr.Volume}}
	cap1, e := a.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: true, Name: "records-transfer", Members: members}, nil)
	must(e)
	creds := Credentials{AccessKeyID: "test-source-admin", SecretAccessKey: "test-owned-scratch-source-key"}
	destCreds := Credentials{AccessKeyID: "test-dest-admin", SecretAccessKey: "test-owned-scratch-dest-key"}
	as := httptest.NewServer(NewServer(a, creds, defaultRegion))
	defer as.Close()
	bs := httptest.NewServer(NewServer(b, destCreds, defaultRegion))
	defer bs.Close()
	cfg := rootTransferConfig{Source: syncClientConfig{Endpoint: as.URL, Creds: creds, Region: defaultRegion, HTTPClient: as.Client()}, Dest: syncClientConfig{Endpoint: bs.URL, Creds: destCreds, Region: defaultRegion, HTTPClient: bs.Client()}, ID: series, Generation: cap1.Generation, Workers: 1}
	_, e = rootCall(cfg.Dest, http.MethodGet, url.Values{"records": {tr.ID}}, nil, nil)
	var missing *peerRefusal
	if !errors.As(e, &missing) || missing.status != http.StatusNotFound {
		t.Fatal("destination absence status", e)
	}
	sent, e := sendCapture(cfg)
	must(e)
	if len(sent.Members) != 4 || sent.Chunks == 0 {
		t.Fatal("initial capture", sent)
	}
	check := func(c *CaptureResult) {
		x, e := b.CaptureAt(c.Series, c.Generation, true)
		must(e)
		if x.Commitment != c.Commitment || len(x.Missing) != 0 {
			t.Fatal("capture proof", x, c)
		}
		for _, m := range c.Members {
			r, e := b.typedRoot(m.rootKind(), m.ID, m.Generation)
			must(e)
			if r == nil {
				t.Fatal(m)
			}
		}
		v, e := b.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v)
		}
	}
	check(cap1)
	old, e := b.TypedOpen(tr.ID, tr.Gen)
	must(e)
	row, ok, e := old.Get(key(0), nil, false)
	must(e)
	if !ok || !bytes.Equal(row.Values[1].B, large) {
		t.Fatal("typed large exact")
	}
	must(old.Close())
	update := func(r *RecordsRoot, i int, val []byte) *RecordsRoot {
		x, e := a.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: []TypedOp{{Op: "update", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(val)}}}}})
		must(e)
		return x.Root
	}
	t3 := update(tr, 0, actual[127])
	t4 := update(t3, 1, large)
	pw, e = a.RecordsCommit(pr.ID, &RecordBatch{Expect: pr.Gen, Ops: []RecordOp{{Op: "put", Key: string([]byte{0, 255}), Value: large}, {Op: "delete", Key: string([]byte{2, 255})}}})
	must(e)
	w, e = a.VolumeOpenWriter(vr.Volume, vr.Gen)
	must(e)
	_, e = w.WriteAt(actual[0], 0)
	must(e)
	v2, e := w.Commit()
	must(e)
	must(w.Close())
	cap2, e := a.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Members: members}, nil)
	must(e)
	cfg.Generation, cfg.Before = cap2.Generation, cap1.Generation
	sent2, e := sendCapture(cfg)
	must(e)
	check(cap2)
	gens, e := b.RecordsGenerations(tr.ID)
	must(e)
	if !slices.Contains(gens, t3.Gen) || !slices.Contains(gens, t4.Gen) {
		t.Fatal("missing intermediary history", gens)
	}
	intermediate, e := b.RecordsRootAt(tr.ID, t3.Gen)
	must(e)
	if intermediate.Commitment() != t3.Commitment() {
		t.Fatal("intermediate commitment")
	}
	rd, e := b.TypedOpen(tr.ID, t4.Gen)
	must(e)
	row, ok, e = rd.Get(key(1), nil, false)
	must(e)
	if !ok || !bytes.Equal(row.Values[1].B, large) {
		t.Fatal("latest typed data")
	}
	must(rd.Close())
	raw, e := b.RecordsOpen(pr.ID, pw.Root.Gen)
	must(e)
	v, ok, e := raw.Get(string([]byte{0, 255}))
	must(e)
	if !ok || !bytes.Equal(v, large) {
		t.Fatal("opaque binary key")
	}
	must(raw.Close())
	if _, e = b.VolumeRootAt(v2.Volume, v2.Gen); e != nil {
		t.Fatal(e)
	}
	repeat, e := sendCapture(cfg)
	must(e)
	if repeat.Chunks != 0 {
		t.Fatal("idempotent transfer sent chunks", repeat)
	}
	cloneCfg := cfg
	cloneCfg.Kind = recordKind
	cloneCfg.ID = tr.ID
	cloneCfg.Generation = t4.Gen
	cloneCfg.AsNew = true
	clone, e := transferRecordChain(cloneCfg)
	must(e)
	newRoot, e := b.RecordsRootAt(clone.ID, 1)
	must(e)
	if newRoot.Origin != t4.commit || newRoot.Contents() != t4.Contents() {
		t.Fatal("as-new exact root")
	}
	// A conflicting head at the same generation must not publish a later capture record.
	_, e = b.TypedCommit(tr.ID, &TypedBatch{Expect: t4.Gen, Ops: []TypedOp{{Op: "update", Key: key(2), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(actual[0])}}}}})
	must(e)
	_ = update(t4, 2, actual[1])
	cap3, e := a.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Members: members}, nil)
	must(e)
	cfg.Generation, cfg.Before = cap3.Generation, cap2.Generation
	if _, e = sendCapture(cfg); e == nil {
		t.Fatal("different record history accepted")
	}
	latest, e := b.CaptureAt(series, 0, true)
	must(e)
	if latest.Generation != cap2.Generation || latest.Commitment != cap2.Commitment {
		t.Fatal("capture advanced on conflict")
	}
	r := &bundleRoot{kind: recordKind, id: t4.ID, gen: t4.Gen, rec: t4, commit: t4.commit}
	if _, e = b.rootImportRecords(r, 0, [32]byte{}, "", "", &owner{id: "other-owner"}); e == nil {
		t.Fatal("owner transfer policy changed")
	}
	t.Logf("actual signed local peers mixed capture initial chunks=%d bytes=%d incremental chunks=%d bytes=%d repeat=%d exact history/typed/opaque/volume/capture", sent.Chunks, sent.Bytes, sent2.Chunks, sent2.Bytes, repeat.Chunks)
}
