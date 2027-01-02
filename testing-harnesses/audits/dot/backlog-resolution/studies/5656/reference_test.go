package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/csv"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

type arc5656 struct{ a, b, l int }
type count5656 map[int]uint64
type entry5656 struct {
	v int
	n uint64
}

func load5656(t *testing.T, p string) ([]arc5656, int, int) {
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = 9
	ids, ls := map[int]int{}, map[int]int{}
	var es []arc5656
	seen := map[arc5656]bool{}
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
		x := arc5656{ids[a], ids[b], ls[l]}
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
func cmp5656(a, b arc5656) int {
	if a.l != b.l {
		return a.l - b.l
	}
	if a.a != b.a {
		return a.a - b.a
	}
	return a.b - b.b
}

var lab5656Buf bytes.Buffer
var lab5656Writer *flate.Writer

func zip5656(raw []byte) []byte {
	lab5656Buf.Reset()
	if lab5656Writer == nil {
		w, e := flate.NewWriter(&lab5656Buf, flate.BestSpeed)
		if e != nil {
			panic(e)
		}
		lab5656Writer = w
	} else {
		lab5656Writer.Reset(&lab5656Buf)
	}
	if _, e := lab5656Writer.Write(raw); e != nil {
		panic(e)
	}
	if e := lab5656Writer.Close(); e != nil {
		panic(e)
	}
	return slices.Clone(lab5656Buf.Bytes())
}
func unzip5656(raw []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(raw))
	defer r.Close()
	return io.ReadAll(r)
}
func post5656(p []entry5656) []byte {
	var b []byte
	last := -1
	for _, x := range p {
		b = binary.AppendUvarint(b, uint64(x.v-last))
		b = binary.AppendUvarint(b, x.n)
		last = x.v
	}
	return b
}
func readPost5656(b []byte) (count5656, error) {
	m := count5656{}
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
func edges5656(a []arc5656) []byte {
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
func readEdges5656(b []byte, l int) ([]arc5656, error) {
	var out []arc5656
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
		out = append(out, arc5656{u, v, l})
	}
	return out, nil
}
func binding5656(g, i *RecordsRoot) string {
	return fmt.Sprintf("factorized-walk-count-v1 %s@%d:%x %s@%d:%x", g.ID, g.Gen, g.Commitment(), i.ID, i.Gen, i.Commitment())
}
func countRead5656(rd *RecordsReader, g, idx *RecordsRoot, a, l, b int) (uint64, int, error) {
	v, ok, e := rd.Get("binding")
	if e != nil || !ok || string(v) != binding5656(g, idx) {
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
		raw[i], e = unzip5656(v)
		if e != nil {
			return 0, 0, e
		}
	}
	x, e := readPost5656(raw[0])
	if e != nil {
		return 0, 0, e
	}
	y, e := readPost5656(raw[2])
	if e != nil {
		return 0, 0, e
	}
	es, e := readEdges5656(raw[1], l)
	if e != nil {
		return 0, 0, e
	}
	var n uint64
	for _, p := range es {
		n += x[p.a] * y[p.b]
	}
	return n, size, nil
}

type part5656 struct {
	in, out count5656
	edges   map[uint64]arc5656
}

func newFactors5656(L int) []part5656 {
	p := make([]part5656, L)
	for i := range p {
		p[i] = part5656{count5656{}, count5656{}, map[uint64]arc5656{}}
	}
	return p
}
func delta5656(p []part5656, id uint64, e arc5656, add bool) error {
	if e.l < 0 || e.l >= len(p) {
		return fmt.Errorf("edge label")
	}
	v := &p[e.l]
	if add {
		if _, ok := v.edges[id]; ok {
			return fmt.Errorf("duplicate ID")
		}
		v.edges[id] = e
		v.in[e.b]++
		v.out[e.a]++
	} else {
		if q, ok := v.edges[id]; !ok || q != e || v.in[e.b] == 0 || v.out[e.a] == 0 {
			return fmt.Errorf("missing edge")
		}
		delete(v.edges, id)
		v.in[e.b]--
		if v.in[e.b] == 0 {
			delete(v.in, e.b)
		}
		v.out[e.a]--
		if v.out[e.a] == 0 {
			delete(v.out, e.a)
		}
	}
	return nil
}
func full5656(g *GraphReader, L int) ([]part5656, error) {
	p := newFactors5656(L)
	e := g.Edges(GraphScan{Bare: true}, func(v *GraphEdge) error {
		return delta5656(p, v.ID, arc5656{int(v.From), int(v.To), int(v.Type) - 1}, true)
	})
	return p, e
}
func payload5656(p part5656) ([3][]byte, error) {
	var in, out []entry5656
	var edges []arc5656
	for k, v := range p.in {
		in = append(in, entry5656{k, v})
	}
	for k, v := range p.out {
		out = append(out, entry5656{k, v})
	}
	for _, e := range p.edges {
		edges = append(edges, e)
	}
	slices.SortFunc(in, func(a, b entry5656) int { return a.v - b.v })
	slices.SortFunc(out, func(a, b entry5656) int { return a.v - b.v })
	slices.SortFunc(edges, cmp5656)
	for i := 1; i < len(edges); i++ {
		if edges[i] == edges[i-1] {
			return [3][]byte{}, fmt.Errorf("duplicate route tuple outside control")
		}
	}
	return [3][]byte{zip5656(post5656(in)), zip5656(edges5656(edges)), zip5656(post5656(out))}, nil
}
func sourceBinding5656(g *RecordsRoot) string {
	return fmt.Sprintf("typed-count-delta-v1 %s@%d:%x", g.ID, g.Gen, g.Commitment())
}
func sourceCount5656(rd *RecordsReader, g *RecordsRoot, a, l, b int) (uint64, error) {
	k, ok, e := rd.Get("binding")
	if e != nil || !ok || string(k) != sourceBinding5656(g) {
		return 0, fmt.Errorf("binding")
	}
	var v [3][]byte
	for i, key := range []string{fmt.Sprintf("I%04d", a), fmt.Sprintf("M%04d", l), fmt.Sprintf("O%04d", b)} {
		p, ok, e := rd.Get(key)
		if e != nil || !ok {
			return 0, fmt.Errorf("factor")
		}
		v[i], e = unzip5656(p)
		if e != nil {
			return 0, e
		}
	}
	x, e := readPost5656(v[0])
	if e != nil {
		return 0, e
	}
	y, e := readPost5656(v[2])
	if e != nil {
		return 0, e
	}
	z, e := readEdges5656(v[1], l)
	if e != nil {
		return 0, e
	}
	var n uint64
	for _, r := range z {
		n += x[r.a] * y[r.b]
	}
	return n, nil
}
func TestNativeFactorizedDelta5656(t *testing.T) {
	es, n, L := load5656(t, os.Getenv("ZS_ROUTE5656"))
	schema := GraphSchema{}
	for i := range L {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("air%04d", i)})
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	g, e := s.GraphCreate(&schema, "actual routes delta factorization")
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
	if e != nil || !res.Committed {
		t.Fatal(e)
	}
	g = res.Root
	gr, e := s.GraphOpen(g.ID, g.Gen)
	if e != nil {
		t.Fatal(e)
	}
	p, e := full5656(gr, L)
	if e != nil {
		t.Fatal(e)
	}
	gr.Close()
	var original []struct {
		id uint64
		a  arc5656
	}
	for _, v := range p {
		for id, e := range v.edges {
			original = append(original, struct {
				id uint64
				a  arc5656
			}{id, e})
		}
	}
	slices.SortFunc(original, func(a, b struct {
		id uint64
		a  arc5656
	}) int {
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	var actual []arc5656
	for _, v := range original {
		actual = append(actual, v.a)
	}
	slices.SortFunc(actual, cmp5656)
	slices.SortFunc(es, cmp5656)
	if !slices.Equal(actual, es) {
		t.Fatal("initial source identity")
	}
	carrier, e := s.RecordsCreate("test-only exact factorization delta")
	if e != nil {
		t.Fatal(e)
	}
	var pending []struct {
		id uint64
		a  arc5656
	}
	var previousG, previousC *RecordsRoot
	permutation := rand.New(rand.NewPCG(5656, 71)).Perm(len(original))
	at := 0
	for epoch, size := range []int{0, 1, -1, 20, -20, 200, -200, 1000, -1000} {
		changed := map[int]bool{}
		var diffNs int64
		old := g
		previousG, previousC = g, carrier
		if epoch == 0 {
			for l := range L {
				changed[l] = true
			}
		} else {
			b := &GraphBatch{Expect: g.Gen}
			if size > 0 {
				pending = nil
				for i := 0; i < size; i++ {
					v := original[permutation[at]]
					at++
					pending = append(pending, v)
					id := v.id
					b.Ops = append(b.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &id}})
				}
			} else {
				for _, v := range pending {
					x := v.a
					b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: fmt.Sprintf("air%04d", x.l), From: GraphID(uint64(x.a)), To: GraphID(uint64(x.b))}})
				}
			}
			res, e = s.GraphCommit(g.ID, b)
			if e != nil || !res.Committed {
				t.Fatal("native graph delta", epoch, e)
			}
			g = res.Root
			a, e := s.GraphOpen(old.ID, old.Gen)
			if e != nil {
				t.Fatal(e)
			}
			z, e := s.GraphOpen(g.ID, g.Gen)
			if e != nil {
				t.Fatal(e)
			}
			st := time.Now()
			callbacks := 0
			e = GraphDiff(a, z, GraphScan{Bare: true}, func(c *GraphChange) error {
				if c.FromV != nil || c.ToV != nil {
					return fmt.Errorf("unexpected vertex delta")
				}
				callbacks++
				if c.FromE != nil {
					v := c.FromE
					l := int(v.Type) - 1
					changed[l] = true
					if e := delta5656(p, v.ID, arc5656{int(v.From), int(v.To), l}, false); e != nil {
						return e
					}
				}
				if c.ToE != nil {
					v := c.ToE
					l := int(v.Type) - 1
					changed[l] = true
					if e := delta5656(p, v.ID, arc5656{int(v.From), int(v.To), l}, true); e != nil {
						return e
					}
				}
				return nil
			})
			diffNs = time.Since(st).Nanoseconds()
			a.Close()
			z.Close()
			if e != nil || callbacks != max(size, -size) {
				t.Fatal("native exact diff", epoch, callbacks, e)
			}
		}
		ch, e := s.GraphCheck(g.ID, g.Gen)
		if e != nil {
			t.Fatal(e)
		}
		z, e := s.GraphOpen(g.ID, g.Gen)
		if e != nil {
			t.Fatal(e)
		}
		st := time.Now()
		fresh, e := full5656(z, L)
		z.Close()
		if e != nil {
			t.Fatal(e)
		}
		freshNs := time.Since(st).Nanoseconds()
		b := &RecordBatch{Expect: carrier.Gen, Ops: []RecordOp{{Op: "put", Key: "binding", Value: []byte(sourceBinding5656(g))}}}
		var fullBytes, changedBytes, edgeCount int
		expected := map[string][]byte{}
		for l := range L {
			a, e := payload5656(p[l])
			if e != nil {
				t.Fatal(e)
			}
			f, e := payload5656(fresh[l])
			if e != nil {
				t.Fatal(e)
			}
			edgeCount += len(fresh[l].edges)
			for i, prefix := range []string{"I", "M", "O"} {
				k := fmt.Sprintf("%s%04d", prefix, l)
				if !bytes.Equal(a[i], f[i]) {
					t.Fatal("factorized actual source output", epoch, l, i)
				}
				expected[k] = f[i]
				fullBytes += len(f[i])
				if changed[l] {
					changedBytes += len(a[i])
					b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: a[i]})
				}
			}
		}
		if uint64(edgeCount) != ch.Edges {
			t.Fatal("whole proof count")
		}
		rr, e := s.RecordsCommit(carrier.ID, b)
		if e != nil || !rr.Committed {
			t.Fatal("native carrier", e)
		}
		carrier = rr.Root
		rd, e := s.RecordsOpen(carrier.ID, carrier.Gen)
		if e != nil {
			t.Fatal(e)
		}
		for k, w := range expected {
			v, ok, e := rd.Get(k)
			if e != nil || !ok || !bytes.Equal(v, w) {
				t.Fatal("native factor bytes", epoch, k, e)
			}
		}
		rng := rand.New(rand.NewPCG(5656, uint64(epoch)+1))
		var checks int
		for range 128 {
			a, l, c := rng.IntN(L), rng.IntN(L), rng.IntN(L)
			var w uint64
			for _, v := range fresh[l].edges {
				w += fresh[a].in[v.a] * fresh[c].out[v.b]
			}
			z, e := sourceCount5656(rd, g, a, l, c)
			if e != nil || z != w {
				t.Fatal("selected count", epoch, w, z, e)
			}
			checks++
		}
		rd.Close()
		if epoch > 0 {
			oldrd, e := s.RecordsOpen(previousC.ID, previousC.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = sourceCount5656(oldrd, g, 0, 0, 0); e == nil {
				t.Fatal("stale accepted")
			}
			if _, e = sourceCount5656(oldrd, previousG, 0, 0, 0); e != nil {
				t.Fatal("historical refused", e)
			}
			oldrd.Close()
		}
		t.Logf("epoch%d actualEdges%d edits%d changedLabels%d fullPayloadB%d deltaPayloadB%d nativeNodeB%d nativeChunkB%d fullScanNs%d sourceDiffNs%d selectedQueries%d exact", epoch, edgeCount, size, len(changed), fullBytes, changedBytes, rr.NodeBytes, rr.ChunkBytes, freshNs, diffNs, checks)
	}
}
