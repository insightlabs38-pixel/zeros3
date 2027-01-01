package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func mixedNormalize5381(b []byte) []byte {
	out := bytes.Clone(b)
	var norm float64
	for i := 0; i < len(b); i += 4 {
		x := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))
		norm += x * x
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := 0; i < len(b); i += 4 {
			x := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))
			binary.LittleEndian.PutUint32(out[i:], math.Float32bits(float32(x/norm)))
		}
	}
	return out
}
func TestMixedVectorWire5381(t *testing.T) {
	src := os.Getenv("ZS_SIFT5315")
	rows, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	queries, _ := readFvec5315(t, filepath.Join(src, "siftsmall_query.fvecs"))
	typ := TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(d)}
	n := 129
	keys := make([]string, n)
	for i := range keys {
		keys[i] = fmt.Sprintf("%08d", i)
	}
	for _, pct := range []int{0, 1, 10, 50, 100} {
		v := slices.Clone(rows[:n])
		for i := 0; i < n*pct/100; i++ {
			v[i] = mixedNormalize5381(v[i])
		}
		if pct == 10 {
			v[0] = bytes.Clone(v[0])
			binary.LittleEndian.PutUint32(v[0], 1<<31)
		}
		old, newb := typ.vecEncodeChoice(keys, v, false), typ.vecEncode(keys, v)
		isMixed := pct > 0 && pct < 100
		if vecMixedBytes(newb) != isMixed || (!isMixed && !bytes.Equal(old, newb)) {
			t.Fatal("format choice", pct)
		}
		a, e := typ.vecParseBlock(old)
		if e != nil {
			t.Fatal(e)
		}
		b, e := typ.vecParseBlock(newb)
		if e != nil {
			t.Fatal(e)
		}
		for i := range keys {
			if !bytes.Equal(v[i], b.bytes(i)) || !bytes.Equal(v[i], a.bytes(i)) {
				t.Fatal("row", pct, i)
			}
		}
		partial := b.from(7)
		for i := range partial.keys {
			if partial.keys[i] != keys[i+7] || !bytes.Equal(partial.bytes(i), v[i+7]) {
				t.Fatal("partial view")
			}
		}
		for _, metric := range []VectorMetric{VectorL2, VectorIP, VectorCosine} {
			for qn, q := range queries[:4] {
				if qn%2 == 1 {
					q = mixedNormalize5381(q)
				}
				p, e := NewVectorProbe(typ, metric, q)
				if e != nil {
					t.Fatal(e)
				}
				var x, y vecScratch
				for i := range keys {
					d0, ok := a.distance(p, i, math.Inf(1), &x)
					d1, yes := b.distance(p, i, math.Inf(1), &y)
					if ok != yes || ok && math.Float64bits(d0) != math.Float64bits(d1) {
						t.Fatal("distance", pct, metric, i, d0, d1)
					}
					if i >= 7 {
						dp, yp := partial.distance(p, i-7, math.Inf(1), &y)
						if yp != yes || yp && dp != d1 {
							t.Fatal("partial distance")
						}
					}
					for _, limit := range []float64{math.Nextafter(d0, math.Inf(-1)), d0, math.Nextafter(d0, math.Inf(1))} {
						z0, o := a.distance(p, i, limit, &x)
						z1, p := b.distance(p, i, limit, &y)
						if o != p || (z0 <= limit) != (z1 <= limit) || o && z0 <= limit && math.Float64bits(z0) != math.Float64bits(z1) {
							t.Fatal("cutoff")
						}
					}
				}
			}
		}
		if isMixed {
			at := len(newb) - len(b.elems) - len(b.mixed.tags)
			bad := bytes.Clone(newb)
			bad[at+len(b.mixed.tags)-1] |= 0x80
			if _, e := typ.vecParseBlock(bad); e == nil {
				t.Fatal("mixed pad bit")
			}
			bad = bytes.Clone(newb)
			clear(bad[at : at+len(b.mixed.tags)])
			if _, e := typ.vecParseBlock(bad); e == nil {
				t.Fatal("mixed empty narrow")
			}
			if _, e := typ.vecParseBlock(newb[:len(newb)-1]); e == nil {
				t.Fatal("mixed truncated")
			}
			if _, e := typ.vecParseBlock(append(bytes.Clone(newb), 0)); e == nil {
				t.Fatal("mixed trailing")
			}
		}
		if isMixed && b.cost >= a.cost {
			t.Fatal("mixed decoded cache accounting", pct, a.cost, b.cost)
		}
		for _, cold := range []bool{false, true} {
			c := newPackCompressor()
			c.static = packStaticRecords
			c.num = packNumeric
			c.tab = packTables
			c.code = packCode
			c.native = cold
			encA, codecA := c.encode(old)
			sizeA := len(encA)
			decodedA, e := decodePackPayload(codecA, encA, uint32(len(old)), sha256.Sum256(old), nil)
			if e != nil || !bytes.Equal(decodedA, old) {
				t.Fatal("old pack", e)
			}
			encB, codecB := c.encode(newb)
			sizeB := len(encB)
			decodedB, e := decodePackPayload(codecB, encB, uint32(len(newb)), sha256.Sum256(newb), nil)
			if e != nil || !bytes.Equal(decodedB, newb) {
				t.Fatal("mixed pack", e)
			}
			t.Logf("mixed%d cold%v legacy%d candidate%d pack%d/%d cache%d/%d", pct, cold, len(old), len(newb), sizeA, sizeB, a.cost, b.cost)
		}
	}
}
func TestMixedVectorRootLifecycle5381(t *testing.T) {
	ctx := context.Background()
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	queries, _ := readFvec5315(t, filepath.Join(src, "siftsmall_query.fvecs"))
	if d != 128 {
		t.Fatal("actual")
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "mixed proof")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	field, _ := rd.Schema().Field("v")
	keys := make([]string, 1024)
	vals := make([][]byte, 1024)
	var ops []TypedOp
	for i := range keys {
		key := []TypedValue{TypedInt(int64(i))}
		k, e := rd.Schema().Tuple(key)
		if e != nil {
			t.Fatal(e)
		}
		keys[i] = string(k)
		v, e := VectorValue(field.Type, floats5315(raw[i], d))
		if e != nil {
			t.Fatal(e)
		}
		vals[i] = v.B
		ops = append(ops, TypedOp{Op: "put", Key: key, Set: []TypedCell{{ID: field.ID, TypedValue: v}}})
	}
	rd.Close()
	created, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	old := created.Root
	if old.VectorMixed || slices.Contains(s.formatSnapshot().Features, recVectorMixedFeature) {
		t.Fatal("homogeneous should not set marker")
	}
	if _, e = parseRecordsRootLegacy5381(old.raw); e != nil {
		t.Fatal("legacy root readability", e)
	}
	quant, e := s.VectorIndexCreate(ctx, old.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Kind: "quant", Bits: 8, Without: true})
	if e != nil || !quant.Ready {
		t.Fatal("initial quant", e)
	}
	fork, e := s.RecordsFork(old.ID, old.Gen, "legacy fork")
	if e != nil || fork.VectorMixed {
		t.Fatal("old fork", e)
	}
	// Real controlled sparse normalization across native blocks.
	updated := slices.Clone(vals)
	var edits []TypedOp
	for i := 7; i < len(keys); i += 101 {
		updated[i] = mixedNormalize5381(vals[i])
		edits = append(edits, TypedOp{Op: "update", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: field.ID, TypedValue: TypedBytes(updated[i])}}})
	}
	next, e := s.TypedCommit(old.ID, &TypedBatch{Expect: old.Gen, Ops: edits})
	if e != nil {
		t.Fatal(e)
	}
	r = next.Root
	if !r.VectorMixed || !slices.Contains(s.formatSnapshot().Features, recVectorMixedFeature) || oldUnknownFeature5381(s.formatSnapshot()) != recVectorMixedFeature {
		t.Fatal("feature fence")
	}
	if _, e = parseRecordsRootLegacy5381(r.raw); e == nil {
		t.Fatal("old reader accepted mixed root")
	}
	if parsed, e := parseRecordsRoot(r.raw); e != nil || !parsed.VectorMixed || parsed.Commitment() != r.Commitment() {
		t.Fatal("root version", e)
	}
	fake := *r
	fake.VectorMixed = false
	fake.seal()
	if _, e = s.typedAdmit(&fake, r); e == nil {
		t.Fatal("omitted root marker")
	}
	check := func(store *Store, root *RecordsRoot, expected [][]byte) {
		t.Helper()
		if _, e := store.typedAdmit(root, nil); e != nil {
			t.Fatal("deep typed", e)
		}
		rd, e := store.TypedOpen(root.ID, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer rd.Close()
		i := 0
		if e = rd.Vectors(ctx, "v", "", func(v *VectorRows) error {
			for j := 0; j < v.Len(); j++ {
				if v.Tuple(j) != keys[i] || !bytes.Equal(v.Bytes(j), expected[i]) {
					t.Fatal("native row", i)
				}
				i++
			}
			return nil
		}); e != nil || i != len(keys) {
			t.Fatal("native traversal", i, e)
		}
		i = 138
		if e = rd.Vectors(ctx, "v", keys[137], func(v *VectorRows) error {
			for j := 0; j < v.Len(); j++ {
				if v.Tuple(j) != keys[i] || !bytes.Equal(v.Bytes(j), expected[i]) {
					t.Fatal("native tail", i)
				}
				i++
			}
			return nil
		}); e != nil || i != len(keys) {
			t.Fatal("native tail", i, e)
		}
		for _, metric := range []VectorMetric{VectorL2, VectorIP, VectorCosine} {
			got, _, e := rd.Nearest(ctx, &VectorSearch{Field: "v", Metric: metric, Queries: queries[:2], K: 10})
			if e != nil {
				t.Fatal(e)
			}
			legacy, e := field.Type.vecParseBlock(field.Type.vecEncodeChoice(keys, expected, false))
			if e != nil {
				t.Fatal(e)
			}
			for j, q := range queries[:2] {
				p, e := NewVectorProbe(field.Type, metric, q)
				if e != nil {
					t.Fatal(e)
				}
				var oracle []VectorCandidate
				var scratch vecScratch
				for i, k := range keys {
					d, ok := legacy.distance(p, i, math.Inf(1), &scratch)
					if ok {
						oracle = append(oracle, VectorCandidate{k, d})
					}
				}
				slices.SortFunc(oracle, VectorCandidate.cmp)
				if !slices.Equal(got[j], oracle[:10]) {
					t.Fatal("native exact top k", metric, j)
				}
			}
		}
	}
	check(s, old, vals)
	check(s, r, updated)
	if q, e := s.VectorIndexRefresh(ctx, quant.ID, r.Gen, false); e != nil || !q.Ready {
		t.Fatal("mixed quant advance", e)
	}
	graph, e := s.VectorIndexCreate(ctx, r.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Kind: "graph", Degree: 16, Effort: 64, Bits: 8, Without: true})
	if e != nil || !graph.Ready {
		t.Fatal("mixed graph", e)
	}
	mixedFork, e := s.RecordsFork(r.ID, r.Gen, "mixed fork")
	if e != nil || !mixedFork.VectorMixed {
		t.Fatal("mixed fork", e)
	}
	check(s, mixedFork, updated)
	// Merge disjoint legacy-source edit into current mixed root.
	v2 := TypedBytes(vals[1])
	other, e := s.TypedCommit(fork.ID, &TypedBatch{Expect: fork.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedInt(2)}, Set: []TypedCell{{ID: field.ID, TypedValue: v2}}}}})
	if e != nil {
		t.Fatal(e)
	}
	merged, e := s.RecordsMerge(r.ID, &RecordsMergeRequest{From: RecordsAt{ID: other.Root.ID, Generation: other.Root.Gen, Commitment: fmt.Sprintf("%x", other.Root.Commitment())}, Expect: r.Gen})
	if e != nil || merged.Root == nil || !merged.Root.VectorMixed {
		t.Fatal("mixed merge", e)
	}
	r = merged.Root
	updated[2] = vals[1]
	check(s, r, updated)
	// Transaction first mixed representation on formerly legacy fork.
	tx, e := s.Transact(ctx, TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: other.Root.ID, Expect: other.Root.Gen, Typed: &TypedBatch{Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedInt(7)}, Set: []TypedCell{{ID: field.ID, TypedValue: TypedBytes(mixedNormalize5381(vals[7]))}}}}}}}})
	if e != nil || len(tx.Roots) != 1 {
		t.Fatal("mixed transaction", e)
	}
	txroot, e := s.RecordsRootAt(other.Root.ID, tx.Roots[0].Generation)
	if e != nil || !txroot.VectorMixed {
		t.Fatal("transaction root marker", e)
	}
	// Two import paths and exact content preservation in a fresh store.
	var stream bytes.Buffer
	if _, e = s.RecordsExport(&stream, r.ID, 0, r.Gen); e != nil {
		t.Fatal(e)
	}
	dest, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dest.Close()
	for _, fresh := range []bool{false, true} {
		im, e := dest.RecordsImport(bytes.NewReader(stream.Bytes()), fresh)
		if e != nil || !im.Head.VectorMixed || im.Head.Contents() != r.Contents() {
			t.Fatal("records import", fresh, e)
		}
		check(dest, im.Head, updated)
	}
	if !slices.Contains(dest.formatSnapshot().Features, recVectorMixedFeature) {
		t.Fatal("import fence")
	}
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "mixed-vector-capture", Members: []CaptureMember{{Name: "vectors", Kind: "records", ID: r.ID}}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "mixed.archive")
	af, e := os.Create(file)
	if e != nil {
		t.Fatal(e)
	}
	_, e = writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: r.ID, Generation: r.Gen}, {Kind: "tree", ID: cap.Series, Generation: cap.Generation}}, af, archiveOptions{codec: archGzip, workers: 1})
	if e != nil {
		t.Fatal("capture archive", e)
	}
	af.Close()
	d2 := t.TempDir()
	if _, e = importArchiveFiles(d2, []string{file}, nil); e != nil {
		t.Fatal("archive restore", e)
	}
	ar, e := OpenStore(d2)
	if e != nil {
		t.Fatal(e)
	}
	defer ar.Close()
	cr, e := ar.CaptureAt(cap.Series, cap.Generation, true)
	if e != nil || len(cr.Missing) != 0 || cr.Commitment != cap.Commitment {
		t.Fatal("capture exact restored", e)
	}
	rr, e := ar.RecordsRootAt(r.ID, r.Gen)
	if e != nil || !rr.VectorMixed || rr.Commitment() != r.Commitment() {
		t.Fatal("archive root", e)
	}
	check(ar, rr, updated)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	check(s, r, updated)
	check(s, old, vals)
}
