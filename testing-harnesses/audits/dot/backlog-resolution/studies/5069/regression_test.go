package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRecordIncrementalPriorRow5069(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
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
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	raw, e := os.ReadFile(os.Getenv("ZS_TRANSFER5069"))
	must(e)
	must(json.Unmarshal(raw, &inv))
	wanted := map[string]bool{"cmd/compile/internal/ssa/opGen.go": true, "cmd/compile/internal/ssa/rewrite386.go": true, "cmd/compile/internal/ssa/_gen/simdAMD64ops.go": true, "cmd/cgo/gcc.go": true}
	data := map[string][]byte{}
	for _, row := range inv {
		if !wanted[row.Name] {
			continue
		}
		v, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", row.Name))
		must(e)
		sum := sha256.Sum256(v)
		if len(v) != row.Bytes || hex.EncodeToString(sum[:]) != row.SHA256 {
			t.Fatal("source pin")
		}
		data[row.Name] = v
	}
	if len(data) != len(wanted) {
		t.Fatal("missing actual source")
	}
	root, e := s.RecordsCreate("exact prior row chunk reuse")
	must(e)
	batch := RecordBatch{Expect: root.Gen}
	for _, k := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go", "cmd/cgo/gcc.go"} {
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: data[k]})
	}
	c, e := s.RecordsCommit(root.ID, &batch)
	must(e)
	root = c.Root
	initialGen := root.Gen
	var middle *RecordsRoot
	var base, stockBase bytes.Buffer
	x, e := s.RecordsExport(&base, root.ID, 0, root.Gen)
	must(e)
	y, e := s.recordsExportStock5069(&stockBase, root.ID, 0, root.Gen)
	must(e)
	if !bytes.Equal(base.Bytes(), stockBase.Bytes()) || x.Bytes != y.Bytes {
		t.Fatal("full base changed")
	}
	_, e = a.RecordsImport(bytes.NewReader(base.Bytes()), false)
	must(e)
	_, e = b.RecordsImport(bytes.NewReader(base.Bytes()), false)
	must(e)
	changed := map[string][]byte{}
	for k, v := range data {
		q := bytes.Clone(v)
		q[len(q)/2] ^= 1
		changed[k] = q
	}
	names := []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"}
	for phase, values := range []map[string][]byte{changed, data} {
		prev := root.Gen
		batch = RecordBatch{Expect: prev}
		for _, k := range names {
			batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: values[k]})
		}
		if phase == 0 {
			batch.Ops = append(batch.Ops, RecordOp{Op: "delete", Key: "cmd/cgo/gcc.go"}, RecordOp{Op: "put", Key: "alias", Value: data["cmd/cgo/gcc.go"]})
		} else {
			batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: "cmd/cgo/gcc.go", Value: data["cmd/cgo/gcc.go"]}, RecordOp{Op: "delete", Key: "alias"})
		}
		c, e = s.RecordsCommit(root.ID, &batch)
		must(e)
		root = c.Root
		if phase == 0 {
			middle = root
		}
		var old, new bytes.Buffer
		os, e := s.recordsExportStock5069(&old, root.ID, prev, root.Gen)
		must(e)
		ns, e := s.RecordsExport(&new, root.ID, prev, root.Gen)
		must(e)
		if ns.ChunkBytes >= os.ChunkBytes || ns.Bytes >= os.Bytes || ns.NodeBytes != os.NodeBytes {
			t.Fatal("no expected gain/exact nodes", os, ns)
		}
		ar, e := a.RecordsImport(bytes.NewReader(old.Bytes()), false)
		must(e)
		br, e := b.RecordsImport(bytes.NewReader(new.Bytes()), false)
		must(e)
		if ar.Head.commit != root.commit || br.Head.commit != root.commit {
			t.Fatal("root mismatch")
		}
		for _, z := range []*Store{a, b} {
			v, e := z.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v)
			}
		}
		t.Logf("phase=%d stock_wire=%d candidate_wire=%d stock_chunk=%d candidate_chunk=%d exact_nodes=%d root=%x", phase, os.Bytes, ns.Bytes, os.ChunkBytes, ns.ChunkBytes, ns.NodeBytes, root.commit)
	}
	// One export spanning both retained changes must preserve every
	// intermediate generation even when prior known chunks were supplied by
	// the first change rather than the base.
	var om, nm bytes.Buffer
	os2, e := s.recordsExportStock5069(&om, root.ID, initialGen, root.Gen)
	must(e)
	ns2, e := s.RecordsExport(&nm, root.ID, initialGen, root.Gen)
	must(e)
	if ns2.Bytes >= os2.Bytes || ns2.NodeBytes != os2.NodeBytes {
		t.Fatal("multi export economics", os2, ns2)
	}
	multi, e := OpenStore(t.TempDir())
	must(e)
	defer multi.Close()
	_, e = multi.RecordsImport(bytes.NewReader(base.Bytes()), false)
	must(e)
	mr, e := multi.RecordsImport(bytes.NewReader(nm.Bytes()), false)
	must(e)
	mid, e := multi.RecordsRootAt(root.ID, middle.Gen)
	must(e)
	if mr.Head.commit != root.commit || mid.commit != middle.commit {
		t.Fatal("intermediate root changed")
	}
	v, e := multi.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Logf("multi stock_wire=%d candidate_wire=%d stock_chunk=%d candidate_chunk=%d exact_nodes=%d", os2.Bytes, ns2.Bytes, os2.ChunkBytes, ns2.ChunkBytes, ns2.NodeBytes)
	var oldFull, newFull bytes.Buffer
	_, e = s.recordsExportStock5069(&oldFull, root.ID, 0, root.Gen)
	must(e)
	_, e = s.RecordsExport(&newFull, root.ID, 0, root.Gen)
	must(e)
	if !bytes.Equal(oldFull.Bytes(), newFull.Bytes()) {
		t.Fatal("full export wire changed")
	}
}
