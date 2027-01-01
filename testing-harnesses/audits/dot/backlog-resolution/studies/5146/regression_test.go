package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeRecordWorkspaceChanges5146(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(os.Getenv("ZS_PIN5146"))
	must(e)
	must(json.Unmarshal(b, &inv))
	names := []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go", "cmd/cgo/gcc.go"}
	v := make([][]byte, len(names))
	for i, n := range names {
		for _, x := range inv {
			if x.Name == n {
				v[i], e = os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", n))
				must(e)
				sum := sha256.Sum256(v[i])
				if len(v[i]) != x.Bytes || hex.EncodeToString(sum[:]) != x.SHA256 {
					t.Fatal("source pin", n)
				}
				break
			}
		}
		if len(v[i]) == 0 {
			t.Fatal(n)
		}
	}
	keys := []string{"x\x00", "x\xff", "x", "x\x00\xff"}
	schema := &TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedBinary}, Since: 1}}}
	typed, e := s.TypedCreate(schema, "actual typed")
	must(e)
	opaque, e := s.RecordsCreate("actual opaque")
	must(e)
	put := func(r *RecordsRoot, i int, b []byte) *RecordsRoot {
		t.Helper()
		if r.Schema > 0 {
			o, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedBytes([]byte(keys[i]))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(b)}}}}})
			must(e)
			return o.Root
		}
		o, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: keys[i], Value: b}}})
		must(e)
		return o.Root
	}
	typed = put(put(typed, 0, v[0]), 1, v[1])
	opaque = put(put(opaque, 0, v[0]), 1, v[1])
	vol, e := s.VolumeCreate(4096, VolumeGeometry{})
	must(e)
	w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	_, e = w.WriteAt(v[0][:4096], 0)
	must(e)
	vol, e = w.Commit()
	must(e)
	must(w.Close())
	orig, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "record-workspace", Members: []CaptureMember{{Name: "typed", Kind: "records", ID: typed.ID}, {Name: "opaque", Kind: "records", ID: opaque.ID}, {Name: "disk", Kind: "volume", ID: vol.Volume}}}, nil)
	must(e)
	ctx := context.Background()
	initial, e := s.captureFork(ctx, &CaptureRequest{Version: captureVersion, New: true, Series: newUUIDv7(), Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: fmt.Sprintf("%s@%d", orig.Series, orig.Generation)}})
	must(e)
	find := func(c *CaptureResult, name string) CaptureMember {
		for _, m := range c.Members {
			if m.Name == name {
				return m
			}
		}
		t.Fatal("missing member", name)
		return CaptureMember{}
	}
	typed, e = s.RecordsRootAt(find(initial, "typed").ID, 0)
	must(e)
	opaque, e = s.RecordsRootAt(find(initial, "opaque").ID, 0)
	must(e)
	based := []*RecordsRoot{typed, opaque}
	export := func(c *CaptureResult, since uint64, full bool, codec uint8, label string) (string, ChangesStats) {
		t.Helper()
		var b bytes.Buffer
		st, e := s.ExportChanges(c.Series, c.Generation, since, full, codec, 1, &b, nil)
		must(e)
		p := filepath.Join(t.TempDir(), label+".zs")
		must(os.WriteFile(p, b.Bytes(), 0600))
		from, d, e := openChanges(p)
		must(e)
		if d.Version != changesRecordsVersion || len(d.Record.Members) != 3 {
			t.Fatal("version/record", d)
		}
		must(closeBundles(from))
		return p, st
	}
	first, _ := export(initial, 0, true, archGzip, "base")
	// Two record collections have a retained transient value which is absent
	// again in the target. Also keep one genuinely new value.
	var roots []*RecordsRoot
	for _, base := range based {
		r := put(base, 0, v[2])
		roots = append(roots, r)
		r = put(r, 2, v[3])
		roots = append(roots, r)
		roots = append(roots, put(r, 0, v[0]))
	}
	m := find(initial, "disk")
	w, e = s.VolumeOpenWriter(m.ID, m.Generation)
	must(e)
	_, e = w.WriteAt(v[3][:4096], 0)
	must(e)
	_, e = w.Commit()
	must(e)
	must(w.Close())
	end, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: initial.Series, Operation: newUUIDv7()}, nil)
	must(e)
	delta, ds := export(end, initial.Generation, false, archLZMA, "incremental")
	full, fs := export(end, 0, true, archLZMA, "full")
	if ds.Content >= fs.Content {
		t.Fatal("incremental content", ds.Content, fs.Content)
	}
	serve := func(d *Store) syncClientConfig {
		cred := Credentials{AccessKeyID: "test-record-workspace", SecretAccessKey: "test-local-disposable-workspace"}
		srv := httptest.NewServer(NewServer(d, cred, defaultRegion))
		t.Cleanup(srv.Close)
		return syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: defaultRegion, HTTPClient: srv.Client()}
	}
	recipient := func() (*Store, rootTransferConfig) {
		d, e := OpenStore(t.TempDir())
		must(e)
		t.Cleanup(func() { d.Close() })
		return d, rootTransferConfig{Dest: serve(d), Workers: 1}
	}
	check := func(d *Store, c *CaptureResult) {
		t.Helper()
		at, e := d.CaptureAt(c.Series, c.Generation, true)
		must(e)
		if at.Commitment != c.Commitment || len(at.Missing) != 0 {
			t.Fatal("capture", at, c)
		}
		x, e := d.Verify(true)
		must(e)
		if !x.OK() {
			t.Fatal(x)
		}
	}
	d, cfg := recipient()
	if _, e = importChanges(cfg, delta); !errors.Is(e, errWorkspaceBase) {
		t.Fatal("missing base", e)
	}
	if _, e = d.CaptureAt(end.Series, 0, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("unexpected publication", e)
	}
	_, e = importChanges(cfg, first)
	must(e)
	check(d, initial)
	_, e = importChanges(cfg, delta)
	must(e)
	check(d, end)
	for i, r := range roots {
		rr, e := d.RecordsRootAt(r.ID, r.Gen)
		must(e)
		if rr.commit != r.commit {
			t.Fatal("history commitment", i)
		}
		// Re-read actual transient and restored bodies, independently of archive.
		expected := v[2]
		if i%3 == 2 {
			expected = v[0]
		}
		if rr.Schema > 0 {
			rd, e := d.TypedOpen(rr.ID, rr.Gen)
			must(e)
			row, ok, e := rd.Get([]TypedValue{TypedBytes([]byte(keys[0]))}, nil, false)
			must(e)
			if !ok || !bytes.Equal(row.Values[1].B, expected) {
				t.Fatal("typed historical bytes", i)
			}
			must(rd.Close())
		} else {
			rd, e := d.RecordsOpen(rr.ID, rr.Gen)
			must(e)
			body, ok, e := rd.Get(keys[0])
			must(e)
			if !ok || !bytes.Equal(body, expected) {
				t.Fatal("opaque historical bytes", i)
			}
			must(rd.Close())
		}
	}
	again, e := importChanges(cfg, delta)
	must(e)
	if again.Status != "present" {
		t.Fatal("retry", again.Status)
	}
	// Independently compare the catalog with its capture. A local fixture
	// with the wrong catalog commitment must refuse before publishing, and
	// release its temporary chunk hold so the same recipient remains usable.
	viewFull, wrong, e := openChanges(full)
	must(e)
	wrong.Commit = hex.EncodeToString(make([]byte, 32))
	var bad bytes.Buffer
	aw := newArchiveWriter(&bad)
	af := viewFull.bundles.archives[0]
	catalogs := 0
	for _, row := range af.rows {
		if row.typ == archMemberCatalog {
			catalogs++
			if catalogs != 1 {
				t.Fatal("control catalog unexpectedly split")
			}
			b, e := json.Marshal(wrong)
			must(e)
			x := encodeArchiveBlock(b, archGzip)
			x.typ, x.count = archMemberCatalog, 1
			must(aw.member(x.archiveRow, x.data))
		} else {
			b, e := af.member(&row)
			must(e)
			must(aw.member(row, b))
		}
	}
	if catalogs != 1 {
		t.Fatal("control catalog absent")
	}
	_, e = aw.finish()
	must(e)
	must(closeBundles(viewFull))
	badPath := filepath.Join(t.TempDir(), "different-catalog.zs")
	must(os.WriteFile(badPath, bad.Bytes(), 0600))
	empty, ecfg := recipient()
	if _, e = importChanges(ecfg, badPath); e == nil {
		t.Fatal("catalog mismatch admitted")
	}
	if _, e = empty.CaptureAt(end.Series, 0, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal("catalog failure published", e)
	}
	_, e = importChanges(ecfg, full)
	must(e)
	check(empty, end)
	// Divergent destination: same base, local writes; ordinary import refuses,
	// import beside preserves the original branch and creates independent roots.
	local, lcfg := recipient()
	_, e = importChanges(lcfg, first)
	must(e)
	loc, e := local.RecordsRootAt(based[1].ID, 0)
	must(e)
	x, e := local.RecordsCommit(loc.ID, &RecordBatch{Expect: loc.Gen, Ops: []RecordOp{{Op: "put", Key: "local-only", Value: v[3]}}})
	must(e)
	if _, e = importChanges(lcfg, delta); e == nil {
		t.Fatal("divergent import admitted")
	}
	lc, e := local.RecordsRootAt(loc.ID, 0)
	must(e)
	if lc.commit != x.Root.commit {
		t.Fatal("local changed")
	}
	beside, e := importBeside(lcfg, delta)
	must(e)
	if beside.Beside == nil || beside.Beside.Series == end.Series {
		t.Fatal("beside", beside)
	}
	check(local, beside.Beside)
	lc, e = local.RecordsRootAt(loc.ID, 0)
	must(e)
	if lc.commit != x.Root.commit {
		t.Fatal("beside modified local head")
	}
	for _, name := range []string{"typed", "opaque"} {
		mm := find(beside.Beside, name)
		want := find(end, name)
		if mm.ID == want.ID {
			t.Fatal("beside not independent")
		}
		rr, e := local.RecordsRootAt(mm.ID, mm.Generation)
		must(e)
		orig, e := s.RecordsRootAt(want.ID, want.Generation)
		must(e)
		if rr.tree != orig.tree {
			t.Fatal("beside exact tree", name)
		}
	}
	// Version 1 retains old workspace behavior and catalog format.
	legacy, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "legacy", Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: vol.Volume}}}, nil)
	must(e)
	var lb bytes.Buffer
	_, e = s.ExportChanges(legacy.Series, legacy.Generation, 0, true, archGzip, 1, &lb, nil)
	must(e)
	lp := filepath.Join(t.TempDir(), "legacy.zs")
	must(os.WriteFile(lp, lb.Bytes(), 0600))
	view, doc, e := openChanges(lp)
	must(e)
	if doc.Version != changesVersion {
		t.Fatal("legacy changed", doc.Version)
	}
	must(closeBundles(view))
	ld, lcfg2 := recipient()
	_, e = importChanges(lcfg2, lp)
	must(e)
	check(ld, legacy)
	// Missing intermediate source history must refuse before any archive bytes.
	must(s.RecordsDeleteGeneration(roots[0].ID, roots[0].Gen))
	var refused bytes.Buffer
	_, e = s.ExportChanges(end.Series, end.Generation, initial.Generation, false, archGzip, 1, &refused, nil)
	if e == nil || refused.Len() != 0 {
		t.Fatal("missing parent", e, refused.Len())
	}
	t.Logf("actual_sources=%d historical_roots=%d incremental_content=%d full_content=%d incremental_bytes=%d full_bytes=%d exact=true beside=true legacy=true missing_parent=true", len(v), len(roots), ds.Content, fs.Content, ds.FileBytes, fs.FileBytes)
}
