package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type recordValueProof5225 struct {
	path   [][]byte
	chunks [][]byte
}

func proveValue5225(rd *RecordsReader, key string, off, n int64) (recordValueProof5225, error) {
	defer rd.s.beginRead()()
	p := recordValueProof5225{}
	ref := rd.root.tree
	if e := recKeyOK(key); e != nil {
		return p, e
	}
	for ref.n > 0 {
		b, e := rd.s.volLoad(ref, nil)
		if e != nil {
			return p, e
		}
		p.path = append(p.path, b)
		x, e := recMap.parse(b, ref.level)
		if e != nil {
			return p, e
		}
		if x.kids != nil {
			if key < x.keys[0] {
				return p, fmt.Errorf("absent")
			}
			ref = x.kids[x.at(key)]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, key)
		if !ok {
			return p, fmt.Errorf("absent")
		}
		v, e := recDecode(x.vals[at])
		if e != nil {
			return p, e
		}
		if off < 0 || n < 0 || off > v.length() || n > v.length()-off {
			return p, fmt.Errorf("bounds")
		}
		if v.chunked() && n > 0 {
			var pos int64
			for _, c := range v.chunks {
				end := pos + c.n
				if end > off && pos < off+n {
					b, e := rd.s.casReadH(c.sum, nil, nil)
					if e != nil {
						return p, e
					}
					if int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {
						return p, fmt.Errorf("chunk")
					}
					p.chunks = append(p.chunks, b)
				}
				pos = end
				if pos >= off+n {
					break
				}
			}
		}
		return p, nil
	}
	return p, fmt.Errorf("absent")
}
func encodeValue5225(root volRef, p recordValueProof5225) []byte {
	b := append([]byte("NVP1"), root.sum[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.path)))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.chunks)))
	for _, ls := range [][][]byte{p.path, p.chunks} {
		for _, n := range ls {
			b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
			b = append(b, n...)
		}
	}
	return b
}

type valueReceipt5225 struct {
	whole                                                           bool
	rawPage, rawChunk, outsideChunk, outsideLeafInline, outsideRows int64
	valueSHA                                                        [32]byte
}

