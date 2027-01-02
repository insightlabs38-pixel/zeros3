package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const one = uint64(1) << 63

type triple struct {
	a, b uint32
	typ  int8
}
type graph struct {
	name    string
	sha     [32]byte
	ids     []uint32
	edges   []triple
	off, to []uint32
}

func cmpT(a, b triple) int {
	if a.a != b.a {
		if a.a < b.a {
			return -1
		}
		return 1
	}
	if a.b != b.b {
		if a.b < b.b {
			return -1
		}
		return 1
	}
	return int(a.typ) - int(b.typ)
}
func parse(name string, raw []byte) graph {
	g := graph{name: name, sha: sha256.Sum256(raw)}
	ids := map[uint32]bool{}
	s := bufio.NewScanner(bytes.NewReader(raw))
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 3 {
			panic("source triple")
		}
		a, e := strconv.ParseUint(f[0], 10, 32)
		b, e2 := strconv.ParseUint(f[1], 10, 32)
		t, e3 := strconv.ParseInt(f[2], 10, 8)
		if e != nil || e2 != nil || e3 != nil || t < -1 || t > 2 {
			panic("source")
		}
		g.edges = append(g.edges, triple{uint32(a), uint32(b), int8(t)})
		ids[uint32(a)], ids[uint32(b)] = true, true
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	for i := range ids {
		g.ids = append(g.ids, i)
	}
	slices.Sort(g.ids)
	slices.SortFunc(g.edges, cmpT)
	at := map[uint32]uint32{}
	for i, v := range g.ids {
		at[v] = uint32(i)
	}
	g.off = make([]uint32, len(g.ids)+1)
	for _, e := range g.edges {
		g.off[at[e.a]+1]++
	}
	for i := 1; i < len(g.off); i++ {
		g.off[i] += g.off[i-1]
	}
	g.to = make([]uint32, len(g.edges))
	for i, e := range g.edges {
		g.to[i] = at[e.b]
	}
	return g
}
func load(p string) []graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	r := tar.NewReader(z)
	var gs []graph
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		n := filepath.Base(h.Name)
		if !strings.HasPrefix(n, "as-caida") || !strings.HasSuffix(n, ".txt") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil {
			panic(e)
		}
		gs = append(gs, parse(n, b))
	}
	slices.SortFunc(gs, func(a, b graph) int { return strings.Compare(a.name, b.name) })
	if len(gs) != 122 {
		panic(fmt.Sprint("actual windows ", len(gs)))
	}
	return gs
}

type mask5617 [2]uint64
type span5617 struct{ a, b int }

