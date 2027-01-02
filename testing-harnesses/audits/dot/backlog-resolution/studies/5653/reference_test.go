package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

type arc5653 struct{ a, b, l int }
type count5653 map[int]uint64
type entry5653 struct {
	v int
	n uint64
}

func load5653(t *testing.T, p string) ([]arc5653, int, int) {
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = 9
	ids, ls := map[int]int{}, map[int]int{}
	var es []arc5653
	seen := map[arc5653]bool{}
	skip := 0
	for {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		a, e1 := strconv.Atoi(v[3])
		b, e2 := strconv.Atoi(v[5])
		l, e3 := strconv.Atoi(v[1])
		h, e4 := strconv.Atoi(v[7])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || a == b || h != 0 {
			skip++
			continue
		}
		for _, v := range []int{a, b} {
			if _, ok := ids[v]; !ok {
				ids[v] = len(ids)
			}
		}
		if _, ok := ls[l]; !ok {
			ls[l] = len(ls)
		}
		x := arc5653{ids[a], ids[b], ls[l]}
		if seen[x] {
			t.Fatal("source duplicate")
		}
		seen[x] = true
		es = append(es, x)
	}
	if len(es) != 66753 || len(ids) != 3246 || len(ls) != 547 || skip != 910 {
		t.Fatal("source geometry")
	}
	return es, len(ids), len(ls)
}
func cmp5653(a, b arc5653) int {
	if a.l != b.l {
		return a.l - b.l
	}
	if a.a != b.a {
		return a.a - b.a
	}
	return a.b - b.b
}
func zip5653(raw []byte) []byte {
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, flate.BestSpeed)
	if e != nil {
		panic(e)
	}
	if _, e = w.Write(raw); e != nil {
		panic(e)
	}
	if e = w.Close(); e != nil {
		panic(e)
	}
	return b.Bytes()
}
func unzip5653(raw []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(raw))
	defer r.Close()
	return io.ReadAll(r)
}
func post5653(p []entry5653) []byte {
	var b []byte
	last := -1
	for _, x := range p {
		b = binary.AppendUvarint(b, uint64(x.v-last))
		b = binary.AppendUvarint(b, x.n)
		last = x.v
	}
	return b
}
func readPost5653(b []byte) (count5653, error) {
	m := count5653{}
	last := -1
	for len(b) > 0 {
		x, k := binary.Uvarint(b)
		if k <= 0 || x == 0 || x > 1<<30 {
			return nil, fmt.Errorf("degree delta")
		}
		b = b[k:]
		v, k := binary.Uvarint(b)
		if k <= 0 || v == 0 {
			return nil, fmt.Errorf("degree count")
		}
		b = b[k:]
		last += int(x)
		m[last] = v
	}
	return m, nil
}
func edges5653(a []arc5653) []byte {
	var b []byte
	u, v := -1, -1
	for _, x := range a {
		if x.a != u {
			b = binary.AppendUvarint(b, uint64(x.a-u))
			u, v = x.a, -1
		} else {
			b = append(b, 0)
		}
		b = binary.AppendUvarint(b, uint64(x.b-v))
		v = x.b
	}
	return b
}
func readEdges5653(b []byte, l int) ([]arc5653, error) {
	var out []arc5653
	u, v := -1, -1
	for len(b) > 0 {
		x, k := binary.Uvarint(b)
		if k <= 0 || x > 1<<30 {
			return nil, fmt.Errorf("edge source")
		}
		b = b[k:]
		if x > 0 {
			u += int(x)
			v = -1
		}
		y, k := binary.Uvarint(b)
		if k <= 0 || y == 0 || y > 1<<30 || u < 0 {
			return nil, fmt.Errorf("edge destination")
		}
		b = b[k:]
		v += int(y)
		out = append(out, arc5653{u, v, l})
	}
	return out, nil
}
func binding5653(g, i *RecordsRoot) string {
	return fmt.Sprintf("factorized-walk-count-v1 %s@%d:%x %s@%d:%x", g.ID, g.Gen, g.Commitment(), i.ID, i.Gen, i.Commitment())
}
func countRead5653(rd *RecordsReader, g, idx *RecordsRoot, a, l, b int) (uint64, int, error) {
	v, ok, e := rd.Get("binding")
	if e != nil || !ok || string(v) != binding5653(g, idx) {
		return 0, 0, fmt.Errorf("source binding")
	}
	var raw [3][]byte
	size := len(v)
	for i, k := range []string{fmt.Sprintf("I%04d", a), fmt.Sprintf("M%04d", l), fmt.Sprintf("O%04d", b)} {
		v, ok, e = rd.Get(k)
		if e != nil || !ok {
			return 0, 0, fmt.Errorf("missing factor")
		}
		size += len(v)
		raw[i], e = unzip5653(v)
		if e != nil {
			return 0, 0, e
		}
	}
	x, e := readPost5653(raw[0])
	if e != nil {
		return 0, 0, e
	}
	y, e := readPost5653(raw[2])
	if e != nil {
		return 0, 0, e
	}
	es, e := readEdges5653(raw[1], l)
	if e != nil {
		return 0, 0, e
	}
	var n uint64
	for _, p := range es {
		n += x[p.a] * y[p.b]
	}
	return n, size, nil
}
func TestNativeFactorizedPath5653(t *testing.T) {
	es, n, L := load5653(t, os.Getenv("ZS_ROUTE5653"))
	want := slices.Clone(es)
	slices.SortFunc(want, cmp5653)
	schema := GraphSchema{}
	for i := range L {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("air%04d", i)})
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	dir := s.root
	g, e := s.GraphCreate(&schema, "actual typed routes")
	if e != nil {
		t.Fatal(e)
	}
	vi, ei := 0, 0
	res, e := s.GraphLoad(t.Context(), g.ID, func() (*GraphItem, error) {
		if vi < n {
			id := uint64(vi)
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		if ei == len(es) {
			return nil, nil
		}
		v := es[ei]
		ei++
		return &GraphItem{Edge: &GraphElement{From: GraphID(uint64(v.a)), To: GraphID(uint64(v.b)), Type: fmt.Sprintf("air%04d", v.l)}}, nil
	}, GraphLoadOptions{Expect: g.Gen, Memory: 96 << 20})
	if e != nil || !res.Committed || res.Edges != uint64(len(es)) {
		t.Fatal("native graph", e)
	}
	g = res.Root
	p, e := s.GraphCheck(g.ID, g.Gen)
	if e != nil || p.Edges != uint64(len(es)) {
		t.Fatal("graph proof", e)
	}
	ix, e := s.AdjCreate(AdjacencyDef{Source: g.ID}, AdjRefreshOptions{})
	if e != nil {
		t.Fatal(e)
	}
	pr, e := s.AdjVerify(t.Context(), ix.ID, ix.Root.Gen)
	if e != nil || pr.Edges != int64(len(es)) {
		t.Fatal("index proof", e)
	}
	idx := ix.Root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.AdjOpen(idx.ID, idx.Gen)
	if e != nil {
		t.Fatal(e)
	}
	in, out := make([]count5653, n), make([]count5653, n)
	for i := range n {
		in[i] = count5653{}
		out[i] = count5653{}
	}
	ids := make([]uint64, n)
	for i := range ids {
		ids[i] = uint64(i)
	}
	var actual [2][]arc5653
	st := time.Now()
	for side := range 2 {
		e = x.Expand(t.Context(), side == 1, ids, nil, func(i int, it *AdjIter) error {
			for it.Next() {
				v, e := x.Label(it.Label())
				if e != nil {
					return e
				}
				l, ok := adjOwn(v)
				if !ok || l == 0 || l > uint64(L) || it.Neighbor() >= uint64(n) {
					return fmt.Errorf("adjacency shape")
				}
				a, b := i, int(it.Neighbor())
				if side == 1 {
					a, b = b, a
					in[b][int(l)-1]++
				} else {
					out[a][int(l)-1]++
				}
				actual[side] = append(actual[side], arc5653{a, b, int(l) - 1})
			}
			return it.Err()
		})
		if e != nil {
			t.Fatal(e)
		}
		slices.SortFunc(actual[side], cmp5653)
		if !slices.Equal(actual[side], want) {
			t.Fatal("native source mismatch", side)
		}
	}
	pages, bytesRead := x.Pages.Load(), x.Bytes.Load()
	captureNs := time.Since(st).Nanoseconds()
	x.Close()
	ip, op := make([][]entry5653, L), make([][]entry5653, L)
	for v := range n {
		for l, c := range in[v] {
			ip[l] = append(ip[l], entry5653{v, c})
		}
		for l, c := range out[v] {
			op[l] = append(op[l], entry5653{v, c})
		}
	}
	by := make([][]arc5653, L)
	for _, v := range actual[0] {
		by[v.l] = append(by[v.l], v)
	}
	r, e := s.RecordsCreate("test-only exact source-bound factorized cardinality")
	if e != nil {
		t.Fatal(e)
	}
	batch := &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: "binding", Value: []byte(binding5653(g, idx))}}}
	var stored int
	for l := range L {
		for _, v := range []struct {
			k   string
			raw []byte
		}{{fmt.Sprintf("I%04d", l), post5653(ip[l])}, {fmt.Sprintf("O%04d", l), post5653(op[l])}, {fmt.Sprintf("M%04d", l), edges5653(by[l])}} {
			p := zip5653(v.raw)
			stored += len(p)
			batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: v.k, Value: p})
		}
	}
	rr, e := s.RecordsCommit(r.ID, batch)
	if e != nil || !rr.Committed {
		t.Fatal("factorized publication", e)
	}
	r = rr.Root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	for _, op := range batch.Ops {
		v, ok, e := rd.Get(op.Key)
		if e != nil || !ok || !bytes.Equal(v, op.Value) {
			t.Fatal("native stored bytes", op.Key, e)
		}
	}
	var payload, queries, positive int
	var sqlControls [][4]int
	st = time.Now()
	for l, edges := range by {
		exact := make([]uint64, L*L)
		for _, v := range edges {
			for a, c := range in[v.a] {
				for b, d := range out[v.b] {
					exact[a*L+b] += c * d
				}
			}
		}
		rng := rand.New(rand.NewPCG(uint64(l)+653, 0xf4bca1))
		var q [][2]int
		for range 8 {
			q = append(q, [2]int{rng.IntN(L), rng.IntN(L)})
		}
		var pos [][2]int
		for i, v := range exact {
			if v > 0 {
				pos = append(pos, [2]int{i / L, i % L})
			}
		}
		for range 8 {
			if len(pos) > 0 {
				q = append(q, pos[rng.IntN(len(pos))])
			}
		}
		for _, v := range q {
			a, b := v[0], v[1]
			w := exact[a*L+b]
			z, p, e := countRead5653(rd, g, idx, a, l, b)
			if e != nil || w != z {
				t.Fatal("native selected count", a, l, b, w, z, e)
			}
			payload += p
			queries++
			if w > 0 {
				positive++
				if len(sqlControls) < 12 && w <= 5000 && len(edges) <= 128 {
					sqlControls = append(sqlControls, [4]int{a, l, b, int(w)})
				}
			}
		}
	}
	elapsed := time.Since(st).Nanoseconds()
	if len(sqlControls) != 12 {
		t.Fatal("SQL coverage")
	}
	for _, q := range sqlControls {
		sql := fmt.Sprintf("SELECT COUNT(*) FROM GRAPH_TABLE (g MATCH p = WALK (a)-[e IS air%04d]->(b)-[f IS air%04d]->(c)-[h IS air%04d]->(d) COLUMNS (a._id AS id))", q[0], q[1], q[2])
		var got []int64
		_, e := s.SQL(t.Context(), &SQLRequest{Version: 1, SQL: sql, From: map[string]SQLFrom{"g": {Records: g.ID, Generation: g.Gen, Commitment: fmt.Sprintf("%x", g.Commitment())}}, Memory: 96 << 20}, func(*SQLHead) error { return nil }, func(b []byte) error { return json.Unmarshal(b, &got) })
		if e != nil || len(got) != 1 || got[0] != int64(q[3]) {
			t.Fatal("native SQL", q, got, e)
		}
	}
	fork, e := s.GraphFork(g.ID, g.Gen, "foreign exact root")
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = countRead5653(rd, fork, idx, 0, 0, 0); e == nil {
		t.Fatal("foreign graph accepted")
	}
	changed, e := s.GraphCommit(g.ID, &GraphBatch{Expect: g.Gen, Ops: []GraphOp{{Op: "insert", Edge: &GraphElement{Type: "air0000", From: GraphID(0), To: GraphID(1)}}}})
	if e != nil || !changed.Committed {
		t.Fatal("changed source", e)
	}
	if _, _, e = countRead5653(rd, changed.Root, idx, 0, 0, 0); e == nil {
		t.Fatal("stale binding accepted")
	}
	if _, _, e = countRead5653(rd, g, idx, 0, 0, 0); e != nil {
		t.Fatal("historical refusal", e)
	}
	t.Logf("actual vertices%d labels%d edges%d capturePages%d captureBytes%d captureNs%d carrierCompressedB%d nativeNodeB%d nativeChunkB%d rootValueB%d selectedQueries%d positive%d logicalPayloadB%d queryNs%d SQL%d exact foreign/stale refused history preserved", n, L, len(es), pages, bytesRead, captureNs, stored, rr.NodeBytes, rr.ChunkBytes, r.ValueBytes, queries, positive, payload, elapsed, len(sqlControls))
}
