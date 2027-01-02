package main

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type road5556 struct {
	ids   []uint64
	at    map[uint64]int
	edges [][2]int
	adj   [][]int
}

func load5556(t *testing.T, path string) road5556 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	r := road5556{at: map[uint64]int{}}
	for sc.Scan() {
		var a, b uint64
		var typ string
		n, e := fmt.Sscan(sc.Text(), &typ, &a, &b)
		if typ == "v" && n == 2 {
			if _, ok := r.at[a]; ok {
				t.Fatal("duplicate vertex")
			}
			r.at[a] = len(r.ids)
			r.ids = append(r.ids, a)
			r.adj = append(r.adj, nil)
		} else if typ == "e" && n == 3 && e == nil {
			x, ok := r.at[a]
			y, ok2 := r.at[b]
			if !ok || !ok2 || a >= b {
				t.Fatal("source edge")
			}
			r.edges = append(r.edges, [2]int{x, y})
			r.adj[x] = append(r.adj[x], y)
			r.adj[y] = append(r.adj[y], x)
		} else {
			t.Fatal("source line", sc.Text(), n, e)
		}
	}
	if sc.Err() != nil || len(r.ids) != 4096 {
		t.Fatal("source fixture", sc.Err(), len(r.ids))
	}
	for _, a := range r.adj {
		slices.Sort(a)
	}
	return r
}
func dist5556(adj [][]int, s int) []uint16 {
	d := make([]uint16, len(adj))
	for i := range d {
		d[i] = math.MaxUint16
	}
	d[s] = 0
	q := []int{s}
	for i := 0; i < len(q); i++ {
		v := q[i]
		for _, u := range adj[v] {
			if d[u] == math.MaxUint16 {
				d[u] = d[v] + 1
				q = append(q, u)
			}
		}
	}
	return d
}

type proof5556 struct {
	root          []byte
	vertices      []uint64
	edgeKeys      []string
	nodes, chunks map[[32]byte][]byte
	repeatBytes   int64
}

func (p *proof5556) collect(rd *RecordsReader, key string, body bool) error {
	ref := rd.root.tree
	for ref.n > 0 {
		b, e := rd.s.volLoad(ref, nil)
		if e != nil {
			return e
		}
		if sha256.Sum256(b) != ref.sum || len(b) != int(ref.n) {
			return fmt.Errorf("native node identity")
		}
		p.repeatBytes += int64(len(b)) + 4
		p.nodes[ref.sum] = b
		x, e := recMap.parse(b, ref.level)
		if e != nil || len(x.keys) == 0 {
			return fmt.Errorf("native node")
		}
		if x.kids != nil {
			if key < x.keys[0] {
				return fmt.Errorf("absent")
			}
			ref = x.kids[x.at(key)]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, key)
		if !ok {
			return fmt.Errorf("absent")
		}
		v, e := recDecode(x.vals[at])
		if e != nil {
			return e
		}
		if body && v.chunked() {
			for _, c := range v.chunks {
				bb, e := rd.s.casReadH(c.sum, nil, nil)
				if e != nil || len(bb) != int(c.n) || sha256.Sum256(bb) != c.sum {
					return fmt.Errorf("native chunk")
				}
				p.repeatBytes += int64(len(bb)) + 4
				p.chunks[c.sum] = bb
			}
		}
		return nil
	}
	return fmt.Errorf("absent")
}
func makeProof5556(g *GraphReader, vertices []uint64, edges []string) (*proof5556, error) {
	defer g.rd.s.beginRead()()
	p := &proof5556{root: bytes.Clone(g.Root().raw), vertices: append([]uint64(nil), vertices...), edgeKeys: append([]string(nil), edges...), nodes: map[[32]byte][]byte{}, chunks: map[[32]byte][]byte{}}
	if e := p.collect(g.rd, gphDefNames, true); e != nil {
		return nil, e
	}
	for _, v := range vertices {
		if e := p.collect(g.rd, gphVertexKey(v), false); e != nil {
			return nil, e
		}
	}
	for _, k := range edges {
		l, e := gphLinkOf(k)
		if e != nil {
			return nil, e
		}
		if e = p.collect(g.rd, k, false); e != nil {
			return nil, e
		}
		if e = p.collect(g.rd, gphPlaceKey(l.id), true); e != nil {
			return nil, e
		}
	}
	return p, nil
}
func (p *proof5556) wire() []byte {
	b := []byte("GPW1")
	for _, v := range []int{len(p.root), len(p.vertices), len(p.nodes), len(p.chunks)} {
		b = binary.LittleEndian.AppendUint32(b, uint32(v))
	}
	b = append(b, p.root...)
	for _, v := range p.vertices {
		b = binary.LittleEndian.AppendUint64(b, v)
	}
	for _, key := range p.edgeKeys {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(key)))
		b = append(b, key...)
	}
	for _, m := range []map[[32]byte][]byte{p.nodes, p.chunks} {
		ids := make([][32]byte, 0, len(m))
		for k := range m {
			ids = append(ids, k)
		}
		slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
		for _, k := range ids {
			v := m[k]
			b = binary.LittleEndian.AppendUint32(b, uint32(len(v)))
			b = append(b, v...)
		}
	}
	return b
}

