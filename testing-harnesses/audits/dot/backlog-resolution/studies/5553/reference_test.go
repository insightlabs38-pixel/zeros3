package main

import (
	"bufio"
	"bytes"
	"container/heap"
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type road5553 struct {
	ids   []uint64
	at    map[uint64]int
	edges [][2]int
	adj   [][]int
}

func load5553(t *testing.T, path string) road5553 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	r := road5553{at: map[uint64]int{}}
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
func dist5553(adj [][]int, s int) []uint16 {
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

type binding5553 struct {
	id     string
	gen    uint64
	commit [32]byte
	ids    []uint64
	land   [][]uint16
	get    func(int) ([8]uint16, error)
}

func (b *binding5553) check(g *GraphReader) bool {
	r := g.Root()
	return r.ID == b.id && r.Gen == b.gen && r.Commitment() == b.commit && g.Types() == 1 && g.Undirected(1)
}
func make5553(t *testing.T, g *GraphReader, r road5553) *binding5553 {
	t.Helper()
	var ids []uint64
	err := g.Vertices(GraphScan{Fields: []string{}}, func(v *GraphVertex) error { ids = append(ids, v.ID); return nil })
	if err != nil || !slices.Equal(ids, r.ids) {
		t.Fatal("exact vertex source", err, len(ids))
	}
	seen := map[[2]int]bool{}
	adj := make([][]int, len(ids))
	err = g.Edges(GraphScan{Bare: true}, func(e *GraphEdge) error {
		a, ok := r.at[e.From]
		b, ok2 := r.at[e.To]
		if !ok || !ok2 || e.Type != 1 || a == b {
			return fmt.Errorf("edge shape")
		}
		k := [2]int{min(a, b), max(a, b)}
		if seen[k] {
			return fmt.Errorf("duplicate edge")
		}
		seen[k] = true
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
		return nil
	})
	if err != nil || len(seen) != len(r.edges) {
		t.Fatal("native source edges", err, len(seen), len(r.edges))
	}
	for _, k := range r.edges {
		if !seen[k] {
			t.Fatal("source edge missing")
		}
	}
	for i, a := range adj {
		slices.Sort(a)
		if !slices.Equal(a, r.adj[i]) {
			t.Fatal("source adjacency")
		}
	}
	root := g.Root()
	b := &binding5553{id: root.ID, gen: root.Gen, commit: root.Commitment(), ids: slices.Clone(ids)}
	nearest := make([]uint16, len(ids))
	for i := range nearest {
		nearest[i] = math.MaxUint16
	}
	next := 0
	for k := 0; k < 8; k++ {
		d := dist5553(adj, next)
		b.land = append(b.land, d)
		var far uint16
		for i, v := range d {
			if v == math.MaxUint16 {
				t.Fatal("disconnected subset")
			}
			nearest[i] = min(nearest[i], v)
			if nearest[i] > far {
				far = nearest[i]
				next = i
			}
		}
	}
	return b
}

type item5553 struct{ v, d, f int }
type heap5553 []item5553

func (h heap5553) Len() int { return len(h) }
func (h heap5553) Less(i, j int) bool {
	a, b := h[i], h[j]
	if a.f != b.f {
		return a.f < b.f
	}
	if a.d != b.d {
		return a.d > b.d
	}
	return a.v < b.v
}
func (h heap5553) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *heap5553) Push(x any)   { *h = append(*h, x.(item5553)) }
func (h *heap5553) Pop() any     { a := *h; k := len(a) - 1; x := a[k]; *h = a[:k]; return x }

type work5553 struct {
	d, n, edges int
	ns          int64
}

func native5553(ctx context.Context, g *GraphReader, n *gtNear, r road5553, index *binding5553, s, t int) (work5553, error) {
	if index != nil && !index.check(g) {
		return work5553{}, fmt.Errorf("stale landmark binding")
	}
	start := time.Now()
	var w work5553
	w.d = -1
	neighbor := func(v int) ([]int, error) {
		var ls []int
		e := n.each(ctx, []uint64{r.ids[v]}, GraphBoth, []uint32{1}, false, func(id uint64, l gphLink, _ []byte) error {
			if id != r.ids[v] || l.typ != 1 {
				return fmt.Errorf("native selector")
			}
			u := l.to
			if u == id {
				u = l.from
			}
			x, ok := r.at[u]
			if !ok || x == v {
				return fmt.Errorf("native endpoint")
			}
			ls = append(ls, x)
			return nil
		})
		if e != nil {
			return nil, e
		}
		slices.Sort(ls)
		if !slices.Equal(ls, r.adj[v]) {
			return nil, fmt.Errorf("native adjacency mismatch")
		}
		return ls, nil
	}
	d := make([]int, len(r.ids))
	p := make([]int, len(r.ids))
	for i := range d {
		d[i] = -1
	}
	d[s] = 0
	p[s] = s
	var failed error
	var target [8]uint16
	if index != nil && index.get != nil {
		target, failed = index.get(t)
		if failed != nil {
			return w, failed
		}
	}
	heur := func(v int) int {
		if index == nil {
			return 0
		}
		h := uint16(0)
		if index.get != nil {
			row, e := index.get(v)
			if e != nil {
				failed = e
				return 0
			}
			for i, a := range row {
				b := target[i]
				h = max(h, max(a, b)-min(a, b))
			}
		} else {
			for _, l := range index.land {
				a, b := l[v], l[t]
				h = max(h, max(a, b)-min(a, b))
			}
		}
		return int(h)
	}

	q := &heap5553{{s, 0, heur(s)}}
	heap.Init(q)
	if failed != nil {
		return w, failed
	}
	for q.Len() > 0 {
		x := heap.Pop(q).(item5553)
		if d[x.v] != x.d {
			continue
		}
		w.n++
		if x.v == t {
			w.d = x.d
			break
		}
		ls, e := neighbor(x.v)
		if e != nil {
			return w, e
		}
		w.edges += len(ls)
		for _, u := range ls {
			if d[u] < 0 || x.d+1 < d[u] {
				d[u] = x.d + 1
				p[u] = x.v
				heap.Push(q, item5553{u, d[u], d[u] + heur(u)})
				if failed != nil {
					return w, failed
				}
			}
		}
	}
	w.ns = time.Since(start).Nanoseconds()
	if w.d >= 0 {
		v := t
		for i := 0; i < w.d; i++ {
			u := p[v]
			if d[u] != d[v]-1 {
				return w, fmt.Errorf("witness distance")
			}
			if _, ok := slices.BinarySearch(r.adj[u], v); !ok {
				return w, fmt.Errorf("witness edge")
			}
			v = u
		}
		if v != s {
			return w, fmt.Errorf("witness start")
		}
	}
	return w, nil
}
func TestNativeRootLandmarks5553(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_ROAD5553"), "*.subset"))
	if e != nil || len(paths) != 2 {
		t.Fatal("fixtures", len(paths), e)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			source := load5553(t, path)
			ctx := context.Background()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var schema GraphSchema
			if e = json.Unmarshal([]byte(`{"edge_properties":[{"id":2,"name":"stamp","type":"int64"}],"types":[{"name":"road","undirected":true,"unique":true,"no_loops":true}]}`), &schema); e != nil {
				t.Fatal(e)
			}
			r, e := s.GraphCreate(&schema, "actual connected road subset")
			if e != nil {
				t.Fatal(e)
			}
			batch := &GraphBatch{Expect: r.Gen}
			for _, id := range source.ids {
				x := id
				batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &x}})
			}
			res, e := s.GraphCommit(r.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			batch = &GraphBatch{Expect: r.Gen}
			key := func(a, b int) string { return fmt.Sprintf("%d:%d", source.ids[min(a, b)], source.ids[max(a, b)]) }
			for _, p := range source.edges {
				batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Key: key(p[0], p[1]), Type: "road", From: GraphID(source.ids[p[0]]), To: GraphID(source.ids[p[1]])}})
			}
			res, e = s.GraphCommit(r.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			r = res.Root
			if _, e = s.GraphCheck(r.ID, r.Gen); e != nil {
				t.Fatal(e)
			}
			if _, e = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{}); e != nil {
				t.Fatal(e)
			}
			g, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			b := make5553(t, g, source)
			n, e := s.gtNearOf(ctx, g)
			if e != nil || n.ix == nil {
				t.Fatal("native exact adjacency", e)
			}
			rng := rand.New(rand.NewPCG(5553, 262))
			var baseline, land int
			for i := 0; i < 12; i++ {
				a, z := rng.IntN(len(source.ids)), rng.IntN(len(source.ids))
				want := int(dist5553(source.adj, a)[z])
				x, e := native5553(ctx, g, n, source, nil, a, z)
				if e != nil || x.d != want {
					t.Fatal("native baseline", e, x.d, want)
				}
				y, e := native5553(ctx, g, n, source, b, a, z)
				if e != nil || y.d != want {
					t.Fatal("native ALT", e, y.d, want)
				}
				baseline += x.edges
				land += y.edges
				t.Logf("source%s query%d dist%d ordinaryEdges%d landEdges%d ordinaryNs%d landNs%d", filepath.Base(path), i, want, x.edges, y.edges, x.ns, y.ns)
			}
			receipts := []receipt5553{writeIndex5553(t, s, b, 0), writeIndex5553(t, s, b, 1)}
			for _, receipt := range receipts {
				c, e := openIndex5553(s, g, b, receipt, 16<<10)
				if e != nil {
					t.Fatal("full index validation", e)
				}
				for v := range b.ids {
					row, e := c.row(v)
					if e != nil {
						t.Fatal("full page", e)
					}
					for k, d := range b.land {
						if row[k] != d[v] {
							t.Fatal("full native page value", v, k)
						}
					}
				}
				c.rd.Close()
			}
			for _, budget := range []int64{4 << 10, 16 << 10} {
				for kind, receipt := range receipts {
					c, e := openIndex5553(s, g, b, receipt, budget)
					if e != nil {
						t.Fatal("index open", e)
					}
					alt := *b
					alt.land = nil
					alt.get = c.row
					for j := 0; j < 4; j++ {
						a, z := (j*103+17)%len(source.ids), (j*297+321)%len(source.ids)
						dense, e := native5553(ctx, g, n, source, b, a, z)
						if e != nil {
							t.Fatal(e)
						}
						actual, e := native5553(ctx, g, n, source, &alt, a, z)
						if e != nil || actual.d != dense.d || actual.n != dense.n || actual.edges != dense.edges || c.peak > budget {
							t.Fatal("persisted query parity", e, actual, dense)
						}
					}
					t.Logf("persisted source%s kind%d budget%d reads%d bytes%d hits%d peak%d", filepath.Base(path), kind, budget, c.reads, c.bytes, c.hits, c.peak)
					c.rd.Close()
					bad := receipt
					bad.manifest[0] ^= 1
					if x, e := openIndex5553(s, g, b, bad, budget); e == nil {
						x.rd.Close()
						t.Fatal("wrong receipt")
					}
				}
			}
			if e = n.Close(); e != nil {
				t.Fatal(e)
			}
			g.Close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			g, e = s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if !b.check(g) {
				t.Fatal("reopen stale")
			}
			n, e = s.gtNearOf(ctx, g)
			if e != nil || n.ix == nil {
				t.Fatal("reopen adjacency", e)
			}
			for _, receipt := range receipts {
				c, e := openIndex5553(s, g, b, receipt, 16<<10)
				if e != nil {
					t.Fatal("persisted reopen", e)
				}
				alt := *b
				alt.land = nil
				alt.get = c.row
				w, e := native5553(ctx, g, n, source, &alt, 0, len(source.ids)-1)
				if e != nil || w.d != int(dist5553(source.adj, 0)[len(source.ids)-1]) {
					t.Fatal("persisted old query", e)
				}
				c.rd.Close()
			}
			old, e := native5553(ctx, g, n, source, b, 0, len(source.ids)-1)
			if e != nil || old.d != int(dist5553(source.adj, 0)[len(source.ids)-1]) {
				t.Fatal("old query", e)
			}
			n.Close()
			g.Close()
			// Property-only change conservatively refuses old landmark binding even
			// though distance labels happen to remain true.
			first := source.edges[0]
			res, e = s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{Key: key(first[0], first[1]), Properties: json.RawMessage(`{"stamp":17}`)}}}})
			if e != nil {
				t.Fatal(e)
			}
			p := res.Root
			g, e = s.GraphOpen(p.ID, p.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if b.check(g) {
				t.Fatal("property root accepted")
			}
			for _, receipt := range receipts {
				if c, e := openIndex5553(s, g, b, receipt, 16<<10); e == nil {
					c.rd.Close()
					t.Fatal("persisted stale source")
				}
			}
			if _, e = native5553(ctx, g, nil, source, b, 0, 1); e == nil {
				t.Fatal("stale read")
			}
			pIndex := make5553(t, g, source)
			for i := range b.land {
				if !slices.Equal(b.land[i], pIndex.land[i]) {
					t.Fatal("property-only labels")
				}
			}
			g.Close()
			// Add actual shortcut between distant verified source vertices.
			dd := dist5553(source.adj, 0)
			far := 0
			for i, v := range dd {
				if v > dd[far] {
					far = i
				}
			}
			if dd[far] <= 1 {
				t.Fatal("nontrivial shortcut")
			}
			res, e = s.GraphCommit(p.ID, &GraphBatch{Expect: p.Gen, Ops: []GraphOp{{Op: "insert", Edge: &GraphElement{Key: "new-shortcut", Type: "road", From: GraphID(source.ids[0]), To: GraphID(source.ids[far])}}}})
			if e != nil {
				t.Fatal(e)
			}
			newRoot := res.Root
			g, e = s.GraphOpen(newRoot.ID, newRoot.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if b.check(g) || pIndex.check(g) {
				t.Fatal("topology root accepted")
			}
			source.edges = append(source.edges, [2]int{0, far})
			source.adj[0] = append(source.adj[0], far)
			source.adj[far] = append(source.adj[far], 0)
			slices.Sort(source.adj[0])
			slices.Sort(source.adj[far])
			newIndex := make5553(t, g, source)
			n, e = s.gtNearOf(ctx, g)
			if e != nil {
				t.Fatal(e)
			}
			got, e := native5553(ctx, g, n, source, newIndex, 0, far)
			if e != nil || got.d != 1 {
				t.Fatal("shortcut exact", e, got.d)
			}
			n.Close()
			g.Close()
			if _, e = s.GraphCheck(newRoot.ID, newRoot.Gen); e != nil {
				t.Fatal(e)
			}
			foreign, e := s.GraphFork(newRoot.ID, newRoot.Gen, "binding refusal")
			if e != nil {
				t.Fatal(e)
			}
			g, e = s.GraphOpen(foreign.ID, foreign.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if newIndex.check(g) {
				t.Fatal("foreign root accepted")
			}
			g.Close()
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("native deep verify", e, v)
			}
			t.Logf("rootNative %s vertices%d originalEdges%d baselineQueryEdges%d landmarkQueryEdges%d oldDist%d shortcutDist%d landmarkBytes%d", filepath.Base(path), len(source.ids), len(source.edges)-1, baseline, land, dd[far], got.d, 8*2*len(source.ids))
		})
	}
}

