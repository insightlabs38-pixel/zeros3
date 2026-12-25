package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const cross336Cols = 512
const cross336Rows = 128

func cross336Safe(a, b []byte) []byte {
	header := map[string]any{}
	for i, p := range [][]byte{a, b} {
		header[[]string{"weights.a", "weights.b"}[i]] = map[string]any{"dtype": "F32", "shape": []int{cross336Rows, cross336Cols}, "data_offsets": []int{i * len(a), i*len(a) + len(p)}}
	}
	q, _ := json.Marshal(header)
	for len(q)%8 != 0 {
		q = append(q, ' ')
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(q)))
	out = append(out, q...)
	out = append(out, a...)
	return append(out, b...)
}
func cross336GGUF(a, b []byte) []byte {
	out := []byte("GGUF")
	out = binary.LittleEndian.AppendUint32(out, 3)
	out = binary.LittleEndian.AppendUint64(out, 2)
	out = binary.LittleEndian.AppendUint64(out, 0)
	for i, name := range []string{"weights.b", "weights.a"} {
		out = binary.LittleEndian.AppendUint64(out, uint64(len(name)))
		out = append(out, name...)
		out = binary.LittleEndian.AppendUint32(out, 2)
		out = binary.LittleEndian.AppendUint64(out, cross336Cols)
		out = binary.LittleEndian.AppendUint64(out, cross336Rows)
		out = binary.LittleEndian.AppendUint32(out, 0)
		out = binary.LittleEndian.AppendUint64(out, uint64(i*len(a)))
	}
	for len(out)%32 != 0 {
		out = append(out, 0)
	}
	out = append(out, b...)
	return append(out, a...)
}

// Same actual ingest/commit operations as the owner test helper.
func cross336Put(s *Store, bucket, key string, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
}
func cross336Panel(t *testing.T, name string, bodies [][]byte, alias bool) {
	backlogCross336 = alias
	defer func() { backlogCross336 = false }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	unique := map[string]int64{}
	var logical int64
	for i, p := range bodies {
		spans, e := repModelLayout(bytes.NewReader(p), int64(len(p)))
		if e != nil {
			t.Fatal("native model layout", e)
		}
		n := 0
		for _, span := range spans {
			if span.name != "" {
				n++
				t.Logf("family=%s alias=%v root=%d tensor=%s layout=%s dtype=%s shape=%v key=%x plain=%x", name, alias, i, span.name, span.format, span.dtype, span.shape, repModelKey(span), sha256.Sum256(p[span.begin:span.end]))
			}
		}
		if n != 2 {
			t.Fatal("native tensor count", n)
		}
		at := time.Now()
		ent, e := cross336Put(s, "b", fmt.Sprintf("v/%d", i), p)
		dur := time.Since(at)
		if e != nil {
			t.Fatal(e)
		}
		rr, e := s.loadRepRoot(ent.manifestUUID)
		if e != nil {
			t.Fatal("native model representation", e)
		}
		cl, e := s.repClosureOf(rr)
		if e != nil {
			t.Fatal(e)
		}
		var added int64
		for _, c := range cl.chunks {
			if _, ok := unique[c.SHA256]; !ok {
				unique[c.SHA256] = c.Length
				added += c.Length
			}
		}
		logical += added
		src := s.newRepSource(rr.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		call, e := env.open(rr.Rep)
		if e != nil || call.Rep.Kind != repKindModel {
			t.Fatal("native model root", e)
		}
		var xor, planes int
		for j, m := range call.Rep.Members {
			if m.Role != repDerived {
				continue
			}
			child, e := call.child(j)
			if e != nil {
				t.Fatal(e)
			}
			rec, e := repMDparseModelRecipe(child.Rep)
			if e != nil {
				t.Fatal(e)
			}
			for _, op := range rec.Ops {
				if op.Tag == repMDopXORPlanes {
					xor++
				}
				if op.Tag == repMDopPlanes {
					planes++
				}
			}
		}
		if n, sum, e := env.reconstruct(rr.Rep, bytes.NewBuffer(nil)); e != nil || n != int64(len(p)) || sum != sha256.Sum256(p) {
			t.Fatal("native exact reconstructed model", e)
		}
		src.close()
		t.Logf("family=%s alias=%v root=%d new_unique_closure_bytes=%d closure_total_unique=%d xor_tensor_ops=%d plane_tensor_ops=%d put_wall=%s", name, alias, i, added, logical, xor, planes, dur)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal("native settled pack", e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i, p := range bodies {
		ent, man, e := s.headServed("b", fmt.Sprintf("v/%d", i))
		if e != nil || ent.size != int64(len(p)) {
			t.Fatal(e)
		}
		out, e := s.readServedRange(man, 0, ent.size)
		if e != nil || !bytes.Equal(out, p) {
			t.Fatal("native full reopened", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	packs, records, packBytes := s.packTotals()
	t.Logf("family=%s alias=%v total_unique_closure=%d unique_chunks=%d packed_records=%d packs=%d actual_pack_bytes=%d", name, alias, logical, len(unique), records, packs, packBytes)
}

func TestBacklogCross336(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures", name))
		if e != nil || len(b) < 2*cross336Rows*cross336Cols*4 {
			t.Fatal(e)
		}
		return b
	}
	a := read("ersst-sst-dev-4-180.bin")
	b := read("ersst-sst-hold-4-180.bin")
	n := cross336Cols * cross336Rows * 4
	revised := bytes.Clone(a[n : 2*n])
	for i := 0; i < len(revised); i += 400 {
		revised[i] ^= 1
	}
	for _, f := range []struct {
		name   string
		bodies [][]byte
	}{{"exact", [][]byte{cross336Safe(a[:n], a[n:2*n]), cross336GGUF(a[:n], a[n:2*n])}}, {"real-distinct", [][]byte{cross336Safe(a[:n], a[n:2*n]), cross336GGUF(a[:n], b[n:2*n])}}, {"controlled-adjacent", [][]byte{cross336Safe(a[:n], a[n:2*n]), cross336GGUF(a[:n], revised)}}} {
		for _, alias := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", f.name, alias), func(t *testing.T) { cross336Panel(t, f.name, f.bodies, alias) })
		}
	}
}