func (m mask5617) has(i int) bool { return i >= 0 && i < 122 && m[i>>6]&(uint64(1)<<uint(i&63)) != 0 }
func (m mask5617) spans() []span5617 {
	var out []span5617
	for i := 0; i < 122; {
		if !m.has(i) {
			i++
			continue
		}
		a := i
		for i < 122 && m.has(i) {
			i++
		}
		out = append(out, span5617{a, i})
	}
	return out
}
func code5617(m mask5617, mode int) []byte {
	if mode == 1 {
		return binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64([]byte{1}, m[0]), m[1])
	}
	s := m.spans()
	b := []byte{0}
	prev := 0
	for _, v := range s {
		b = binary.AppendUvarint(b, uint64(v.a-prev))
		b = binary.AppendUvarint(b, uint64(v.b-v.a))
		prev = v.b
	}
	return b
}
func decode5617(b []byte) mask5617 {
	if len(b) == 0 {
		panic("carrier")
	}
	var m mask5617
	if b[0] == 1 {
		if len(b) != 17 {
			panic("bitmap extent")
		}
		m[0] = binary.LittleEndian.Uint64(b[1:])
		m[1] = binary.LittleEndian.Uint64(b[9:])
		if m[1]>>58 != 0 {
			panic("bitmap bounds")
		}
		return m
	}
	if b[0] != 0 {
		panic("carrier kind")
	}
	b = b[1:]
	prev := 0
	for len(b) > 0 {
		a, n := binary.Uvarint(b)
		if n <= 0 || a > 122 {
			panic("start")
		}
		b = b[n:]
		l, n := binary.Uvarint(b)
		if n <= 0 || l == 0 || l > 122 {
			panic("length")
		}
		b = b[n:]
		start := prev + int(a)
		end := start + int(l)
		if end > 122 || start >= end || prev != 0 && start == prev {
			panic("canonical interval")
		}
		for i := start; i < end; i++ {
			m[i>>6] |= 1 << uint(i&63)
		}
		prev = end
	}
	return m
}
func select5617(b []byte, a, z int) int {
	if a < 0 || z < a || z > 122 {
		panic("query")
	}
	if b[0] == 1 {
		m := decode5617(b)
		n := 0
		for i := a; i < z; i++ {
			if m.has(i) {
				n++
			}
		}
		return n
	}
	b = b[1:]
	out, prev := 0, 0
	for len(b) > 0 {
		gap, n := binary.Uvarint(b)
		b = b[n:]
		l, n := binary.Uvarint(b)
		b = b[n:]
		lo := prev + int(gap)
		hi := lo + int(l)
		if lo >= z {
			break
		}
		out += max(0, min(hi, z)-max(lo, a))
		prev = hi
	}
	return out
}
func bitmapSelect5617(m mask5617, a, z int) int {
	n := 0
	for i := 0; i < 2; i++ {
		lo, hi := max(0, a-i*64), min(64, z-i*64)
		if lo >= hi {
			continue
		}
		var keep uint64 = ^uint64(0)
		if hi < 64 {
			keep = (uint64(1) << uint(hi)) - 1
		}
		keep &= ^((uint64(1) << uint(lo)) - 1)
		n += bits.OnesCount64(m[i] & keep)
	}
	return n
}
func TestNativeIntervalSet5640(t *testing.T) {
	gs := load(os.Getenv("ZS_CAIDA5640"))
	actual := map[triple]mask5617{}
	var axis []int64
	verts := map[uint64]bool{}
	for i, g := range gs {
		date := strings.TrimSuffix(strings.TrimPrefix(g.name, "as-caida"), ".txt")
		v, e := time.Parse("20060102", date)
		if e != nil {
			t.Fatal(e)
		}
		axis = append(axis, v.Unix())
		for _, a := range g.edges {
			m := actual[a]
			m[i>>6] |= 1 << uint(i&63)
			actual[a] = m
			verts[uint64(a.a)] = true
			verts[uint64(a.b)] = true
		}
	}
	axis = append(axis, axis[len(axis)-1]+86400)
	if !slices.IsSorted(axis) {
		t.Fatal("axis")
	}
	var axisData []byte
	for _, v := range axis {
		axisData = binary.BigEndian.AppendUint64(axisData, uint64(v))
	}
	axisHash := sha256.Sum256(axisData)
	gs = nil
	keys := make([]triple, 0, len(actual))
	for k := range actual {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, cmpT)
	ids := make([]uint64, 0, len(verts))
	for v := range verts {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	var spans int
	for _, m := range actual {
		spans += len(m.spans())
	}
	for _, packed := range []bool{false, true} {
		t.Run(fmt.Sprint(packed), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			dir := s.root // reopen exact native graph in same owned local store
			ar, e := s.RecordsCreate("immutable temporal observation axis")
			if e != nil {
				t.Fatal(e)
			}
			ares, e := s.RecordsCommit(ar.ID, &RecordBatch{Expect: ar.Gen, Ops: []RecordOp{{Op: "put", Key: "axis", Value: axisData}}})
			if e != nil || !ares.Committed {
				t.Fatal(e)
			}
			ar = ares.Root
			schema := GraphSchema{}
			for l := -1; l <= 2; l++ {
				schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", l+1)})
			}
			if packed {
				schema.EdgeProperties = []typedFieldJSON{{Name: "intervals", Type: TypedType{Kind: TypedBinary}}}
			} else {
				schema.EdgeProperties = []typedFieldJSON{{Name: "start", Type: TypedType{Kind: TypedInt64}}, {Name: "end", Type: TypedType{Kind: TypedInt64}}}
			}
			r, e := s.GraphCreate(&schema, fmt.Sprintf("observed axis %x", axisHash))
			if e != nil {
				t.Fatal(e)
			}
			gr, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			var f1, f2 uint32
			if packed {
				f1, _ = gr.def.property(gphEdges)("intervals")
			} else {
				f1, _ = gr.def.property(gphEdges)("start")
				f2, _ = gr.def.property(gphEdges)("end")
			}
			gr.Close()
			if f1 == 0 || !packed && f2 == 0 {
				t.Fatal("field IDs")
			}
			var vi, ei, si int
			var sp []span5617
			next := func() (*GraphItem, error) {
				if vi < len(ids) {
					id := ids[vi]
					vi++
					return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
				}
				if ei == len(keys) {
					return nil, nil
				}
				k := keys[ei]
				m := actual[k]
				edge := &GraphElement{Type: fmt.Sprintf("rel%d", k.typ+1), From: GraphID(uint64(k.a)), To: GraphID(uint64(k.b))}
				if packed {
					a, b := code5617(m, 0), code5617(m, 1)
					if len(b) < len(a) {
						a = b
					}
					edge.Set = []TypedCell{{f1, TypedBytes(a)}}
					ei++
				} else {
					if si == 0 {
						sp = m.spans()
					}
					v := sp[si]
					edge.Set = []TypedCell{{f1, TypedInt(axis[v.a])}, {f2, TypedInt(axis[v.b])}}
					si++
					if si == len(sp) {
						si = 0
						ei++
					}
				}
				return &GraphItem{Edge: edge}, nil
			}
			st := time.Now()
			res, e := s.GraphLoad(t.Context(), r.ID, next, GraphLoadOptions{Expect: r.Gen, Memory: 128 << 20, Note: fmt.Sprintf("axis %s@%d %x", ar.ID, ar.Gen, axisHash)})
			loadNs := time.Since(st).Nanoseconds()
			expected := spans
			if packed {
				expected = len(keys)
			}
			if e != nil || !res.Committed || res.Vertices != uint64(len(ids)) || res.Edges != uint64(expected) {
				t.Fatal("native loaded", e, expected)
			}
			r = res.Root
			check, e := s.GraphCheck(r.ID, r.Gen)
			if e != nil || check.Edges != uint64(expected) {
				t.Fatal("native proof", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			ad, e := s.RecordsOpen(ar.ID, ar.Gen)
			if e != nil {
				t.Fatal(e)
			}
			a, ok, e := ad.Get("axis")
			ad.Close()
			if e != nil || !ok || !bytes.Equal(a, axisData) {
				t.Fatal("axis root", e)
			}
			gr, e = s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer gr.Close()
			got := map[triple]mask5617{}
			var rows int
			st = time.Now()
			var fields []string
			if packed {
				fields = []string{"intervals"}
			} else {
				fields = []string{"start", "end"}
			}
			e = gr.Edges(GraphScan{Fields: fields}, func(v *GraphEdge) error {
				k := triple{uint32(v.From), uint32(v.To), int8(v.Type) - 2}
				// Rel0 is type1 (actual -1), rel3 is type4 (actual2).
				m := got[k]
				if packed {
					if len(v.Values) != 1 || v.Values[0].State != TypedPresent || m != (mask5617{}) {
						return fmt.Errorf("native packed shape")
					}
					m = decode5617(v.Values[0].B)
				} else {
					if len(v.Values) != 2 || v.Values[0].State != TypedPresent || v.Values[1].State != TypedPresent {
						return fmt.Errorf("native span shape")
					}
					a, ok := slices.BinarySearch(axis, v.Values[0].Int())
					b, ok2 := slices.BinarySearch(axis, v.Values[1].Int())
					if !ok || !ok2 || a >= b {
						return fmt.Errorf("span geometry")
					}
					for i := a; i < b; i++ {
						if m.has(i) {
							return fmt.Errorf("overlap")
						}
						m[i>>6] |= 1 << uint(i&63)
					}
				}
				got[k] = m
				rows++
				return nil
			})
			if e != nil || rows != expected || len(got) != len(actual) {
				t.Fatal("native scan", e, rows, len(got))
			}
			for k, m := range actual {
				if got[k] != m {
					t.Fatal("source interval identity")
				}
			}
			t.Logf("packed%t vertices%d edges%d sourceSpans%d nodeBytes%d chunkBytes%d spill%d chargedPeak%d loadNs%d reopenScanNs%d exact", packed, len(ids), expected, spans, res.NodeBytes, res.ChunkBytes, res.Spilled, res.Peak, loadNs, time.Since(st).Nanoseconds())
			qualifyQueries5640(t, gr, packed, fields, axis, actual, ids)
		})
	}
}

func qualifyQueries5640(t *testing.T, g *GraphReader, packed bool, fields []string, axis []int64, actual map[triple]mask5617, ids []uint64) {
	// Independent source adjacency by direction, exact underlying relation identity.
	near := [2]map[uint64][]triple{map[uint64][]triple{}, map[uint64][]triple{}}
	for k := range actual {
		near[0][uint64(k.a)] = append(near[0][uint64(k.a)], k)
		near[1][uint64(k.b)] = append(near[1][uint64(k.b)], k)
	}
	rng := rand.New(rand.NewPCG(5640, 266))
	active := func(e *GraphEdge, q int) (bool, int64) {
		if packed {
			b := e.Values[0].B
			return decode5617(b).has(q), int64(len(b))
		}
		return e.Values[0].Int() <= axis[q] && axis[q] < e.Values[1].Int(), 16
	}
	for dir := 0; dir < 2; dir++ {
		v := slices.Clone(ids)
		slices.SortFunc(v, func(a, b uint64) int {
			d := len(near[dir][b]) - len(near[dir][a])
			if d != 0 {
				return d
			}
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		seeds := append([]uint64(nil), v[:32]...)
		for range 96 {
			seeds = append(seeds, ids[rng.IntN(len(ids))])
		}
		var nrows, bytes, ns int64
		var answered int
		for _, a := range seeds {
			q := rng.IntN(122)
			want := map[triple]bool{}
			for _, k := range near[dir][a] {
				if actual[k].has(q) {
					want[k] = true
				}
			}
			got := map[triple]bool{}
			mode := GraphOut
			if dir == 1 {
				mode = GraphIn
			}
			st := time.Now()
			e := g.Adjacent(a, GraphAdjacency{Dir: mode, GraphScan: GraphScan{Fields: fields}}, func(e *GraphEdge, _ string) error {
				nrows++
				ok, n := active(e, q)
				bytes += n
				if ok {
					k := triple{uint32(e.From), uint32(e.To), int8(e.Type) - 2}
					if got[k] {
						return fmt.Errorf("duplicate visible relation")
					}
					got[k] = true
				}
				return nil
			})
			ns += time.Since(st).Nanoseconds()
			if e != nil || len(got) != len(want) {
				t.Fatal("selected geometry", dir, len(got), len(want), e)
			}
			for k := range want {
				if !got[k] {
					t.Fatal("selected relation")
				}
			}
			answered += len(got)
		}
		t.Logf("packed%t direction%d queries%d rows%d propertyB%d visible%d queryNs%d exact", packed, dir, len(seeds), nrows, bytes, answered, ns)
	}
	for _, q := range []int{0, 61, 121} {
		want := 0
		for _, m := range actual {
			if m.has(q) {
				want++
			}
		}
		got := map[triple]bool{}
		var b, rows int64
		st := time.Now()
		e := g.Edges(GraphScan{Fields: fields}, func(e *GraphEdge) error {
			rows++
			ok, n := active(e, q)
			b += n
			if ok {
				k := triple{uint32(e.From), uint32(e.To), int8(e.Type) - 2}
				if got[k] || !actual[k].has(q) {
					return fmt.Errorf("full visible relation")
				}
				got[k] = true
			}
			return nil
		})
		if e != nil || len(got) != want {
			t.Fatal("full instant match", q, e, len(got), want)
		}
		t.Logf("packed%t instant%d scanRows%d propertyB%d visible%d queryNs%d exact", packed, q, rows, b, len(got), time.Since(st).Nanoseconds())
	}
}