type phead5553 struct {
	Off          uint32
	Bits         uint16
	Missing      uint8
	Pad          uint8
	Base         [8]uint16
	Width, Shift [8]uint8
}
type packed5553 struct {
	N, Block int
	Heads    []phead5553
	Words    []uint64
}

func packLand5553(land [][]uint16, block int) *packed5553 {
	n := len(land[0])
	p := &packed5553{N: n, Block: block, Heads: make([]phead5553, 0, (n+block-1)/block)}
	for start := 0; start < n; start += block {
		end := min(start+block, n)
		h := phead5553{Off: uint32(len(p.Words))}
		for k, a := range land {
			lo, hi := uint16(math.MaxUint16), uint16(0)
			missing := false
			for _, v := range a[start:end] {
				if v == math.MaxUint16 {
					missing = true
					continue
				}
				lo = min(lo, v)
				hi = max(hi, v)
			}
			h.Base[k] = lo
			h.Shift[k] = uint8(h.Bits)
			if lo == math.MaxUint16 {
				continue
			}
			m := uint32(hi - lo)
			if missing {
				m++
				h.Missing |= 1 << k
			}
			h.Width[k] = uint8(bits.Len32(m))
			h.Bits += uint16(h.Width[k])
		}
		p.Heads = append(p.Heads, h)
		words := (int(h.Bits)*(end-start) + 63) / 64
		p.Words = append(p.Words, make([]uint64, words)...)
		for v := start; v < end; v++ {
			for k, a := range land {
				w := uint(h.Width[k])
				if w == 0 {
					continue
				}
				value := a[v]
				code := uint64(0)
				if value == math.MaxUint16 {
					code = (uint64(1) << w) - 1
				} else {
					code = uint64(value - h.Base[k])
				}
				pos := uint64(h.Off)*64 + uint64(v-start)*uint64(h.Bits) + uint64(h.Shift[k])
				idx, shift := pos/64, uint(pos%64)
				p.Words[idx] |= code << shift
				if shift+w > 64 {
					p.Words[idx+1] |= code >> (64 - shift)
				}
			}
		}
	}
	return p
}
func (p *packed5553) get(v uint32, k int) uint16 {
	x := int(v)
	h := &p.Heads[x/p.Block]
	w := uint(h.Width[k])
	base := h.Base[k]
	if w == 0 {
		return base
	}
	pos := uint64(h.Off)*64 + uint64(x%p.Block)*uint64(h.Bits) + uint64(h.Shift[k])
	idx, shift := pos/64, uint(pos%64)
	code := p.Words[idx] >> shift
	if shift+w > 64 {
		code |= p.Words[idx+1] << (64 - shift)
	}
	mask := (uint64(1) << w) - 1
	code &= mask
	if h.Missing&(1<<k) != 0 && code == mask {
		return math.MaxUint16
	}
	return base + uint16(code)
}

