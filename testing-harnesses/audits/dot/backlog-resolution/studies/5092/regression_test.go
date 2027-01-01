package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestRecordMergeCLIHelper5092(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5092") != "1" {
		return
	}
	at := slices.Index(os.Args, "--")
	if at < 0 {
		os.Exit(3)
	}
	runRecords(os.Args[at+1:])
	os.Exit(0)
}
func TestRecordMergeCLI5092(t *testing.T) {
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
	raw, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5092"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(raw)
	must(e)
	sc := bufio.NewScanner(z)
	type row struct {
		Filename string `json:"filename"`
		V        uint64 `json:"v"`
	}
	var src []row
	for len(src) < 8 && sc.Scan() {
		var r row
		must(json.Unmarshal(sc.Bytes(), &r))
		src = append(src, r)
	}
	must(sc.Err())
	must(z.Close())
	must(raw.Close())
	if len(src) != 8 {
		t.Fatal("source count")
	}
	x := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "name", Type: TypedType{Kind: TypedText}, Since: 1}}}
	base, e := s.TypedCreate(x, "CLI merge actual source")
	must(e)
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	var seeds, a, b []TypedOp
	for i, r := range src {
		seeds = append(seeds, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(r.V)}, {ID: 3, TypedValue: TypedBytes(r.Filename)}}})
		a = append(a, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(src[(i+1)%len(src)].V + 1)}}})
		b = append(b, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(src[(i+1)%len(src)].Filename + "-changed")}}})
	}
	commit := func(r *RecordsRoot, ops []TypedOp) *RecordsRoot {
		q, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
		must(e)
		return q.Root
	}
	base = commit(base, seeds)
	l, e := s.RecordsFork(base.ID, base.Gen, "ours")
	must(e)
	r, e := s.RecordsFork(base.ID, base.Gen, "theirs")
	must(e)
	l, r = commit(l, a), commit(r, b)
	must(s.Close())
	invoke := func(args ...string) ([]byte, error) {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestRecordMergeCLIHelper5092$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5092=1")
		return cmd.CombinedOutput()
	}
	args := []string{"merge", l.ID, r.ID, "-store", dir, "-gen", strconv.FormatUint(r.Gen, 10), "-expect", strconv.FormatUint(l.Gen, 10)}
	call := func(extra ...string) string {
		out, e := invoke(append(slices.Clone(args), extra...)...)
		if e != nil {
			t.Fatal(string(out), e)
		}
		var v struct{ Status string }
		must(json.Unmarshal(out, &v))
		return v.Status
	}
	if call("-plan") != "conflict" {
		t.Fatal("default conflict")
	}
	if call("-plan", "-independent-fields", "2, 3") != "merged" {
		t.Fatal("explicit plan")
	}
	for _, extra := range [][]string{{"-independent-fields", "0,3"}, {"-independent-fields", "2,2"}, {"-independent-fields", "4294967296"}, {"-independent-fields", "2,3", "-prefer", "ours"}} {
		out, e := invoke(append(slices.Clone(args), extra...)...)
		if e == nil {
			t.Fatal("bad input accepted", extra, string(out))
		}
	}
	if out, e := invoke("show", l.ID, "-store", dir, "-independent-fields", "2"); e == nil {
		t.Fatal("unrelated flag accepted", string(out))
	}
	if call("-independent-fields", "2,3") != "merged" {
		t.Fatal("actual merge")
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	rd, e := s.TypedOpen(l.ID, 0)
	must(e)
	defer rd.Close()
	for i := range src {
		v, ok, e := rd.Get(key(i), nil, false)
		must(e)
		want := src[(i+1)%len(src)]
		if !ok || v.Values[1].Uint() != want.V+1 || string(v.Values[2].B) != want.Filename+"-changed" {
			t.Fatal("actual CLI values", i)
		}
	}
	if rd.rd.root.Gen != l.Gen+1 {
		t.Fatal("plan or errors advanced head")
	}
}
