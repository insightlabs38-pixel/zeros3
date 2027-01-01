package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type derivedShard5133 struct {
	Name         string
	Start, Count int
	SHA          string
}
type derivedReceipt5133 struct {
	Version            int
	Operator           string
	Source             string
	Generation         uint64
	Commitment, Schema string
	FieldIDs           []uint32
	Shards             []derivedShard5133
}

func TestTypedDerivedRootPublication5133(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "name", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "actual derived outputs")
	must(e)
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5133"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var sizes []uint64
	var names []string
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	batch := TypedBatch{Expect: head.Gen}
	flush := func() {
		if len(batch.Ops) == 0 {
			return
		}
		q, e := s.TypedCommit(head.ID, &batch)
		must(e)
		head = q.Root
		batch = TypedBatch{Expect: head.Gen}
	}
	for sc.Scan() {
		var v struct {
			V        uint64
			Filename string
		}
		must(json.Unmarshal(sc.Bytes(), &v))
		i := len(sizes)
		sizes = append(sizes, v.V)
		names = append(names, v.Filename)
		batch.Ops = append(batch.Ops, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(v.V)}, {ID: 3, TypedValue: TypedBytes(v.Filename)}}})
		if len(batch.Ops) == 2048 {
			flush()
		}
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	flush()
	if len(sizes) != 21559 {
		t.Fatal(len(sizes))
	}
	out, e := s.FileTreeCreate()
	must(e)
	series := newUUIDv7()
	expectedFile := func(start, end int, ss []uint64) []byte {
		p := []byte("NPROJ1")
		for i := start; i < end; i++ {
			p = binary.LittleEndian.AppendUint64(p, uint64(i))
			p = binary.LittleEndian.AppendUint64(p, ss[i])
		}
		return p
	}
	readFile := func(r *FileTreeReader, name string) []byte {
		f, e := r.Open(name)
		must(e)
		b := make([]byte, f.Info.Size)
		n, e := f.ReadAt(b, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if n != len(b) {
			t.Fatal("short artifact", name)
		}
		return b
	}
	var previous map[string]string
	var captures []*CaptureResult
	var sourceRoots []*RecordsRoot
	var outputRoots []*FileTreeRoot
	var history [][]uint64
	commitChange := func(selected bool) {
		b := TypedBatch{Expect: head.Gen}
		for i := 0; i < 20; i++ {
			ix := (i*83 + 17) % len(sizes)
			if selected {
				sizes[ix] = sizes[(ix+13)%len(sizes)] + 1
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(ix), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(sizes[ix])}}})
			} else {
				names[ix] += ".changed"
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(ix), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(names[ix])}}})
			}
		}
		r, e := s.TypedCommit(head.ID, &b)
		must(e)
		head = r.Root
	}
	publish := func(rd *TypedReader, want []uint64, phase int) (*CaptureResult, *FileTreeRoot) {
		// The source reader remains live across output and receipt publication.
		src := rd.Root()
		w, e := s.FileTreeOpen(out.Tree, out.Gen)
		must(e)
		defer w.Close()
		r := derivedReceipt5133{Version: 1, Operator: "test-fixed-id-size-v1", Source: src.ID, Generation: src.Gen, Commitment: hex.EncodeToString(src.commit[:]), Schema: hex.EncodeToString(rd.Schema().hash[:]), FieldIDs: []uint32{1, 2}}
		shards := map[string]string{}
		changed, kept := 0, 0
		var changedBytes int
		start := 0
		var p []byte
		finish := func(end int) {
			if end == start {
				return
			}
			name := fmt.Sprintf("part-%05d.bin", start/512)
			if !bytes.Equal(p, expectedFile(start, end, want)) {
				t.Fatal("independent selected source mismatch", start)
			}
			h := fmt.Sprintf("%x", sha256.Sum256(p))
			r.Shards = append(r.Shards, derivedShard5133{name, start, end - start, h})
			shards[name] = h
			if previous[name] != h {
				must(w.Apply(&FileTreeOp{Op: "put", Path: name, Data: p}))
				changed++
				changedBytes += len(p)
			} else {
				kept++
			}
			start = end
			p = nil
		}
		scan, e := rd.Scan(TypedScan{Fields: []string{"id", "size"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
			i := int(row.Values[0].Uint())
			if i == start {
				p = append(p, "NPROJ1"...)
			}
			if i < start || i >= len(want) {
				return fmt.Errorf("wrong source key")
			}
			p = binary.LittleEndian.AppendUint64(p, uint64(i))
			p = binary.LittleEndian.AppendUint64(p, row.Values[1].Uint())
			if (i+1)%512 == 0 {
				finish(i + 1)
			}
			return nil
		})
		must(e)
		finish(len(want))
		if scan.Rows != len(want) || scan.Next != "" {
			t.Fatal("incomplete projection")
		}
		b, e := json.Marshal(r)
		must(e)
		must(w.Apply(&FileTreeOp{Op: "put", Path: "projection.json", Data: b}))
		newOut, e := w.Commit()
		must(e)
		must(w.Close())
		or, e := s.FileTreeOpenReader(newOut.Tree, newOut.Gen)
		must(e)
		defer or.Close()
		// The ordinary CaptureTake resolves heads, not historical source cuts.
		// Make source A no longer the head after its output is made, and show that
		// a generic capture cannot stand in for the specialized derive publisher.
		if phase == 0 {
			commitChange(false)
			control, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "head-control", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "source", Kind: "records", ID: src.ID, Generation: src.Gen, Commitment: r.Commitment}, {Name: "derived", Kind: "tree", ID: newOut.Tree}}}, nil)
			must(e)
			if control.Members[0].Generation == src.Gen || control.Members[0].Commitment == r.Commitment {
				t.Fatal("head control did not diverge")
			}
			_, e = s.CaptureDelete(control.Series)
			must(e)
		}
		// Follow deriveRun.publish: explicit resolved CaptureRecord while readers
		// hold both roots, using the ordinary native capture-file/tree commit.
		var cat *FileTree
		if phase == 0 {
			cat, e = s.fileTreeNewOnly(series)
		} else {
			cat, e = s.FileTreeOpen(series, uint64(phase))
		}
		must(e)
		defer cat.Close()
		c := CaptureRecord{Format: captureFormat, Version: captureVersion, Name: "derived-projection-test", Series: series, Generation: uint64(phase + 1), Operation: newUUIDv7(), Created: time.Now().UTC(), Declared: "test-only fixed projection receipt", Members: []CaptureMember{
			{Name: "source", Kind: "records", ID: src.ID, Generation: src.Gen, Commitment: r.Commitment, Files: src.Records, Bytes: src.KeyBytes + src.ValueBytes},
			{Name: "derived", Kind: "tree", ID: newOut.Tree, Generation: newOut.Gen, Commitment: hex.EncodeToString(newOut.commit[:]), Made: true, Files: newOut.Counts.Files, Bytes: newOut.Counts.Bytes},
		}}
		for i := range c.Members {
			must(s.captureHas(&c.Members[i]))
		}
		must(c.write(cat))
		_, e = cat.Commit()
		must(e)
		must(cat.Close())
		got, e := s.CaptureAt(series, c.Generation, true)
		must(e)
		if len(got.Missing) != 0 || got.Members[0].Generation != r.Generation || got.Members[0].Commitment != r.Commitment {
			t.Fatal("capture/source receipt mismatch", got)
		}
		previous = shards
		t.Logf("phase=%d source_gen=%d head_gen=%d output_gen=%d rows=%d changed_shards=%d retained_shards=%d changed_payload_bytes=%d source_logical_read_bytes=%d", phase, src.Gen, head.Gen, newOut.Gen, scan.Rows, changed, kept, changedBytes, scan.RowBytes+scan.LargeBytes)
		if phase == 1 && changed != 0 {
			t.Fatal("unselected field edit changed payload")
		}
		if phase == 2 && (changed == 0 || kept == 0) {
			t.Fatal("selected sparse edit lacked both change and reuse")
		}
		return got, newOut
	}
	verify := func(c *CaptureResult, want []uint64) {
		if len(c.Members) != 2 || len(c.Missing) > 0 {
			t.Fatal("incomplete capture")
		}
		src, output := c.Members[0], c.Members[1]
		d, e := s.TypedOpen(src.ID, src.Generation)
		must(e)
		defer d.Close()
		rr, e := s.FileTreeOpenReader(output.ID, output.Generation)
		must(e)
		defer rr.Close()
		var receipt derivedReceipt5133
		must(json.Unmarshal(readFile(rr, "projection.json"), &receipt))
		if receipt.Version != 1 || receipt.Operator != "test-fixed-id-size-v1" || receipt.Source != src.ID || receipt.Generation != src.Generation || receipt.Commitment != src.Commitment || receipt.Schema != hex.EncodeToString(d.Schema().hash[:]) || len(receipt.FieldIDs) != 2 || receipt.FieldIDs[0] != 1 || receipt.FieldIDs[1] != 2 {
			t.Fatal("receipt provenance")
		}
		idx := 0
		scan, e := d.Scan(TypedScan{Fields: []string{"id", "size"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
			if idx >= len(want) || row.Values[0].Uint() != uint64(idx) || row.Values[1].Uint() != want[idx] {
				return fmt.Errorf("retained source mismatch at %d", idx)
			}
			idx++
			return nil
		})
		must(e)
		if idx != len(want) || scan.Next != "" {
			t.Fatal("retained source coverage")
		}
		begin := 0
		for _, sh := range receipt.Shards {
			if sh.Start != begin || sh.Count <= 0 || sh.Start+sh.Count > len(want) {
				t.Fatal("shard coverage")
			}
			b := readFile(rr, sh.Name)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != sh.SHA || !bytes.Equal(b, expectedFile(sh.Start, sh.Start+sh.Count, want)) {
				t.Fatal("artifact mismatch", sh.Name)
			}
			begin += sh.Count
		}
		if begin != len(want) {
			t.Fatal("coverage")
		}
	}
	for phase := 0; phase < 3; phase++ {
		if phase == 2 {
			commitChange(true)
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		sourceRoots = append(sourceRoots, rd.Root())
		history = append(history, append([]uint64(nil), sizes...))
		c, newOut := publish(rd, history[phase], phase)
		must(rd.Close())
		captures = append(captures, c)
		outputRoots = append(outputRoots, newOut)
		out = newOut
		verify(c, history[phase])
	}
	// Actual old roots survive retention after temporary readers are released.
	_, e = s.RecordsRetain(head.ID, 1)
	must(e)
	for i, c := range captures {
		v, e := s.CaptureAt(series, c.Generation, true)
		must(e)
		verify(v, history[i])
	}
	must(s.Close())
	s, e = OpenStore(s.root)
	must(e)
	defer s.Close()
	for i, c := range captures {
		v, e := s.CaptureAt(series, c.Generation, true)
		must(e)
		verify(v, history[i])
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	_, e = s.CapturePrune(series, 1)
	must(e)
	_, e = s.RecordsRetain(head.ID, 1)
	must(e)
	if _, e = s.RecordsRootAt(head.ID, sourceRoots[0].Gen); e == nil {
		t.Fatal("removed receipt still pins old source")
	}
	if _, e = s.FileTreeRootAt(out.Tree, outputRoots[0].Gen); e == nil {
		t.Fatal("removed receipt still pins old output")
	}
	current, e := s.CaptureAt(series, 0, true)
	must(e)
	verify(current, history[2])
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Log("exact historical source capture retained after reopen and cleanup; ordinary head-capture mismatch controlled")
}