type receipt5556 struct {
	Hops, Nodes, Chunks, OutsideRows int
	OutsideInline                    int64
}

func verify5556(raw []byte, root [32]byte, start, end uint64, allowed []uint32, simple bool, maxBytes, maxHops int) (receipt5556, error) {
	var out receipt5556
	bad := fmt.Errorf("invalid path existence proof")
	if len(raw) < 20 || len(raw) > maxBytes || string(raw[:4]) != "GPW1" || maxHops < 0 {
		return out, bad
	}
	rootN, vertices, nodes, chunks := int(binary.LittleEndian.Uint32(raw[4:])), int(binary.LittleEndian.Uint32(raw[8:])), int(binary.LittleEndian.Uint32(raw[12:])), int(binary.LittleEndian.Uint32(raw[16:]))
	raw = raw[20:]
	if rootN <= 0 || rootN > len(raw) || vertices <= 0 || vertices-1 > maxHops || nodes <= 0 || nodes > 4096 || chunks > 4096 || chunks < 0 {
		return out, bad
	}
	r, e := parseRecordsRoot(raw[:rootN])
	if e != nil || r.Commitment() != root || !r.graph() {
		return out, bad
	}
	raw = raw[rootN:]
	if vertices > len(raw)/8 {
		return out, bad
	}
	vs := make([]uint64, vertices)
	seen := map[uint64]bool{}
	for i := range vs {
		v := binary.LittleEndian.Uint64(raw)
		raw = raw[8:]
		if simple && seen[v] {
			return out, bad
		}
		seen[v] = true
		vs[i] = v
	}
	if vs[0] != start || vs[len(vs)-1] != end {
		return out, bad
	}
	next := func() ([]byte, error) {
		if len(raw) < 4 {
			return nil, bad
		}
		n := uint64(binary.LittleEndian.Uint32(raw))
		raw = raw[4:]
		if n == 0 || n > uint64(len(raw)) {
			return nil, bad
		}
		v := raw[:n]
		raw = raw[n:]
		return v, nil
	}
	es := make([]string, vertices-1)
	for i := range es {
		b, e := next()
		if e != nil || b[0] != gphPartEdge[0] || recKeyOK(string(b)) != nil {
			return out, bad
		}
		es[i] = string(b)
	}
	dict := func(n int) (map[[32]byte][]byte, error) {
		m := make(map[[32]byte][]byte, n)
		var last [32]byte
		for i := 0; i < n; i++ {
			v, e := next()
			if e != nil {
				return nil, bad
			}
			d := sha256.Sum256(v)
			if i > 0 && bytes.Compare(last[:], d[:]) >= 0 {
				return nil, bad
			}
			m[d] = v
			last = d
		}
		return m, nil
	}
	pages, e := dict(nodes)
	if e != nil {
		return out, e
	}
	parts, e := dict(chunks)
	if e != nil || len(raw) != 0 {
		return out, bad
	}
	used := map[[32]byte]bool{}
	usedParts := map[[32]byte]bool{}
	wanted := map[string]bool{gphDefNames: true}
	leafs := map[[32]byte]*ftNode{}
	// Each lookup exposes only membership metadata; full node bytes are explicit evidence.
	find := func(key string) (recVal, error) {
		ref := r.tree
		var lo, hi string
		for ref.n > 0 {
			b, ok := pages[ref.sum]
			if !ok || len(b) != int(ref.n) || ref.level == volRunLevel {
				return recVal{}, bad
			}
			used[ref.sum] = true
			x, e := recMap.parse(b, ref.level)
			if e != nil || len(x.keys) == 0 || lo != "" && x.keys[0] != lo || hi != "" && x.keys[len(x.keys)-1] >= hi {
				return recVal{}, bad
			}
			if x.kids != nil {
				if key < x.keys[0] {
					return recVal{}, bad
				}
				i := x.at(key)
				lo = x.keys[i]
				if i+1 < len(x.keys) {
					hi = x.keys[i+1]
				}
				ref = x.kids[i]
				continue
			}
			leafs[ref.sum] = x
			i, ok := slices.BinarySearch(x.keys, key)
			if !ok {
				return recVal{}, bad
			}
			return recDecode(x.vals[i])
		}
		return recVal{}, bad
	}
	body := func(v recVal) ([]byte, error) {
		if !v.chunked() {
			return v.inline, nil
		}
		if v.length() > int64(maxBytes) {
			return nil, bad
		}
		b := make([]byte, 0, v.length())
		for _, c := range v.chunks {
			q, ok := parts[c.sum]
			if !ok || len(q) != int(c.n) || len(q) > maxBytes-len(b) {
				return nil, bad
			}
			usedParts[c.sum] = true
			b = append(b, q...)
		}
		if int64(len(b)) != v.length() || sha256.Sum256(b) != v.sum() {
			return nil, bad
		}
		return b, nil
	}
	v, e := find(gphDefNames)
	if e != nil {
		return out, e
	}
	nameBody, e := body(v)
	if e != nil {
		return out, e
	}
	var names gphNames
	if e = exactJSON(nameBody, &names); e != nil || len(names.Types) == 0 {
		return out, bad
	}
	for _, id := range vs {
		key := gphVertexKey(id)
		wanted[key] = true
		if _, e = find(key); e != nil {
			return out, e
		}
	}
	for i, k := range es {
		l, e := gphLinkOf(k)
		if e != nil || l.key() != k || l.typ == 0 || int(l.typ) > len(names.Types) || len(allowed) > 0 && !slices.Contains(allowed, l.typ) {
			return out, bad
		}
		a, b := vs[i], vs[i+1]
		if !(l.from == a && l.to == b) && !(names.Types[l.typ-1].Undirected && l.from == b && l.to == a) {
			return out, bad
		}
		wanted[k] = true
		if _, e = find(k); e != nil {
			return out, e
		}
		place := gphPlaceKey(l.id)
		wanted[place] = true
		v, e := find(place)
		if e != nil {
			return out, e
		}
		pb, e := body(v)
		if e != nil || !bytes.Equal(pb, l.ends()) {
			return out, bad
		}
	}
	if len(used) != len(pages) || len(usedParts) != len(parts) {
		return out, bad
	}
	for _, x := range leafs {
		for i, k := range x.keys {
			if !wanted[k] {
				v, e := recDecode(x.vals[i])
				if e != nil {
					return out, e
				}
				out.OutsideRows++
				if !v.chunked() {
					out.OutsideInline += v.length()
				}
			}
		}
	}
	out.Hops = len(es)
	out.Nodes = len(pages)
	out.Chunks = len(parts)
	return out, nil
}
func path5556(r road5556, s, t int) []uint64 {
	p := make([]int, len(r.ids))
	for i := range p {
		p[i] = -1
	}
	p[s] = s
	q := []int{s}
	for i := 0; i < len(q) && p[t] < 0; i++ {
		u := q[i]
		for _, v := range r.adj[u] {
			if p[v] < 0 {
				p[v] = u
				q = append(q, v)
			}
		}
	}
	if p[t] < 0 {
		panic("source path")
	}
	var out []uint64
	for v := t; ; v = p[v] {
		out = append(out, r.ids[v])
		if v == s {
			break
		}
	}
	slices.Reverse(out)
	return out
}
func TestNativePathWitness5556(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZS_ROAD5556"), "*.subset"))
	if e != nil || len(files) != 2 {
		t.Fatal("fixtures")
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			r := load5556(t, file)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			schema := &GraphSchema{Types: []GraphType{{Name: "road", Undirected: true, Unique: true}}}
			root, e := s.GraphCreate(schema, "actual road proof")
			if e != nil {
				t.Fatal(e)
			}
			b := &GraphBatch{Expect: root.Gen}
			for _, id := range r.ids {
				v := id
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
			}
			res, e := s.GraphCommit(root.ID, b)
			if e != nil {
				t.Fatal(e)
			}
			root = res.Root
			b = &GraphBatch{Expect: root.Gen}
			for _, p := range r.edges {
				a, c := r.ids[p[0]], r.ids[p[1]]
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "road", From: GraphID(a), To: GraphID(c)}})
			}
			res, e = s.GraphCommit(root.ID, b)
			if e != nil {
				t.Fatal(e)
			}
			root = res.Root
			g, e := s.GraphOpen(root.ID, root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer g.Close()
			edges := map[[2]uint64]string{}
			if e = g.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
				k := [2]uint64{min(x.From, x.To), max(x.From, x.To)}
				if _, ok := edges[k]; ok {
					return fmt.Errorf("duplicate edge")
				}
				edges[k] = x.Place()
				return nil
			}); e != nil || len(edges) != len(r.edges) {
				t.Fatal("native graph", e)
			}
			rng := rand.New(rand.NewPCG(5556, 262))
			var total, repeated int64
			var hops, nodes, outside int
			var batch []*proof5556
			var requests [][2]uint64
			for i := 0; i < 12; i++ {
				a, c := rng.IntN(len(r.ids)), rng.IntN(len(r.ids))
				vs := path5556(r, a, c)
				keys := make([]string, len(vs)-1)
				for j := range keys {
					keys[j] = edges[[2]uint64{min(vs[j], vs[j+1]), max(vs[j], vs[j+1])}]
					if keys[j] == "" {
						t.Fatal("edge key")
					}
				}
				p, e := makeProof5556(g, vs, keys)
				if e != nil {
					t.Fatal(e)
				}
				wire := p.wire()
				copyProof := &proof5556{root: p.root, vertices: p.vertices, edgeKeys: p.edgeKeys, nodes: map[[32]byte][]byte{}, chunks: map[[32]byte][]byte{}}
				for h, v := range p.nodes {
					copyProof.nodes[h] = v
				}
				for h, v := range p.chunks {
					copyProof.chunks[h] = v
				}
				batch = append(batch, copyProof)
				requests = append(requests, [2]uint64{vs[0], vs[len(vs)-1]})
				receipt, e := verify5556(wire, root.Commitment(), vs[0], vs[len(vs)-1], []uint32{1}, true, 16<<20, 256)
				if e != nil || receipt.Hops != len(keys) {
					t.Fatal("offline receipt", e, receipt)
				}
				total += int64(len(wire))
				repeated += p.repeatBytes
				hops += receipt.Hops
				nodes += receipt.Nodes
				outside += receipt.OutsideRows
				if _, e = verify5556(wire, root.Commitment(), vs[0], vs[len(vs)-1]^1, []uint32{1}, true, 16<<20, 256); e == nil {
					t.Fatal("wrong endpoint")
				}
				if _, e = verify5556(wire, root.Commitment(), vs[0], vs[len(vs)-1], []uint32{1}, true, 16<<20, 256); e != nil {
					t.Fatal(e)
				}
				if _, e = verify5556(wire[:len(wire)-1], root.Commitment(), vs[0], vs[len(vs)-1], []uint32{1}, true, 16<<20, 256); e == nil {
					t.Fatal("truncated")
				}
				if len(vs) > 1 {
					if _, e = verify5556(wire, root.Commitment(), vs[0], vs[len(vs)-1], []uint32{2}, true, 16<<20, 256); e == nil {
						t.Fatal("type")
					}
				}
				wrong := root.Commitment()
				wrong[0] ^= 1
				if _, e = verify5556(wire, wrong, vs[0], vs[len(vs)-1], []uint32{1}, true, 16<<20, 256); e == nil {
					t.Fatal("untrusted root")
				}
				for id := range p.nodes {
					delete(p.nodes, id)
					break
				}
				if _, e = verify5556(p.wire(), root.Commitment(), vs[0], vs[len(vs)-1], []uint32{1}, true, 16<<20, 256); e == nil {
					t.Fatal("omitted needed node")
				}
			}
			raw, e := batchWire5563(batch)
			if e != nil {
				t.Fatal(e)
			}
			expanded, e := verifyBatch5563(raw, root.Commitment(), requests, 16<<20, 32<<20)
			if e != nil || expanded != total {
				t.Fatal("shared batch exact", e, expanded, total)
			}
			var z bytes.Buffer
			zw, _ := zlib.NewWriterLevel(&z, zlib.BestSpeed)
			if _, e = zw.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = zw.Close(); e != nil {
				t.Fatal(e)
			}
			zr, e := zlib.NewReader(bytes.NewReader(z.Bytes()))
			if e != nil {
				t.Fatal(e)
			}
			decoded, e := io.ReadAll(io.LimitReader(zr, int64(len(raw))+1))
			if e != nil || !bytes.Equal(decoded, raw) {
				t.Fatal("bounded decode", e)
			}
			if e = zr.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = verifyBatch5563(decoded, root.Commitment(), requests, 16<<20, 32<<20); e != nil {
				t.Fatal(e)
			}
			if _, e = verifyBatch5563(raw[:len(raw)-1], root.Commitment(), requests, 16<<20, 32<<20); e == nil {
				t.Fatal("batch truncation")
			}
			wrong := append([][2]uint64(nil), requests...)
			wrong[0][1] ^= 1
			if _, e = verifyBatch5563(raw, root.Commitment(), wrong, 16<<20, 32<<20); e == nil {
				t.Fatal("batch wrong endpoint")
			}
			if _, e = verifyBatch5563(raw, root.Commitment(), requests, 16<<20, int(total)-1); e == nil {
				t.Fatal("expanded byte cap")
			}
			if _, e = verifyBatch5563(raw, root.Commitment(), requests, len(raw)-1, 32<<20); e == nil {
				t.Fatal("carrier byte cap")
			}
			t.Logf("batch source%s independent%d shared%d packed%d expanded%d queries%d", filepath.Base(file), total, len(raw), z.Len(), expanded, len(batch))
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal("deep proof source", e, q)
			}
			t.Logf("native path source%s queries12 hops%d uniqueProofBytes%d repeatedRawMembershipBytes%d uniqueNodes%d outsideRows%d", filepath.Base(file), hops, total, repeated, nodes, outside)
		})
	}
	// Explicit directed edge cannot be used in reverse unless schema says undirected.
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "d"}, {Name: "u", Undirected: true}}}, "mixed")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for i := uint64(0); i < 3; i++ {
		v := i
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	q, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = q.Root
	q, e = s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "insert", Edge: &GraphElement{Type: "d", From: GraphID(0), To: GraphID(1)}}, {Op: "insert", Edge: &GraphElement{Type: "u", From: GraphID(1), To: GraphID(2)}}}})
	if e != nil {
		t.Fatal(e)
	}
	r = q.Root
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var d, u string
	if e = g.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		if x.Type == 1 {
			d = x.Place()
		} else {
			u = x.Place()
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		v  []uint64
		k  []string
		ok bool
	}{{[]uint64{0, 1, 2}, []string{d, u}, true}, {[]uint64{2, 1}, []string{u}, true}, {[]uint64{1, 0}, []string{d}, false}} {
		p, e := makeProof5556(g, c.v, c.k)
		if e != nil {
			t.Fatal(e)
		}
		_, e = verify5556(p.wire(), r.Commitment(), c.v[0], c.v[len(c.v)-1], nil, true, 16<<20, 256)
		if (e == nil) != c.ok {
			t.Fatal("direction", e, c.ok)
		}
	}
}