type landmarkPage5553 struct {
	Bytes int
	SHA   [32]byte
}
type landmarkManifest5553 struct {
	Version                 int
	Graph                   string
	Generation              uint64
	Commitment              [32]byte
	VertexOrder             [32]byte
	Type, Kind, Rows, Block int
	Pages                   []landmarkPage5553
}
type receipt5553 struct {
	root     *RecordsRoot
	manifest [32]byte
}

func vertexOrder5553(ids []uint64) [32]byte {
	h := sha256.New()
	for _, v := range ids {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v)
		h.Write(b[:])
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}
func writeIndex5553(t *testing.T, s *Store, b *binding5553, kind int) receipt5553 {
	t.Helper()
	m := landmarkManifest5553{Version: 1, Graph: b.id, Generation: b.gen, Commitment: b.commit, VertexOrder: vertexOrder5553(b.ids), Type: 1, Kind: kind, Rows: len(b.ids), Block: 256}
	r, e := s.RecordsCreate("root-bound landmark test receipt")
	if e != nil {
		t.Fatal(e)
	}
	batch := &RecordBatch{Expect: r.Gen}
	var p *packed5553
	if kind == 1 {
		p = packLand5553(b.land, 256)
	}
	for at := 0; at < len(b.ids); at += 256 {
		end := min(at+256, len(b.ids))
		var out bytes.Buffer
		if kind == 0 {
			for v := at; v < end; v++ {
				for _, d := range b.land {
					binary.Write(&out, binary.LittleEndian, d[v])
				}
			}
		} else {
			h := p.Heads[at/256]
			off := int(h.Off)
			n := (int(h.Bits)*(end-at) + 63) / 64
			h.Off = 0
			binary.Write(&out, binary.LittleEndian, h)
			binary.Write(&out, binary.LittleEndian, p.Words[off:off+n])
		}
		raw := out.Bytes()
		m.Pages = append(m.Pages, landmarkPage5553{len(raw), sha256.Sum256(raw)})
		batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("p/%08d", at/256), Value: raw})
	}
	manifest, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: "manifest", Value: manifest})
	res, e := s.RecordsCommit(r.ID, batch)
	if e != nil || !res.Committed {
		t.Fatal("atomic index receipt", e)
	}
	r = res.Root
	t.Logf("index source%s kind%d records%d values%d manifest%d newNodeBytes%d newChunkBytes%d", b.id, kind, r.Records, r.ValueBytes, len(manifest), res.NodeBytes, res.ChunkBytes)
	return receipt5553{r, sha256.Sum256(manifest)}
}

