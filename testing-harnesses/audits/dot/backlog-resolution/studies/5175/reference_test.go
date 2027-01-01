package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestNativeCompactRecords5175(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	rt, e := s.RecordsCreate("catalog wire actual SQLite")
	must(e)
	readBatch := func(label string) *RecordsRoot {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5175"), "fixtures/sqlite5003", label+".jsonl.gz"))
		must(e)
		g, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(g)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		var ops []RecordOp
		for sc.Scan() {
			var x struct {
				Key   string
				Value *string
			}
			must(json.Unmarshal(sc.Bytes(), &x))
			op := RecordOp{Op: "delete", Key: x.Key}
			if x.Value != nil {
				op.Op = "put"
				op.Value = []byte(*x.Value)
			}
			ops = append(ops, op)
		}
		must(sc.Err())
		must(g.Close())
		must(f.Close())
		v, e := s.RecordsCommit(rt.ID, &RecordBatch{Expect: rt.Gen, Ops: ops})
		must(e)
		rt = v.Root
		return rt
	}
	first := readBatch("base")
	settled := readBatch("settled")
	vf, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5175"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	vg, e := gzip.NewReader(vf)
	must(e)
	sc := bufio.NewScanner(vg)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 3, Name: "vector", Type: TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: 64}, Since: 1}}}
	typed, e := s.TypedCreate(schema, "catalog wire actual typed vectors")
	must(e)
	var ops []TypedOp
	for i := 0; i < 4096 && sc.Scan(); i++ {
		b := bytes.Clone(sc.Bytes())
		var bins [64]uint32
		for _, v := range b {
			bins[int(v)&63]++
		}
		var vec []byte
		for _, n := range bins {
			vec = binary.LittleEndian.AppendUint32(vec, math.Float32bits(float32(n)))
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(b)}, {ID: 3, TypedValue: TypedBytes(vec)}}})
	}
	must(sc.Err())
	must(vg.Close())
	must(vf.Close())
	if len(ops) != 4096 {
		t.Fatal(len(ops))
	}
	tr, e := s.TypedCommit(typed.ID, &TypedBatch{Expect: typed.Gen, Ops: ops})
	must(e)
	typed = tr.Root
	empty, e := s.RecordsCreate("empty native catalogue")
	must(e)
	for _, r := range []struct {
		name string
		root *RecordsRoot
	}{{"sqlite-base", first}, {"sqlite-settled", settled}, {"typed-vector", typed}, {"empty", empty}} {
		for _, codec := range []uint8{archLZMA, archGzip} {
			roots := []archiveRoot{{Kind: "records", ID: r.root.ID, Generation: r.root.Gen}}
			var normal, compact bytes.Buffer
			start := time.Now()
			old, e := writeArchive(s, nil, roots, &normal, archiveOptions{codec: codec, workers: 2})
			must(e)
			oldWall := time.Since(start)
			start = time.Now()
			now, e := writeArchive(s, nil, roots, &compact, archiveOptions{codec: codec, workers: 2, compactRecords: true})
			must(e)
			newWall := time.Since(start)
			if old.Roots[0].ID != now.Roots[0].ID || old.Roots[0].Generation != now.Roots[0].Generation {
				t.Fatal("root identity")
			}
			dir := t.TempDir()
			file := filepath.Join(dir, "compact.tar")
			stock := filepath.Join(dir, "normal.tar")
			must(os.WriteFile(file, compact.Bytes(), 0600))
			must(os.WriteFile(stock, normal.Bytes(), 0600))
			start = time.Now()
			v, e := verifyArchives([]string{file})
			must(e)
			verifyWall := time.Since(start)
			if len(v) != 1 || v[0].Status != "verified" {
				t.Fatal(v)
			}
			_, e = verifyArchives([]string{stock})
			must(e)
			a, e := openBundles([]string{file}, false)
			must(e)
			if len(a.bundles.archives) != 1 || !slices.Contains(a.bundles.archives[0].hdr.Features, archiveCompactRecords) {
				t.Fatal("feature")
			}
			derivedBytes := a.bundles.derived.at
			derivedNodes := len(a.bundles.derived.spans)
			spool := a.bundles.derived.f.Name()
			if r.root.Records > 0 && derivedNodes == 0 {
				t.Fatal("no metadata reconstructed")
			}
			source, e := s.RecordsOpen(r.root.ID, r.root.Gen)
			must(e)
			actual, e := a.RecordsOpen(r.root.ID, r.root.Gen)
			must(e)
			compare := func(x, y *RecordsReader) {
				if x.root.commit != y.root.commit || !bytes.Equal(x.root.raw, y.root.raw) {
					t.Fatal("commitment")
				}
				u, w := x.view.iter(""), y.view.iter("")
				var n int64
				for u.next() {
					if !w.next() || u.key != w.key || !bytes.Equal(u.val, w.val) {
						t.Fatal("record mismatch", u.key)
					}
					n++
				}
				if w.next() || n != r.root.Records {
					t.Fatal("record count")
				}
				must(u.err())
				must(w.err())
			}
			compare(source, actual)
			must(actual.Close())
			dst, e := OpenStore(t.TempDir())
			must(e)
			start = time.Now()
			result, e := dst.importArchives(a, nil)
			must(e)
			importWall := time.Since(start)
			if len(result.Imported) != 1 {
				t.Fatal("import", result)
			}
			got, e := dst.RecordsOpen(r.root.ID, r.root.Gen)
			must(e)
			compare(source, got)
			must(got.Close())
			present, e := dst.importArchives(a, nil)
			must(e)
			if len(present.Present) != 1 {
				t.Fatal("reimport")
			}
			must(dst.Close())
			must(source.Close())
			must(closeBundles(a))
			if _, e = os.Stat(spool); !os.IsNotExist(e) {
				t.Fatal("spool retained", e)
			}
			var unchanged bytes.Buffer
			_, e = writeArchive(s, nil, roots, &unchanged, archiveOptions{codec: codec, workers: 2})
			must(e)
			if !bytes.Equal(normal.Bytes(), unchanged.Bytes()) {
				t.Fatal("ordinary output changed")
			}
			if r.root.Records > 0 && compact.Len() >= normal.Len() {
				t.Fatal("no compact gain")
			}
			t.Logf("name=%s codec=%d records=%d old=%d compact=%d derived=%d nodes=%d write_old_ms=%v write_compact_ms=%v verify_ms=%v import_ms=%v exact=true", r.name, codec, r.root.Records, normal.Len(), compact.Len(), derivedBytes, derivedNodes, oldWall, newWall, verifyWall, importWall)
			// Existing ordinary output and compact root may be opened together.
			if r.name == "sqlite-base" && codec == archGzip {
				mixed, e := openBundles([]string{stock, file}, false)
				must(e)
				must(closeBundles(mixed))
			}
		}
	}
	var sink bytes.Buffer
	_, e = writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: first.ID, Generation: first.Gen}, {Kind: "records", ID: settled.ID, Generation: settled.Gen}}, &sink, archiveOptions{codec: archGzip, compactRecords: true})
	if e == nil || sink.Len() != 0 {
		t.Fatal("multi-root included in unsupported mode")
	}
	_ = fmt.Sprint(sha256.Size, io.EOF)
}