func verifyValue5225(root volRef, key string, off, n int64, wire []byte, maxBytes, maxParts int) ([]byte, valueReceipt5225, error) {
	bad := fmt.Errorf("invalid record value proof")
	var d valueReceipt5225
	if len(wire) < 44 || len(wire) > maxBytes || maxParts <= 0 || string(wire[:4]) != "NVP1" || !bytes.Equal(wire[4:36], root.sum[:]) || root.n == 0 || root.level == volRunLevel || recKeyOK(key) != nil {
		return nil, d, bad
	}
	paths, chunks := uint64(binary.LittleEndian.Uint32(wire[36:40])), uint64(binary.LittleEndian.Uint32(wire[40:44]))
	if paths == 0 || paths+chunks > uint64(maxParts) || paths+chunks > uint64((len(wire)-44)/4) {
		return nil, d, bad
	}
	wire = wire[44:]
	next := func() ([]byte, error) {
		if len(wire) < 4 {
			return nil, bad
		}
		size := uint64(binary.LittleEndian.Uint32(wire))
		wire = wire[4:]
		if size > uint64(len(wire)) {
			return nil, bad
		}
		b := wire[:size]
		wire = wire[size:]
		return b, nil
	}
	ref := root
	var v recVal
	var low, high string
	found := false
	for i := uint64(0); i < paths; i++ {
		b, e := next()
		if e != nil || len(b) != int(ref.n) || sha256.Sum256(b) != ref.sum || ref.level == volRunLevel {
			return nil, d, bad
		}
		d.rawPage += int64(len(b))
		x, e := recMap.parse(b, ref.level)
		if e != nil || len(x.keys) == 0 || low != "" && x.keys[0] != low || high != "" && x.keys[len(x.keys)-1] >= high {
			return nil, d, bad
		}
		if x.kids != nil {
			if key < x.keys[0] || i+1 == paths {
				return nil, d, bad
			}
			at := x.at(key)
			low = x.keys[at]
			if at+1 < len(x.keys) {
				high = x.keys[at+1]
			}
			ref = x.kids[at]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, key)
		if !ok || i+1 != paths {
			return nil, d, bad
		}
		for j, b := range x.vals {
			val, e := recDecode(b)
			if e != nil {
				return nil, d, bad
			}
			if j == at {
				v = val
				found = true
			} else {
				d.outsideRows++
				if !val.chunked() {
					d.outsideLeafInline += val.length()
				}
			}
		}
	}
	if !found || off < 0 || n < 0 || off > v.length() || n > v.length()-off || n > int64(maxBytes) {
		return nil, d, bad
	}
	d.valueSHA = v.sum()
	if !v.chunked() {
		if chunks != 0 || len(wire) != 0 {
			return nil, d, bad
		}
		d.whole = true
		return bytes.Clone(v.inline[off : off+n]), d, nil
	}
	out := make([]byte, n)
	var pos int64
	var seen uint64
	if n > 0 {
		for _, c := range v.chunks {
			end := pos + c.n
			if end > off && pos < off+n {
				if seen >= chunks {
					return nil, d, bad
				}
				b, e := next()
				if e != nil || int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {
					return nil, d, bad
				}
				a, z := max(pos, off), min(end, off+n)
				copy(out[a-off:z-off], b[a-pos:z-pos])
				d.rawChunk += c.n
				d.outsideChunk += c.n - (z - a)
				seen++
			}
			pos = end
			if pos >= off+n {
				break
			}
		}
	}
	if seen != chunks || len(wire) != 0 {
		return nil, d, bad
	}
	if off == 0 && n == v.length() {
		if sha256.Sum256(out) != v.sha {
			return nil, d, bad
		}
		d.whole = true
	}
	return out, d, nil
}
func TestRecordValueProofActual5243(t *testing.T) {
	src := os.Getenv("ZS_GO_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	p := os.Getenv("ZS_ROOT5225")
	if p == "" {
		p = "/tmp/zs-resume"
	}
	raw, e := os.ReadFile(filepath.Join(p, "studies/5224/out/source.json"))
	must(e)
	var pins []struct {
		Path, SHA256 string
		Bytes        int
	}
	must(json.Unmarshal(raw, &pins))
	bodies := map[string][]byte{"inline": []byte("tiny value"), "empty": []byte{}}
	for _, x := range pins {
		if x.Path != "pkg/tool/linux_amd64/link" && x.Path != "src/internal/trace/traceviewer/static/trace_viewer_full.html" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(src, x.Path))
		must(e)
		if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA256 {
			t.Fatal("fixture pin")
		}
		bodies[x.Path] = b
	}
	if len(bodies) != 4 {
		t.Fatal("fixture coverage")
	}
	r, e := s.RecordsCreate("actual partial record proof")
	must(e)
	batch := &RecordBatch{Expect: r.Gen}
	for _, k := range []string{"inline", "empty", "pkg/tool/linux_amd64/link", "src/internal/trace/traceviewer/static/trace_viewer_full.html"} {
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: bodies[k]})
	}
	// Real neighboring keys and values force a native multi-node root.
	sb, e := os.ReadFile(filepath.Join(p, "studies/5204/out/source.json"))
	must(e)
	// file5204 uses explicit snake-case JSON keys; decode with explicit tags.
	var actual struct {
		Files []struct {
			Path    string `json:"path"`
			NewSHA  string `json:"new_sha"`
			NewSize int    `json:"new_size"`
		} `json:"files"`
	}
	must(json.Unmarshal(sb, &actual))
	if len(actual.Files) != 1024 {
		t.Fatal("neighbor inventory")
	}
	for _, x := range actual.Files {
		b, e := os.ReadFile(filepath.Join(src, "src", filepath.FromSlash(x.Path)))
		must(e)
		if len(b) != x.NewSize || fmt.Sprintf("%x", sha256.Sum256(b)) != x.NewSHA {
			t.Fatal("neighbor pin", x.Path)
		}
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: "source/" + x.Path, Value: b})
	}
	v, e := s.RecordsCommit(r.ID, batch)
	must(e)
	r = v.Root
	if r.tree.level == 0 {
		t.Fatal("actual multilevel root required")
	}
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	must(e)
	defer rd.Close()
	for k, b := range bodies {
		size := int64(len(b))
		qs := [][2]int64{{0, size}, {size, 0}}
		if size > 65536 {
			v, ok, e := rd.row(k)
			must(e)
			if !ok || len(v.chunks) < 2 {
				t.Fatal("chunk geometry")
			}
			qs = append(qs, [2]int64{0, 4096}, [2]int64{size / 2, 4096}, [2]int64{size - 4096, 4096}, [2]int64{v.chunks[0].n - 5, 19}, [2]int64{size / 3, 65536})
		}
		for _, q := range qs {
			proof, e := proveValue5225(rd, k, q[0], q[1])
			must(e)
			wire := encodeValue5225(r.tree, proof)
			got, d, e := verifyValue5225(r.tree, k, q[0], q[1], wire, len(wire), len(proof.path)+len(proof.chunks))
			must(e)
			if !bytes.Equal(got, b[q[0]:q[0]+q[1]]) || d.valueSHA != sha256.Sum256(b) || d.whole != (size <= int64(recInlineMax) || q[0] == 0 && q[1] == size) {
				t.Fatal("exact range/proof scope", k, q, d)
			}
			wrong := r.tree
			wrong.sum[0] ^= 1
			if _, _, e = verifyValue5225(wrong, k, q[0], q[1], wire, len(wire), 10000); e == nil {
				t.Fatal("wrong root")
			}
			if _, _, e = verifyValue5225(r.tree, "nonexistent", q[0], q[1], wire, len(wire), 10000); e == nil {
				t.Fatal("wrong absent key")
			}
			if _, _, e = verifyValue5225(r.tree, k, q[0], q[1], wire, len(wire)-1, 10000); e == nil {
				t.Fatal("budget")
			}
			if _, _, e = verifyValue5225(r.tree, k, q[0], q[1], append(slices.Clone(wire), 0), len(wire)+1, 10000); e == nil {
				t.Fatal("trailing")
			}
			bad := slices.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, _, e = verifyValue5225(r.tree, k, q[0], q[1], bad, len(bad), 10000); e == nil {
				t.Fatal("modified")
			}
			if len(proof.chunks) > 0 {
				bad := proof
				bad.chunks = slices.Clone(proof.chunks[:len(proof.chunks)-1])
				if _, _, e = verifyValue5225(r.tree, k, q[0], q[1], encodeValue5225(r.tree, bad), len(wire), 10000); e == nil {
					t.Fatal("missing chunk")
				}
				bad = proof
				bad.chunks = append(slices.Clone(proof.chunks), proof.chunks[0])
				if _, _, e = verifyValue5225(r.tree, k, q[0], q[1], encodeValue5225(r.tree, bad), 2*len(wire), 10000); e == nil {
					t.Fatal("extra chunk")
				}
			}
			o := RecordValueProofOptions{Offset: q[0], Length: q[1], MaxProofBytes: int64(len(wire)), MaxParts: len(proof.path) + len(proof.chunks)}
			native, e := rd.ProveValueRange(k, o)
			must(e)
			if !bytes.Equal(native, wire) {
				t.Fatal("native wire does not match independent reference")
			}
			receipt, e := VerifyRecordValueRangeProof(native, r.Contents(), k, o)
			must(e)
			if !bytes.Equal(receipt.Data, got) || receipt.ExpectedWholeSHA != d.valueSHA || receipt.SelectedSHA != sha256.Sum256(got) || receipt.WholeValueVerified != d.whole || receipt.RawChunkBytes != d.rawChunk || receipt.RawPageBytes != d.rawPage || receipt.OutsideChunkBytes != d.outsideChunk || receipt.OutsideLeafRows != d.outsideRows || receipt.OutsideLeafInlineBytes != d.outsideLeafInline || receipt.ValueSize != size {
				t.Fatal("native proof facts", k, q, receipt)
			}
			if size <= int64(recInlineMax) && receipt.OutsideTargetInlineBytes != size-q[1] {
				t.Fatal("inline disclosure")
			}
			if _, e = VerifyRecordValueRangeProof(native, wrong.sum, k, o); e == nil {
				t.Fatal("native wrong root")
			}
			badopt := o
			badopt.MaxProofBytes--
			if _, e = rd.ProveValueRange(k, badopt); e == nil {
				t.Fatal("native prove byte budget")
			}
			if _, e = VerifyRecordValueRangeProof(native, r.Contents(), k, badopt); e == nil {
				t.Fatal("native verify byte budget")
			}
			if o.MaxParts > 1 {
				badopt = o
				badopt.MaxParts--
				if _, e = rd.ProveValueRange(k, badopt); e == nil {
					t.Fatal("native prove parts")
				}
				if _, e = VerifyRecordValueRangeProof(native, r.Contents(), k, badopt); e == nil {
					t.Fatal("native verify parts")
				}
			}
			if q[1] > 1 {
				badopt = o
				badopt.MaxResultBytes = q[1] - 1
				if _, e = VerifyRecordValueRangeProof(native, r.Contents(), k, badopt); e == nil {
					t.Fatal("native result budget")
				}
			}
			if _, e = VerifyRecordValueRangeProof(bad, r.Contents(), k, o); e == nil {
				t.Fatal("native changed proof")
			}
			t.Logf("actual %s size=%d off=%d n=%d wire=%d page_bytes=%d touched_chunk_bytes=%d outside_chunk_bytes=%d outside_leaf_rows=%d outside_inline_bytes=%d whole=%t exact=true", k, size, q[0], q[1], len(wire), d.rawPage, d.rawChunk, d.outsideChunk, d.outsideRows, d.outsideLeafInline, d.whole)
		}
	}
	if _, e = proveValue5225(rd, "absent", 0, 0); e == nil {
		t.Fatal("absent")
	}
	if _, e = proveValue5225(rd, "inline", 1, 100); e == nil {
		t.Fatal("invalid range")
	}
	_, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "inline", Value: []byte("different")}}})
	must(e)
	proof, e := proveValue5225(rd, "inline", 1, 3)
	must(e)
	wire := encodeValue5225(r.tree, proof)
	got, _, e := verifyValue5225(r.tree, "inline", 1, 3, wire, len(wire), 1000)
	must(e)
	native, e := rd.ProveValueRange("inline", RecordValueProofOptions{Offset: 1, Length: 3})
	must(e)
	if !bytes.Equal(native, wire) {
		t.Fatal("native pinned proof")
	}
	pinned, e := VerifyRecordValueRangeProof(native, r.Contents(), "inline", RecordValueProofOptions{Offset: 1, Length: 3})
	must(e)
	if !bytes.Equal(pinned.Data, bodies["inline"][1:4]) {
		t.Fatal("native pin content")
	}
	if !bytes.Equal(got, bodies["inline"][1:4]) {
		t.Fatal("pinned generation")
	}
}

