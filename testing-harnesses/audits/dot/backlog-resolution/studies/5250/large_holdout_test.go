package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func checkActualRange5227(t *testing.T, rd *RecordsReader, phase, store string, rows []row5204) {
	t.Helper()
	startBatch5250 := len(all5234)
	n := len(rows)
	key := func(i int) string {
		if i == n {
			return ""
		}
		return rows[i].Key
	}
	bounds := [][2]string{{"", ""}, {"", "!"}, {"~", ""}, {"!", "!"}, {key(0), key(1)}, {key(n / 2), key(n/2 + 1)}, {key(n - 1), ""}, {key(n / 2), key(n / 2)}, {key(n / 4), key(n/4 + 8)}, {key(n / 2), key(n/2 + 32)}, {key(n / 3), key(n/3 + 64)}, {key(n / 4), key(n * 3 / 4)}, {"bytes/", "bytes0"}, {"cmd/", "cmd0"}, {"src/absent-not-real/", "src/absent-not-real0"}}
	for _, q := range bounds {
		o := RecordsRangeProofOptions{From: q[0], To: q[1]}
		wire, e := rd.ProveRange(o)
		if e != nil {
			t.Fatal(e)
		}
		p, e := VerifyRecordsRangeProof(wire, rd.root.Contents(), o)
		if e != nil {
			t.Fatal(e)
		}
		var want []row5204
		for _, r := range rows {
			if r.Key >= q[0] && (q[1] == "" || r.Key < q[1]) {
				want = append(want, r)
			}
		}
		if len(want) != len(p.Rows) {
			t.Fatal("complete range", q, len(want), len(p.Rows))
		}
		for i, r := range p.Rows {
			if r.Key != want[i].Key || fmt.Sprintf("%x", r.SHA256) != want[i].SHA || r.Size != want[i].Size {
				t.Fatal("exact row metadata")
			}
		}
		if p.ProofBytes != int64(len(wire)) {
			t.Fatal("proof framing")
		}
		o.MaxBytes = int64(len(wire))
		o.MaxNodes = p.Nodes
		if len(want) > 0 {
			o.MaxRows = len(want)
		}
		b, e := rd.ProveRange(o)
		if e != nil || !bytes.Equal(b, wire) {
			t.Fatal("exact resource caps", e)
		}
		if _, e = VerifyRecordsRangeProof(wire, rd.root.Contents(), o); e != nil {
			t.Fatal("exact verify caps", e)
		}
		o.MaxBytes--
		if _, e = rd.ProveRange(o); e == nil {
			t.Fatal("prove byte budget")
		}
		if _, e = VerifyRecordsRangeProof(wire, rd.root.Contents(), o); e == nil {
			t.Fatal("verify byte budget")
		}
		o.MaxBytes = int64(len(wire))
		if p.Nodes > 1 {
			o.MaxNodes = p.Nodes - 1
			if _, e = VerifyRecordsRangeProof(wire, rd.root.Contents(), o); e == nil {
				t.Fatal("node budget")
			}
			o.MaxNodes = p.Nodes
		}
		if len(want) > 1 {
			o.MaxRows = len(want) - 1
			if _, e = VerifyRecordsRangeProof(wire, rd.root.Contents(), o); e == nil {
				t.Fatal("row budget")
			}
			if _, e = rd.ProveRange(o); e == nil {
				t.Fatal("prove row budget")
			}
			o.MaxRows = len(want)
		}
		root := rd.root.Contents()
		root[0] ^= 1
		if _, e = VerifyRecordsRangeProof(wire, root, o); e == nil {
			t.Fatal("wrong root")
		}
		if _, e = VerifyRecordsRangeProof(wire[:len(wire)-1], rd.root.Contents(), o); e == nil {
			t.Fatal("truncated proof")
		}
		bad := slices.Clone(wire)
		bad[len(bad)-1] ^= 1
		if _, e = VerifyRecordsRangeProof(bad, rd.root.Contents(), o); e == nil {
			t.Fatal("mutated proof")
		}
		all5234 = append(all5234, proof5234{raw: slices.Clone(wire), root: rd.root.Contents(), opt: RecordsRangeProofOptions{From: q[0], To: q[1]}})
		t.Logf("actual native proof store=%s phase=%s rows=%d proof=%d nodes=%d outside_rows=%d outside_inline=%d exact=true", store, phase, len(p.Rows), len(wire), p.Nodes, p.OutsideRows, p.OutsideInlineBytes)
	}
	local := all5234[startBatch5250:]
	items := make([]RecordsRangeBatchItem, len(local))
	for i, p := range local {
		items[i] = RecordsRangeBatchItem{rd, p.opt}
	}
	got, e := ProveRecordsRangeProofBatch(items, RecordsRangeBatchLimits{})
	if e != nil {
		t.Fatal("native direct proof batch", e)
	}
	ref, _, e := encode5234(local)
	if e != nil || !bytes.Equal(got, ref) {
		t.Fatal("native direct batch differs", e)
	}
}
func TestRecordsProofCLIHelper5227(t *testing.T) {
	if os.Getenv("ZS_REC_PROOF5227") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
func TestRecordsProofCLI5227(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.RecordsCreate("proof controls")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	wire, e := rd.ProveRange(RecordsRangeProofOptions{})
	if e != nil {
		t.Fatal(e)
	}
	p, e := VerifyRecordsRangeProof(wire, r.Contents(), RecordsRangeProofOptions{})
	if e != nil || len(p.Rows) != 0 || p.Nodes != 0 || len(wire) != 40 {
		t.Fatal("empty root", e, p)
	}
	rd.Close()
	batch := &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("secret adjacent inline")}, {Op: "put", Key: "a\x00b", Value: []byte("x")}, {Op: "put", Key: "a\xff", Value: []byte("y")}, {Op: "put", Key: "z", Value: []byte("later")}}}
	v, e := s.RecordsCommit(r.ID, batch)
	if e != nil {
		t.Fatal(e)
	}
	r = v.Root
	rd, e = s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	o := RecordsRangeProofOptions{Prefix: "a", From: "a\x00b"}
	wire, e = rd.ProveRange(o)
	if e != nil {
		t.Fatal(e)
	}
	p, e = VerifyRecordsRangeProof(wire, r.Contents(), o)
	if e != nil || len(p.Rows) != 2 || p.Rows[0].Key != "a\x00b" || p.Rows[1].Key != "a\xff" || p.OutsideInlineBytes == 0 {
		t.Fatal("binary prefix/disclosure", p, e)
	}
	o = RecordsRangeProofOptions{Prefix: "a", From: "z"}
	wire, e = rd.ProveRange(o)
	if e != nil {
		t.Fatal(e)
	}
	p, e = VerifyRecordsRangeProof(wire, r.Contents(), o)
	if e != nil || len(p.Rows) != 0 {
		t.Fatal("disjoint prefix", p, e)
	}
	if e = rd.Close(); e != nil {
		t.Fatal(e)
	}
	_, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("different")}}})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cli := func(ok bool, args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestRecordsProofCLIHelper5227$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_REC_PROOF5227=1")
		b, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	root := r.Contents()
	rh := hex.EncodeToString(root[:])
	proof := cli(true, "prove-range", r.ID, "-store", dir, "-gen", fmt.Sprint(r.Gen), "-root-sha", rh, "-prefix", "a")
	path := filepath.Join(t.TempDir(), "proof")
	if e = os.WriteFile(path, proof, 0600); e != nil {
		t.Fatal(e)
	}
	b := cli(true, "verify-range", path, "-root-sha", rh, "-prefix", "a")
	var got []Record
	dec := json.NewDecoder(bytes.NewReader(b))
	for dec.More() {
		var row Record
		if e = dec.Decode(&row); e != nil {
			t.Fatal(e)
		}
		got = append(got, row)
	}
	if len(got) != 3 || got[0].Key != "a" || got[1].Key != "a\x00b" || got[2].Key != "a\xff" {
		t.Fatal("CLI metadata", got)
	}
	cli(false, "verify-range", path)
	cli(false, "prove-range", r.ID, "-store", dir, "-gen", fmt.Sprint(r.Gen), "-root-sha", fmt.Sprintf("%064x", 1))
	cli(false, "prove-range", r.ID, "-endpoint", "http://127.0.0.1:1")
	cli(false, "verify-range", path, "-root-sha", rh, "-prefix", "a", "-max-rows", "1")
}
