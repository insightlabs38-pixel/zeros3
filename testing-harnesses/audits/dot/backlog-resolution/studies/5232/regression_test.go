package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecordRangeActual5232(t *testing.T) {
	root := os.Getenv("ZS_ROOT5232")
	src := os.Getenv("ZS_GO_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	dir := s.root
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(filepath.Join(root, "studies/5224/out/source.json"))
	must(e)
	var pins []struct {
		Path, SHA256 string
		Bytes        int
	}
	must(json.Unmarshal(raw, &pins))
	if len(pins) != 5 {
		t.Fatal("pin inventory")
	}
	r, e := s.RecordsCreate("actual range candidate")
	must(e)
	batch := &RecordBatch{Expect: r.Gen}
	bodies := map[string][]byte{"inline": []byte("inline-value"), "empty": []byte{}}
	for _, x := range pins {
		b, e := os.ReadFile(filepath.Join(src, x.Path))
		must(e)
		if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
			t.Fatal("fixture pin")
		}
		bodies[x.Path] = b
	}
	var keys []string
	for k := range bodies {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: bodies[k]})
	}
	v, e := s.RecordsCommit(r.ID, batch)
	must(e)
	r = v.Root
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	must(e)
	for _, k := range keys {
		b := bodies[k]
		size := int64(len(b))
		q := [][2]int64{{0, size}, {size, 0}}
		if size > int64(recInlineMax) {
			val, ok, e := rd.row(k)
			must(e)
			if !ok || len(val.chunks) < 2 {
				t.Fatal("source multi chunk")
			}
			q = append(q, [2]int64{0, 4096}, [2]int64{size / 2, 4096}, [2]int64{size - 4096, 4096}, [2]int64{val.chunks[0].n - 7, 17}, [2]int64{size / 3, 65536})
		}
		for _, x := range q {
			off, n := x[0], x[1]
			data, p, e := rd.GetRange(k, off, n)
			must(e)
			if !bytes.Equal(data, b[off:off+n]) || p.Record.Key != k || p.Record.Size != size || p.Record.SHA256 != sha256.Sum256(b) || p.SelectedSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) || p.Offset != off || p.Length != n || p.RootCommitment != fmt.Sprintf("%x", r.commit) || p.Generation != r.Gen || p.WholeValueVerified != (size <= int64(recInlineMax) || off == 0 && n == size) {
				t.Fatal("exact range metadata", k, x, p)
			}
			if size > int64(recInlineMax) && n > 0 && p.VerifiedChunkBytes < n {
				t.Fatal("chunk byte charge")
			}
			if size > int64(recInlineMax) && n == 0 && (p.VerifiedChunkBytes != 0 || p.VerifiedChunks != 0) {
				t.Fatal("zero range I/O")
			}
		}
		t.Logf("actual native range %s bytes=%d queries=%d exact", k, size, len(q))
	}
	key := pins[0].Path
	size := int64(len(bodies[key]))
	for _, q := range [][2]int64{{-1, 1}, {0, -1}, {size + 1, 0}, {size, 1}} {
		if b, p, e := rd.GetRange(key, q[0], q[1]); e == nil || b != nil || p != nil {
			t.Fatal("invalid bounds", q)
		}
	}
	if b, p, e := rd.GetRange("absent", 0, 0); e == nil || b != nil || p != nil {
		t.Fatal("missing")
	}
	_, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: key, Value: []byte("new")}}})
	must(e)
	got, _, e := rd.GetRange(key, 100, 4096)
	must(e)
	if !bytes.Equal(got, bodies[key][100:4196]) {
		t.Fatal("old generation")
	}
	must(rd.Close())
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	rd, e = s.RecordsOpen(r.ID, r.Gen)
	must(e)
	defer rd.Close()
	got, _, e = rd.GetRange(key, 100, 4096)
	must(e)
	if !bytes.Equal(got, bodies[key][100:4196]) {
		t.Fatal("reopen")
	}
}
func TestRecordRangeCLIHelper5232(t *testing.T) {
	if os.Getenv("ZS_RANGE5232") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
func TestRecordRangeCLI5232(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.RecordsCreate("local range CLI")
	if e != nil {
		t.Fatal(e)
	}
	data := bytes.Repeat([]byte("0123456789"), 20000)
	v, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "x", Value: data}}})
	if e != nil {
		t.Fatal(e)
	}
	r = v.Root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cli := func(ok bool, args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestRecordRangeCLIHelper5232$", "--", "get-range", r.ID, "x"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_RANGE5232=1")
		b, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	got := cli(true, "-store", dir, "-gen", fmt.Sprint(r.Gen), "-offset", "11", "-length", "23")
	if !bytes.Equal(got, data[11:34]) {
		t.Fatal("CLI exact")
	}
	b := cli(true, "-store", dir, "-offset", "11", "-length", "23", "-receipt")
	var p RecordValueRangeReceipt
	if e = json.Unmarshal(b, &p); e != nil || p.WholeValueVerified || p.Offset != 11 || p.Length != 23 || p.SelectedSHA256 != fmt.Sprintf("%x", sha256.Sum256(data[11:34])) {
		t.Fatal("CLI receipt", e, p)
	}
	cli(false, "-store", dir, "-length", "-1")
	cli(false, "-store", dir, "-offset", "200001", "-length", "0")
	cli(false, "-endpoint", "http://127.0.0.1:1", "-length", "1")
}
