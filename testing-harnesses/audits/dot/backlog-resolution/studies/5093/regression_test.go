package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRecordsViewCut5093(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5093"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	var values [][]byte
	for len(values) < 64 && sc.Scan() {
		values = append(values, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(values) != 64 {
		t.Fatal("actual source count")
	}
	schema := &TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedBinary}, Since: 1}}}
	tr, e := s.TypedCreate(schema, "actual typed data")
	must(e)
	pr, e := s.RecordsCreate("actual opaque records")
	must(e)
	var typed []TypedOp
	var opaque []RecordOp
	for i := 0; i < 32; i++ {
		typed = append(typed, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(values[i])}}})
		opaque = append(opaque, RecordOp{Op: "put", Key: fmt.Sprintf("%04d", i), Value: values[i+32]})
	}
	tw, e := s.TypedCommit(tr.ID, &TypedBatch{Expect: tr.Gen, Ops: typed})
	must(e)
	tr = tw.Root
	pw, e := s.RecordsCommit(pr.ID, &RecordBatch{Expect: pr.Gen, Ops: opaque})
	must(e)
	pr = pw.Root
	vr, e := s.VolumeCreate(4096, VolumeGeometry{})
	must(e)
	w, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
	must(e)
	blob := make([]byte, 4096)
	copy(blob, bytes.Join(values[:8], []byte("\n")))
	_, e = w.WriteAt(blob, 0)
	must(e)
	vr, e = w.Commit()
	must(e)
	must(w.Close())
	q := ViewRequest{Version: 1, View: newUUIDv7(), TTL: 120, Members: []ViewMember{{Name: "typed", Kind: "records", ID: tr.ID}, {Name: "opaque", Kind: "records", ID: pr.ID}, {Name: "disk", Kind: "volume", ID: vr.Volume}}}
	view, e := s.ViewOpen(q, nil)
	must(e)
	if len(view.Members) != 3 || view.Members[0].Path != "" || view.Members[0].Rows != 32 || view.Members[0].Records != tr.Records || view.Members[1].Records != 32 || view.Members[2].Path != "disk.img" || view.Cut == "" {
		t.Fatal("member metadata", view)
	}
	check := func(id string) {
		var i int
		req := TypedScan{Limit: 10, MaxBytes: 1 << 20}
		for {
			m, st, e := s.ViewTypedScan(id, "typed", nil, req, func(row *TypedRow) error {
				if row.Values[0].Uint() != uint64(i) || !bytes.Equal(row.Values[1].B, values[i]) {
					t.Fatalf("typed member original row %d", i)
				}
				i++
				return nil
			})
			must(e)
			if m.Generation != tr.Gen || m.Commitment != view.Members[0].Commitment {
				t.Fatal("typed commitment")
			}
			if st.Next == "" {
				break
			}
			req.After = st.Next
		}
		if i != 32 {
			t.Fatal("typed count")
		}
		i = 0
		req2 := RecordsScan{Limit: 9, Values: true}
		for {
			m, next, e := s.ViewRecordsScan(id, "opaque", nil, req2, func(row Record) error {
				if row.Key != fmt.Sprintf("%04d", i) || !bytes.Equal(row.Value, values[i+32]) {
					t.Fatal("opaque row", i)
				}
				i++
				return nil
			})
			must(e)
			if m.Generation != pr.Gen {
				t.Fatal("opaque gen")
			}
			if next == "" {
				break
			}
			req2.After = next
		}
		if i != 32 {
			t.Fatal("opaque count")
		}
		x, done, e := s.views.use(id, nil)
		must(e)
		defer done()
		if len(x.by) != 1 || x.lease.Version != viewRecordsVersion {
			t.Fatal("file namespace or version")
		}
		if _, e = x.file("typed/0000"); !errors.Is(e, errNoSuchKey) {
			t.Fatal("record exposed as file", e)
		}
		fi, e := x.file("disk.img")
		must(e)
		rd, e := fi.reader(s)
		must(e)
		got := make([]byte, len(blob))
		n, e := rd.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			t.Fatal(e)
		}
		if n != len(blob) || !bytes.Equal(got, blob) {
			t.Fatal("old volume content")
		}
	}
	check(q.View)
	if _, _, e = s.ViewTypedScan(q.View, "typed", &owner{id: "another-owner"}, TypedScan{}, func(*TypedRow) error { return nil }); !errors.Is(e, errNoSuchView) {
		t.Fatal("owner boundary", e)
	}
	if _, _, e = s.ViewTypedScan(q.View, "disk", nil, TypedScan{}, func(*TypedRow) error { return nil }); e == nil {
		t.Fatal("wrong kind")
	}
	bad := ViewRequest{Version: 1, View: newUUIDv7(), Members: []ViewMember{{Name: "wrong", Kind: "records", ID: tr.ID, Generation: tr.Gen, Commitment: fmt.Sprintf("%064x", 1)}}}
	if _, e = s.ViewOpen(bad, nil); e == nil {
		t.Fatal("wrong recorded commitment")
	}
	tw, e = s.TypedCommit(tr.ID, &TypedBatch{Expect: tr.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedUint(0)}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(values[63])}}}}})
	must(e)
	pw, e = s.RecordsCommit(pr.ID, &RecordBatch{Expect: pr.Gen, Ops: []RecordOp{{Op: "put", Key: "0000", Value: values[0]}}})
	must(e)
	w, e = s.VolumeOpenWriter(vr.Volume, vr.Gen)
	must(e)
	_, e = w.WriteAt(bytes.Repeat([]byte{9}, 4096), 0)
	must(e)
	newVol, e := w.Commit()
	must(e)
	must(w.Close())
	if _, e = s.RecordsRetain(tr.ID, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordsRootAt(tr.ID, tr.Gen); e != nil {
		t.Fatal("view failed to pin", e)
	}
	shared, e := s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), From: q.View, TTL: 120, Cut: view.Cut}, nil)
	must(e)
	if shared.Cut != view.Cut || !shared.Shared {
		t.Fatal("shared cut")
	}
	must(s.ViewEnd(q.View, nil))
	check(shared.View)
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	check(shared.View)
	if _, e = s.RecordsRetain(pr.ID, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordsRootAt(pr.ID, pr.Gen); e != nil {
		t.Fatal("restart did not pin", e)
	}
	must(s.ViewEnd(shared.View, nil))
	if _, e = s.RecordsRetain(tr.ID, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordsRootAt(tr.ID, tr.Gen); e == nil {
		t.Fatal("ended view still pins old root")
	}
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "records-cut", Members: []CaptureMember{{Name: "typed", Kind: "records", ID: tr.ID}, {Name: "disk", Kind: "volume", ID: vr.Volume}}}, nil)
	must(e)
	from, e := s.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), TTL: 120, Capture: cap.Series, Generation: cap.Generation}, nil)
	must(e)
	byName := map[string]uint64{}
	for _, m := range from.Members {
		byName[m.Name] = m.Generation
	}
	if byName["typed"] != tw.Root.Gen || byName["disk"] != newVol.Gen {
		t.Fatal("capture cut generations", from)
	}
	_, st, e := s.ViewTypedScan(from.View, "typed", nil, TypedScan{Limit: 1}, func(r *TypedRow) error {
		if !bytes.Equal(r.Values[1].B, values[63]) {
			t.Fatal("capture source")
		}
		return nil
	})
	must(e)
	if st.Rows != 1 {
		t.Fatal(st)
	}
	must(s.ViewEnd(from.View, nil))
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Log("actual typed/opaque/volume cut, share, restart, lifetime retention, capture view, owner/commitment and file namespace controls exact")
}