type page5553 struct {
	index int
	raw   []byte
	head  phead5553
	cost  int64
}
type cache5553 struct {
	rd                 *RecordsReader
	m                  landmarkManifest5553
	max, cost, peak    int64
	reads, bytes, hits uint64
	l                  *list.List
	by                 map[int]*list.Element
}

func openIndex5553(s *Store, g *GraphReader, b *binding5553, receipt receipt5553, budget int64) (*cache5553, error) {
	if !b.check(g) {
		return nil, fmt.Errorf("stale graph root")
	}
	rd, e := s.RecordsOpen(receipt.root.ID, receipt.root.Gen)
	if e != nil {
		return nil, e
	}
	fail := func(e error) (*cache5553, error) { rd.Close(); return nil, e }
	if rd.Root().Commitment() != receipt.root.Commitment() {
		return fail(fmt.Errorf("index root receipt"))
	}
	raw, ok, e := rd.Get("manifest")
	if e != nil || !ok || sha256.Sum256(raw) != receipt.manifest {
		return fail(fmt.Errorf("manifest receipt"))
	}
	var m landmarkManifest5553
	if e = json.Unmarshal(raw, &m); e != nil {
		return fail(e)
	}
	if m.Version != 1 || m.Graph != b.id || m.Generation != b.gen || m.Commitment != b.commit || m.VertexOrder != vertexOrder5553(b.ids) || m.Type != 1 || m.Rows != len(b.ids) || m.Block != 256 || m.Kind < 0 || m.Kind > 1 || len(m.Pages) != (m.Rows+255)/256 {
		return fail(fmt.Errorf("index binding"))
	}
	return &cache5553{rd: rd, m: m, max: budget, l: list.New(), by: map[int]*list.Element{}}, nil
}
func (c *cache5553) page(i int) (*page5553, error) {
	if e := c.by[i]; e != nil {
		c.hits++
		c.l.MoveToBack(e)
		return e.Value.(*page5553), nil
	}
	if i < 0 || i >= len(c.m.Pages) {
		return nil, fmt.Errorf("page bounds")
	}
	raw, ok, e := c.rd.Get(fmt.Sprintf("p/%08d", i))
	c.reads++
	c.bytes += uint64(len(raw))
	d := c.m.Pages[i]
	if e != nil || !ok || len(raw) != d.Bytes || sha256.Sum256(raw) != d.SHA {
		return nil, fmt.Errorf("page identity")
	}
	p := &page5553{index: i, raw: raw, cost: int64(len(raw)) + 128}
	rows := min(256, c.m.Rows-i*256)
	if c.m.Kind == 0 {
		if len(raw) != rows*16 {
			return nil, fmt.Errorf("raw shape")
		}
	} else {
		if len(raw) < 40 || binary.Read(bytes.NewReader(raw[:40]), binary.LittleEndian, &p.head) != nil {
			return nil, fmt.Errorf("page header")
		}
		h := p.head
		var sum uint16
		if h.Off != 0 || h.Pad != 0 {
			return nil, fmt.Errorf("offset")
		}
		for k, w := range h.Width {
			if w > 16 || uint16(h.Shift[k]) != sum || w == 0 && h.Missing&(1<<k) != 0 {
				return nil, fmt.Errorf("width")
			}
			sum += uint16(w)
		}
		if sum != h.Bits || len(raw) != 40+8*((rows*int(sum)+63)/64) {
			return nil, fmt.Errorf("packed shape")
		}
	}
	if p.cost <= c.max {
		for c.cost+p.cost > c.max {
			old := c.l.Front()
			q := old.Value.(*page5553)
			c.cost -= q.cost
			delete(c.by, q.index)
			c.l.Remove(old)
		}
		c.by[i] = c.l.PushBack(p)
		c.cost += p.cost
		c.peak = max(c.peak, c.cost)
	}
	return p, nil
}
func (c *cache5553) row(v int) ([8]uint16, error) {
	var out [8]uint16
	if v < 0 || v >= c.m.Rows {
		return out, fmt.Errorf("row")
	}
	p, e := c.page(v / 256)
	if e != nil {
		return out, e
	}
	at := v % 256
	if c.m.Kind == 0 {
		for k := range out {
			out[k] = binary.LittleEndian.Uint16(p.raw[at*16+k*2:])
		}
		return out, nil
	}
	h := p.head
	base := uint64(at) * uint64(h.Bits)
	data := p.raw[40:]
	for k, w0 := range h.Width {
		out[k] = h.Base[k]
		w := uint(w0)
		if w == 0 {
			continue
		}
		pos := base + uint64(h.Shift[k])
		i, shift := pos/64, uint(pos%64)
		code := binary.LittleEndian.Uint64(data[i*8:]) >> shift
		if shift+w > 64 {
			code |= binary.LittleEndian.Uint64(data[(i+1)*8:]) << (64 - shift)
		}
		mask := (uint64(1) << w) - 1
		code &= mask
		if h.Missing&(1<<k) != 0 && code == mask {
			out[k] = math.MaxUint16
		} else {
			out[k] += uint16(code)
		}
	}
	return out, nil
}
