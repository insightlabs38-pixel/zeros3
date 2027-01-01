package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type limitedExport5141 struct {
	b    bytes.Buffer
	left int
}

func (w *limitedExport5141) Write(p []byte) (int, error) {
	if len(p) > w.left {
		n, _ := w.b.Write(p[:w.left])
		w.left = 0
		return n, io.ErrShortWrite
	}
	n, e := w.b.Write(p)
	w.left -= n
	return n, e
}
func TestNativeBoundedRecordExport5141(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "payload", Type: TypedType{Kind: TypedBinary}, Since: 1}}}
	head, e := s.TypedCreate(schema, "actual bounded export history")
	must(e)
	var source [2][][]byte
	key := func(f, i int) []TypedValue { return []TypedValue{TypedUint(uint64(f)), TypedUint(uint64(i))} }
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5141"), path))
		must(e)
		z, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(z)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		b := TypedBatch{Expect: head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for sc.Scan() {
			v := bytes.Clone(sc.Bytes())
			i := len(source[fam])
			source[fam] = append(source[fam], v)
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(fam, i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
			if len(b.Ops) == 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(z.Close())
		must(f.Close())
		flush()
	}
	if len(source[0]) != 16000 || len(source[1]) != 21559 {
		t.Fatal("actual source")
	}
	base := head
	var cuts []*RecordsRoot
	for phase := 0; phase < 3; phase++ {
		b := TypedBatch{Expect: head.Gen}
		n := 20
		if phase == 1 {
			n = 2048
		}
		for i := 0; i < n; i++ {
			ix := i*29 + 17
			if phase == 1 {
				ix = i + 5000
			}
			v := source[1][(ix+13)%len(source[1])]
			b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(0, ix), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
		}
		if phase == 2 {
			for i := 0; i < 10; i++ {
				b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: key(1, i)}, TypedOp{Op: "put", Key: key(1, len(source[1])+i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(source[0][i])}}})
			}
			big := bytes.Join(source[0][:128], []byte("\n"))
			b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(0, 0), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(big)}}})
		}
		r, e := s.TypedCommit(head.ID, &b)
		must(e)
		head = r.Root
		cuts = append(cuts, head)
	}
	type testCase struct {
		name      string
		base, gen uint64
	}
	cases := []testCase{{"full-initial", 0, base.Gen}, {"sparse", base.Gen, cuts[0].Gen}, {"dense", cuts[0].Gen, cuts[1].Gen}, {"delete-insert-large", cuts[1].Gen, cuts[2].Gen}, {"retained-family", base.Gen, head.Gen}}
	for _, c := range cases {
		var oldHash [32]byte
		var oldStats *RecordsExportStats
		for cycle := 0; cycle < 2; cycle++ {
			for j := 0; j < 2; j++ {
				alt := (j+cycle)%2 == 1
				h := sha256.New()
				var m1, m2 runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m1)
				start := time.Now()
				var st *RecordsExportStats
				var e error
				if alt {
					st, e = s.RecordsExport(h, head.ID, c.base, c.gen)
				} else {
					st, e = s.recordsExportStock5141(h, head.ID, c.base, c.gen)
				}
				must(e)
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m2)
				sum := [32]byte(h.Sum(nil))
				if oldStats == nil {
					oldStats = st
					oldHash = sum
				} else if oldHash != sum || !reflect.DeepEqual(oldStats, st) {
					t.Fatal("wire or stats changed", c, alt, hex.EncodeToString(sum[:]), st, oldStats)
				}
				t.Logf("case=%s cycle=%d streamed=%t bytes=%d nodes=%d chunks=%d alloc=%d elapsed=%s sha=%x", c.name, cycle, alt, st.Bytes, st.Nodes, st.Chunks, m2.TotalAlloc-m1.TotalAlloc, elapsed, sum)
			}
		}
	}
	// Actual full base import, incomplete streamed delta rejection, exact
	// retained generations and final full deep proof.
	d, e := OpenStore(t.TempDir())
	must(e)
	defer d.Close()
	var b bytes.Buffer
	_, e = s.RecordsExport(&b, head.ID, 0, base.Gen)
	must(e)
	_, e = d.RecordsImport(bytes.NewReader(b.Bytes()), false)
	must(e)
	b.Reset()
	bad := &limitedExport5141{left: 4096}
	if _, e = s.RecordsExport(bad, head.ID, base.Gen, head.Gen); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal("writer fault", e)
	}
	if _, e = d.RecordsImport(bytes.NewReader(bad.b.Bytes()), false); e == nil {
		t.Fatal("incomplete export accepted")
	}
	q, e := d.RecordsRootAt(head.ID, 0)
	must(e)
	if q.commit != base.commit {
		t.Fatal("incomplete export advanced destination")
	}
	_, e = s.RecordsExport(&b, head.ID, base.Gen, head.Gen)
	must(e)
	_, e = d.RecordsImport(bytes.NewReader(b.Bytes()), false)
	must(e)
	for _, root := range append([]*RecordsRoot{base}, cuts...) {
		q, e := d.RecordsRootAt(head.ID, root.Gen)
		must(e)
		if q.commit != root.commit {
			t.Fatal("history root changed")
		}
	}
	a, e := s.TypedOpen(head.ID, head.Gen)
	must(e)
	defer a.Close()
	z, e := d.TypedOpen(head.ID, head.Gen)
	must(e)
	defer z.Close()
	digest := func(r *TypedReader) [32]byte {
		h := sha256.New()
		st, e := r.Scan(TypedScan{Fields: []string{"family", "id", "payload"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
			h.Write(binary.AppendUvarint(nil, uint64(len(row.Tuple()))))
			h.Write([]byte(row.Tuple()))
			h.Write(binary.AppendUvarint(nil, uint64(len(row.Values[2].B))))
			h.Write(row.Values[2].B)
			return nil
		})
		must(e)
		if st.Next != "" {
			t.Fatal("scan incomplete")
		}
		return [32]byte(h.Sum(nil))
	}
	if digest(a) != digest(z) {
		t.Fatal("import value identity")
	}
	v, e := d.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	// Ordinary RecordsDiff remains untouched, small opaque key controls.
	o, e := s.RecordsCreate("opaque export control")
	must(e)
	r, e := s.RecordsCommit(o.ID, &RecordBatch{Expect: o.Gen, Ops: []RecordOp{{Op: "put", Key: "\x00a", Value: source[0][0]}, {Op: "put", Key: "\x00b", Value: source[0][1]}}})
	must(e)
	r2, e := s.RecordsCommit(o.ID, &RecordBatch{Expect: r.Root.Gen, Ops: []RecordOp{{Op: "delete", Key: "\x00a"}, {Op: "put", Key: "\xff", Value: source[1][0]}}})
	must(e)
	var x, y bytes.Buffer
	_, e = s.recordsExportStock5141(&x, o.ID, r.Root.Gen, r2.Root.Gen)
	must(e)
	_, e = s.RecordsExport(&y, o.ID, r.Root.Gen, r2.Root.Gen)
	must(e)
	if !bytes.Equal(x.Bytes(), y.Bytes()) {
		t.Fatal("opaque control")
	}
}
func (s *Store) recordsExportStock5141(w io.Writer, id string, base, gen uint64) (*RecordsExportStats, error) {
	gens, err := s.RecordsGenerations(id)
	if err != nil {
		return nil, err
	}
	if gen == 0 {
		gen = gens[len(gens)-1]
	}
	if base >= gen || !slices.Contains(gens, gen) || base != 0 && !slices.Contains(gens, base) {
		return nil, fmt.Errorf("%w: the generations are not retained, or the base is not before the last", errRecords)
	}
	var readers []*RecordsReader
	defer func() {
		for _, rd := range readers {
			rd.Close()
		}
	}()
	open := func(g uint64) (*RecordsReader, error) {
		rd, err := s.RecordsOpen(id, g)
		if err == nil {
			readers = append(readers, rd)
		}
		return rd, err
	}
	st := &RecordsExportStats{Head: RecordsExportHead{Version: recAPIVersion, ID: id, Base: base}}
	seen := map[[32]byte]bool{} // nodes and chunks the file holds, or the base names
	if base != 0 {
		rd, err := open(base)
		if err != nil {
			return nil, err
		}
		st.Head.BaseCommit = hex.EncodeToString(rd.root.commit[:])
		if err := s.recNames(rd.root.tree, seen, false, false, nil); err != nil {
			return nil, err
		}
	}
	var roots []*RecordsRoot
	for _, g := range gens {
		if g > base && g <= gen {
			rd, err := open(g)
			if err != nil {
				return nil, err
			}
			roots = append(roots, rd.root)
			st.Head.Generations = append(st.Head.Generations, g)
		}
	}
	defer s.beginRead()()
	x := &recExportWriter{w: w, h: sha256.New()}
	head, _ := json.Marshal(st.Head)
	x.write([]byte(recExportMagic))
	x.write(append(head, '\n'))
	emit := func(kind byte, sum [32]byte, b []byte) {
		x.entry(kind, sum, b)
		if kind == recExNode {
			st.Nodes++
			st.NodeBytes += int64(len(b))
		} else {
			st.Chunks++
			st.ChunkBytes += int64(len(b))
		}
	}
	prev := volRef{}
	if base != 0 {
		prev = readers[0].root.tree
	}
	for _, r := range roots {
		// A chunk the generation before names is in the file or the base already; the others are in records it changed.
		// With nothing before it, the walk itself gives the chunks of every leaf.
		if prev.n > 0 {
			err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, _, y []byte) error {
				return s.recChunks(y, seen, func(c chunkSum, b []byte) { emit(recExChunk, c.sum, b) })
			})
			if err != nil {
				return nil, err
			}
		}
		if err := s.recNames(r.tree, seen, true, prev.n == 0, emit); err != nil {
			return nil, err
		}
		x.entry(recExRoot, r.commit, r.raw)
		prev = r.tree
	}
	if x.err != nil {
		return nil, x.err
	}
	x.write([]byte(recExportEnd))
	x.write(x.h.Sum(nil))
	st.Bytes = x.n
	return st, x.err
}