// Batch carrier shares only native verified bytes; request endpoints remain external.
func sorted5563(m map[[32]byte][]byte) [][32]byte {
	a := make([][32]byte, 0, len(m))
	for k := range m {
		a = append(a, k)
	}
	slices.SortFunc(a, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	return a
}
func batchWire5563(batch []*proof5556) ([]byte, error) {
	if len(batch) == 0 || len(batch) > 64 {
		return nil, fmt.Errorf("batch count")
	}
	root := batch[0].root
	nodes, chunks := map[[32]byte][]byte{}, map[[32]byte][]byte{}
	for _, p := range batch {
		if !bytes.Equal(root, p.root) {
			return nil, fmt.Errorf("mixed roots")
		}
		for _, m := range []struct{ dst, src map[[32]byte][]byte }{{nodes, p.nodes}, {chunks, p.chunks}} {
			for h, v := range m.src {
				if sha256.Sum256(v) != h {
					return nil, fmt.Errorf("dictionary identity")
				}
				m.dst[h] = v
			}
		}
	}
	b := []byte("GPB1")
	put := func(v int) { b = binary.LittleEndian.AppendUint32(b, uint32(v)) }
	item := func(v []byte) { put(len(v)); b = append(b, v...) }
	put(len(batch))
	item(root)
	for _, m := range []map[[32]byte][]byte{nodes, chunks} {
		put(len(m))
		for _, h := range sorted5563(m) {
			item(m[h])
		}
	}
	for _, p := range batch {
		put(len(p.vertices))
		for _, v := range p.vertices {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
		for _, k := range p.edgeKeys {
			item([]byte(k))
		}
		for _, m := range []map[[32]byte][]byte{p.nodes, p.chunks} {
			put(len(m))
			for _, h := range sorted5563(m) {
				b = append(b, h[:]...)
			}
		}
	}
	return b, nil
}
func verifyBatch5563(raw []byte, root [32]byte, requests [][2]uint64, capBytes, capExpanded int) (int64, error) {
	bad := fmt.Errorf("invalid shared path carrier")
	if len(raw) < 12 || len(raw) > capBytes || string(raw[:4]) != "GPB1" || len(requests) == 0 || len(requests) > 64 || capExpanded < 0 {
		return 0, bad
	}
	raw = raw[4:]
	number := func(max int) (int, error) {
		if len(raw) < 4 {
			return 0, bad
		}
		n := uint64(binary.LittleEndian.Uint32(raw))
		raw = raw[4:]
		if n > uint64(max) {
			return 0, bad
		}
		return int(n), nil
	}
	item := func() ([]byte, error) {
		n, e := number(len(raw))
		if e != nil || n == 0 || n > len(raw) {
			return nil, bad
		}
		v := raw[:n]
		raw = raw[n:]
		return v, nil
	}
	n, e := number(64)
	if e != nil || n != len(requests) {
		return 0, bad
	}
	r, e := item()
	if e != nil {
		return 0, e
	}
	dict := func() (map[[32]byte][]byte, error) {
		n, e := number(4096)
		if e != nil {
			return nil, e
		}
		m := map[[32]byte][]byte{}
		var last [32]byte
		for i := 0; i < n; i++ {
			b, e := item()
			if e != nil {
				return nil, e
			}
			h := sha256.Sum256(b)
			if i != 0 && bytes.Compare(last[:], h[:]) >= 0 {
				return nil, bad
			}
			m[h] = b
			last = h
		}
		return m, nil
	}
	nodes, e := dict()
	if e != nil {
		return 0, e
	}
	chunks, e := dict()
	if e != nil {
		return 0, e
	}
	usedN, usedC := map[[32]byte]bool{}, map[[32]byte]bool{}
	var expanded int64
	getRefs := func(src map[[32]byte][]byte, used map[[32]byte]bool) (map[[32]byte][]byte, error) {
		n, e := number(4096)
		if e != nil || n > len(raw)/32 {
			return nil, bad
		}
		m := map[[32]byte][]byte{}
		var last [32]byte
		for i := 0; i < n; i++ {
			var h [32]byte
			copy(h[:], raw[:32])
			raw = raw[32:]
			v, ok := src[h]
			if !ok || i > 0 && bytes.Compare(last[:], h[:]) >= 0 {
				return nil, bad
			}
			last = h
			m[h] = v
			used[h] = true
		}
		return m, nil
	}
	for _, q := range requests {
		nv, e := number(257)
		if e != nil || nv == 0 || nv > len(raw)/8 {
			return 0, bad
		}
		p := &proof5556{root: r, vertices: make([]uint64, nv), edgeKeys: make([]string, nv-1)}
		for i := range p.vertices {
			p.vertices[i] = binary.LittleEndian.Uint64(raw)
			raw = raw[8:]
		}
		for i := range p.edgeKeys {
			b, e := item()
			if e != nil {
				return 0, e
			}
			p.edgeKeys[i] = string(b)
		}
		p.nodes, e = getRefs(nodes, usedN)
		if e != nil {
			return 0, e
		}
		p.chunks, e = getRefs(chunks, usedC)
		if e != nil {
			return 0, e
		}
		// Precompute reconstructed length before allocating individual wire.
		need := int64(20 + len(r) + 8*len(p.vertices))
		for _, k := range p.edgeKeys {
			need += 4 + int64(len(k))
		}
		for _, m := range []map[[32]byte][]byte{p.nodes, p.chunks} {
			for _, v := range m {
				need += 4 + int64(len(v))
			}
		}
		if need > int64(capExpanded)-expanded || need > 16<<20 {
			return 0, bad
		}
		w := p.wire()
		if int64(len(w)) != need {
			return 0, bad
		}
		if _, e = verify5556(w, root, q[0], q[1], []uint32{1}, true, 16<<20, 256); e != nil {
			return 0, e
		}
		expanded += need
	}
	if len(raw) != 0 || len(usedN) != len(nodes) || len(usedC) != len(chunks) {
		return 0, bad
	}
	return expanded, nil
}