func TestRecordValueProofCLI5243(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.RecordsCreate("CLI actual local value proof")
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "key", Value: []byte("actual selected inline value")}, {Op: "put", Key: "neighbor", Value: []byte("adjacent metadata")}}})
	if e != nil {
		t.Fatal(e)
	}
	r = v.Root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cli := func(ok bool, args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestRecordValueProofCLIHelper5243$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_VALUE_PROOF5243_CLI=1")
		b, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	root := fmt.Sprintf("%x", r.Contents())
	w := cli(true, "prove-value-range", r.ID, "key", "-store", dir, "-gen", fmt.Sprint(r.Gen), "-offset", "7", "-length", "8", "-root-sha", root)
	proof := filepath.Join(t.TempDir(), "proof")
	if e = os.WriteFile(proof, w, 0600); e != nil {
		t.Fatal(e)
	}
	if b := cli(true, "verify-value-range", proof, "key", "-root-sha", root, "-offset", "7", "-length", "8"); !bytes.Equal(b, []byte("selected")) {
		t.Fatal("raw CLI bytes", string(b))
	}
	var receipt RecordValueProofReceipt
	b := cli(true, "verify-value-range", proof, "key", "-root-sha", root, "-offset", "7", "-length", "8", "-receipt")
	if e = json.Unmarshal(b, &receipt); e != nil || !receipt.WholeValueVerified || receipt.OutsideTargetInlineBytes != int64(len("actual selected inline value")-8) {
		t.Fatal("CLI receipt", e, string(b))
	}
	cli(false, "verify-value-range", proof, "key", "-offset", "7", "-length", "8")
	cli(false, "prove-value-range", r.ID, "key", "-endpoint", "http://127.0.0.1:1", "-length", "1")
}
func TestRecordValueProofCLIHelper5243(t *testing.T) {
	if os.Getenv("ZS_VALUE_PROOF5243_CLI") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
