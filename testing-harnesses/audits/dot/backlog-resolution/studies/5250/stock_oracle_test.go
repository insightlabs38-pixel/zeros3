package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
)

type proof5234 struct {
	raw  []byte
	root [32]byte
	opt  RecordsRangeProofOptions
}

var all5234 []proof5234

func appendU5234(b []byte, n int) []byte { return binary.LittleEndian.AppendUint32(b, uint32(n)) }
func nodes5234(p []byte) ([][]byte, error) {
	if len(p) < 40 || string(p[:4]) != "NRP1" {
		return nil, fmt.Errorf("ordinary proof")
	}
	n := uint64(binary.LittleEndian.Uint32(p[36:40]))
	b := p[40:]
	if n > uint64(len(b)/4) {
		return nil, fmt.Errorf("ordinary count")
	}
	out := [][]byte{}
	for range n {
		if len(b) < 4 {
			return nil, io.ErrUnexpectedEOF
		}
		z := uint64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if z == 0 || z > uint64(len(b)) {
			return nil, io.ErrUnexpectedEOF
		}
		out = append(out, b[:z])
		b = b[z:]
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("ordinary trailing")
	}
	return out, nil
}
func encode5234(q []proof5234) ([]byte, int, error) {
	pages := [][]byte{}
	index := map[string]int{}
	refs := make([][]int, len(q))
	for i, p := range q {
		nodes, e := nodes5234(p.raw)
		if e != nil {
			return nil, 0, e
		}
		for _, page := range nodes {
			k := string(page)
			v, ok := index[k]
			if !ok {
				v = len(pages)
				pages = append(pages, page)
				index[k] = v
			}
			refs[i] = append(refs[i], v)
		}
	}
	b := appendU5234([]byte("NDB1"), len(pages))
	b = appendU5234(b, len(q))
	for _, p := range pages {
		b = appendU5234(b, len(p))
		b = append(b, p...)
	}
	for i, p := range q {
		b = append(b, p.root[:]...)
		b = appendU5234(b, len(refs[i]))
		for _, v := range refs[i] {
			b = appendU5234(b, v)
		}
	}
	return b, len(pages), nil
}
func decode5234(raw []byte, limit int) ([][]byte, error) {
	fail := fmt.Errorf("local batch framing")
	if len(raw) < 12 || len(raw) > limit || string(raw[:4]) != "NDB1" {
		return nil, fail
	}
	b := raw[4:]
	read := func() (int, bool) {
		if len(b) < 4 {
			return 0, false
		}
		n := uint64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if n > uint64(limit) {
			return 0, false
		}
		return int(n), true
	}
	n, ok := read()
	if !ok {
		return nil, fail
	}
	q, ok := read()
	if !ok || n > len(b)/4 || q > len(b)/36 {
		return nil, fail
	}
	pages := make([][]byte, 0, n)
	for range n {
		z, ok := read()
		if !ok || z == 0 || z > len(b) {
			return nil, fail
		}
		pages = append(pages, b[:z])
		b = b[z:]
	}
	out := make([][]byte, 0, q)
	total := 0
	for range q {
		if len(b) < 36 {
			return nil, fail
		}
		p := append([]byte("NRP1"), b[:32]...)
		b = b[32:]
		n, ok := read()
		if !ok || n > len(b)/4 {
			return nil, fail
		}
		p = appendU5234(p, n)
		for range n {
			v, ok := read()
			if !ok || v >= len(pages) || len(pages[v])+4 > limit-total-len(p) {
				return nil, fail
			}
			p = appendU5234(p, len(pages[v]))
			p = append(p, pages[v]...)
		}
		if len(p) > limit-total {
			return nil, fail
		}
		total += len(p)
		out = append(out, p)
	}
	if len(b) != 0 {
		return nil, fail
	}
	return out, nil
}
func z5234(b []byte) int {
	var out bytes.Buffer
	w := zlib.NewWriter(&out)
	if _, e := w.Write(b); e != nil {
		panic(e)
	}
	if e := w.Close(); e != nil {
		panic(e)
	}
	return out.Len()
}
func measure5234(t *testing.T, label string, q []proof5234) {
	t.Helper()
	wire, pages, e := encode5234(q)
	if e != nil {
		t.Fatal(e)
	}
	const limit = 64 << 20
	recovered, e := decode5234(wire, limit)
	if e != nil || len(recovered) != len(q) {
		t.Fatal("reconstruction", e)
	}
	ordinary := []byte("NBO1")
	ordinary = appendU5234(ordinary, len(q))
	separate := 8
	totalnodes := 0
	for i, p := range q {
		if !bytes.Equal(p.raw, recovered[i]) {
			t.Fatal("ordinary wire mismatch", i)
		}
		if _, e = VerifyRecordsRangeProof(recovered[i], p.root, p.opt); e != nil {
			t.Fatal("native replay", e)
		}
		ordinary = appendU5234(ordinary, len(p.raw))
		ordinary = append(ordinary, p.raw...)
		separate += 4 + z5234(p.raw)
		nodes, e := nodes5234(p.raw)
		if e != nil {
			t.Fatal(e)
		}
		totalnodes += len(nodes)
	}
	if _, e = decode5234(wire[:len(wire)-1], limit); e == nil {
		t.Fatal("truncated local batch")
	}
	if _, e = decode5234(wire, len(wire)-1); e == nil {
		t.Fatal("byte budget")
	}
	queries := make([]RecordsRangeBatchQuery, len(q))
	proofs := make([][]byte, len(q))
	var expanded int64
	rows := 0
	for i, x := range q {
		queries[i] = RecordsRangeBatchQuery{x.root, x.opt}
		proofs[i] = x.raw
		expanded += int64(len(x.raw))
		p, e := VerifyRecordsRangeProof(x.raw, x.root, x.opt)
		if e != nil {
			t.Fatal(e)
		}
		rows += len(p.Rows)
	}
	native, e := EncodeRecordsRangeProofBatch(proofs, queries, RecordsRangeBatchLimits{})
	if e != nil || !bytes.Equal(native, wire) {
		t.Fatal("native batch exact wire", label, e)
	}
	limits := RecordsRangeBatchLimits{MaxBytes: int64(len(wire)), MaxExpandedBytes: expanded, MaxQueries: len(q), MaxPages: pages, MaxRows: max(1, rows)}
	receipt, e := VerifyRecordsRangeProofBatch(native, queries, limits)
	if e != nil || receipt.UniquePages != pages || receipt.Queries != len(q) || receipt.Rows != rows || receipt.ExpandedBytes != expanded {
		t.Fatal("native batch exact verification", label, e)
	}
	for i, p := range receipt.Results {
		want, e := VerifyRecordsRangeProof(q[i].raw, q[i].root, q[i].opt)
		if e != nil || !reflect.DeepEqual(p, want) {
			t.Fatal("batch receipt", label, i, e)
		}
	}
	bad := limits
	bad.MaxBytes--
	if _, e = VerifyRecordsRangeProofBatch(native, queries, bad); e == nil {
		t.Fatal("batch bytes")
	}
	bad = limits
	bad.MaxExpandedBytes--
	if _, e = VerifyRecordsRangeProofBatch(native, queries, bad); e == nil {
		t.Fatal("expanded bytes")
	}
	if pages > 1 {
		bad = limits
		bad.MaxPages--
		if _, e = VerifyRecordsRangeProofBatch(native, queries, bad); e == nil {
			t.Fatal("unique page budget")
		}
	}
	if rows > 1 {
		bad = limits
		bad.MaxRows--
		if _, e = VerifyRecordsRangeProofBatch(native, queries, bad); e == nil {
			t.Fatal("global row budget")
		}
	}
	if len(queries) > 0 {
		badq := slices.Clone(queries)
		badq[0].Contents[0] ^= 1
		if _, e = VerifyRecordsRangeProofBatch(native, badq, RecordsRangeBatchLimits{}); e == nil {
			t.Fatal("wrong trusted root")
		}
	}
	if _, e = VerifyRecordsRangeProofBatch(append(slices.Clone(native), 0), queries, RecordsRangeBatchLimits{}); e == nil {
		t.Fatal("trailing native batch")
	}
	if pages > 0 {
		at := 12
		first := 4 + int(binary.LittleEndian.Uint32(native[at:]))
		for i := 0; i < pages; i++ {
			at += 4 + int(binary.LittleEndian.Uint32(native[at:]))
		}
		duplicate := append(slices.Clone(native[:at]), native[12:12+first]...)
		duplicate = append(duplicate, native[at:]...)
		binary.LittleEndian.PutUint32(duplicate[4:8], uint32(pages+1))
		if _, e = VerifyRecordsRangeProofBatch(duplicate, queries, RecordsRangeBatchLimits{}); e == nil {
			t.Fatal("duplicate raw dictionary entry")
		}
	}
	t.Logf("batch=%s queries=%d total_nodes=%d unique_pages=%d ordinary_raw=%d dictionary_raw=%d ordinary_separate_zlib=%d ordinary_batch_zlib=%d dictionary_batch_zlib=%d exact=true", label, len(q), totalnodes, pages, len(ordinary), len(wire), separate, z5234(ordinary), z5234(wire))
}
func TestNativeProofBatch5250(t *testing.T) {
	all5234 = nil
	TestNativeRecordsProofActual5227(t)
	if len(all5234) != 150 {
		t.Fatal("actual proof count", len(all5234))
	}
	for i := 0; i < len(all5234); i += 15 {
		measure5234(t, fmt.Sprintf("phase-%d", i/15), all5234[i:i+15])
	}
	measure5234(t, "all-histories", all5234)
	for i := 0; i < 15; i++ {
		p := []proof5234{}
		for j := i; j < len(all5234); j += 15 {
			p = append(p, all5234[j])
		}
		measure5234(t, fmt.Sprintf("same-query-%d", i), p)
	}
}
