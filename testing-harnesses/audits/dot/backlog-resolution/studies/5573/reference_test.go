package main

import (
	"container/heap"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"

	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type arc5573 struct {
	to   int
	cost int64
}
type ll5573 struct{ lat, lon float64 }
type graph5573 struct {
	g, rev [][]arc5573
	ids    []int
	edges  int
}

func csvRows5573(path5573 string, fn func([]string)) {
	f, e := os.Open(path5573)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	for {
		v, e := r.Read()
		if e == io.EOF {
			return
		}
		if e != nil {
			panic(e)
		}
		fn(v)
	}
}
func load5573(dir string) graph5573 {
	coordinates := map[int]ll5573{}
	csvRows5573(filepath.Join(dir, "airports.dat"), func(r []string) {
		if len(r) < 8 {
			panic("airport")
		}
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e != nil || e2 != nil || e3 != nil || math.IsNaN(a) || math.IsNaN(b) || math.Abs(a) > 90 || math.Abs(b) > 180 {
			return
		}
		coordinates[i] = ll5573{a * math.Pi / 180, b * math.Pi / 180}
	})
	pairs := map[[2]int]bool{}
	idset := map[int]bool{}
	csvRows5573(filepath.Join(dir, "routes.dat"), func(r []string) {
		if len(r) != 9 {
			panic("route")
		}
		i, e := strconv.Atoi(r[3])
		j, e2 := strconv.Atoi(r[5])
		if e != nil || e2 != nil || r[7] != "0" || i == j {
			return
		}
		if _, ok := coordinates[i]; !ok {
			return
		}
		if _, ok := coordinates[j]; !ok {
			return
		}
		pairs[[2]int{i, j}] = true
		idset[i] = true
		idset[j] = true
	})
	var ids []int
	for i := range idset {
		ids = append(ids, i)
	}
	slices.Sort(ids)
	at := map[int]int{}
	for i, v := range ids {
		at[v] = i
	}
	g := graph5573{g: make([][]arc5573, len(ids)), rev: make([][]arc5573, len(ids)), ids: ids, edges: len(pairs)}
	for p := range pairs {
		a, b := coordinates[p[0]], coordinates[p[1]]
		x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
		w := int64(math.Round(12742000 * math.Asin(math.Sqrt(min(1, max(0, x))))))
		i, j := at[p[0]], at[p[1]]
		g.g[i] = append(g.g[i], arc5573{j, w})
		g.rev[j] = append(g.rev[j], arc5573{i, w})
	}
	for i := range g.g {
		slices.SortFunc(g.g[i], func(a, b arc5573) int { return a.to - b.to })
		slices.SortFunc(g.rev[i], func(a, b arc5573) int { return a.to - b.to })
	}
	return g
}

const inf5573 = int64(math.MaxInt64)

type path5573 struct {
	cost int64
	vs   []int
}

func pathCmp5573(a, b path5573) int {
	if a.cost < b.cost {
		return -1
	}
	if a.cost > b.cost {
		return 1
	}
	if len(a.vs) < len(b.vs) {
		return -1
	}
	if len(a.vs) > len(b.vs) {
		return 1
	}
	return slices.Compare(a.vs, b.vs)
}

type item5573 struct {
	cost, f int64
	v       int
	vs      []int
}
type qheap5573 []*item5573

func (q qheap5573) Len() int { return len(q) }
func (q qheap5573) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.f != b.f {
		return a.f < b.f
	}
	return pathCmp5573(path5573{a.cost, a.vs}, path5573{b.cost, b.vs}) < 0
}
func (q qheap5573) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *qheap5573) Push(v any)   { *q = append(*q, v.(*item5573)) }
func (q *qheap5573) Pop() any     { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type pheap5573 []path5573

func (q pheap5573) Len() int           { return len(q) }
func (q pheap5573) Less(i, j int) bool { return pathCmp5573(q[i], q[j]) < 0 }
func (q pheap5573) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pheap5573) Push(v any)        { *q = append(*q, v.(path5573)) }
func (q *pheap5573) Pop() any          { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type work5573 struct{ calls, scans, labels, peak, heap, reverse int }

func revDist5573(g graph5573, t int) ([]int64, int) {
	d := make([]int64, len(g.g))
	for i := range d {
		d[i] = inf5573
	}
	d[t] = 0
	q := qheap5573{&item5573{v: t}}
	heap.Init(&q)
	scans := 0
	for q.Len() > 0 {
		v := heap.Pop(&q).(*item5573)
		if v.cost != d[v.v] {
			continue
		}
		for _, e := range g.rev[v.v] {
			scans++
			c := v.cost + e.cost
			if c < d[e.to] {
				d[e.to] = c
				heap.Push(&q, &item5573{v: e.to, cost: c, f: c})
			}
		}
	}
	return d, scans
}
func shortest5573(g graph5573, s, t int, banV map[int]bool, banE map[[2]int]bool, lower []int64, w *work5573) (path5573, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower[s] == inf5573 {
		return path5573{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower[v]
	}
	best := make([]*item5573, len(g.g))
	v := &item5573{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap5573{v}
	heap.Init(&q)
	w.labels++
	var found *item5573
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item5573)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp5573(path5573{a.cost, a.vs}, path5573{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf5573 {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp5573(path5573{c, vs}, path5573{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item5573{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path5573{}, false
	}
	return path5573{found.cost, found.vs}, true
}
func key5573(v []int) string {
	b := make([]byte, 0, 4*len(v))
	for _, a := range v {
		b = binary.LittleEndian.AppendUint32(b, uint32(a))
	}
	return string(b)
}
func edgeCost5573(g graph5573, a, b int) int64 {
	j, ok := slices.BinarySearchFunc(g.g[a], b, func(v arc5573, u int) int { return v.to - u })
	if !ok {
		panic("witness arc5573")
	}
	return g.g[a][j].cost
}
func shortestLazy5573(g graph5573, s, t int, banV map[int]bool, banE map[[2]int]bool, lower func(int) int64, w *work5573) (path5573, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower(s) == inf5573 {
		return path5573{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower(v)
	}
	best := make([]*item5573, len(g.g))
	v := &item5573{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap5573{v}
	heap.Init(&q)
	w.labels++
	var found *item5573
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item5573)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp5573(path5573{a.cost, a.vs}, path5573{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf5573 {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp5573(path5573{c, vs}, path5573{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item5573{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path5573{}, false
	}
	return path5573{found.cost, found.vs}, true
}

type land5573 struct {
	v        int
	from, to []int64
}

func landmarks5573(g graph5573, n int) ([]land5573, int) {
	var a []land5573
	vis := 0
	choice := 0
	for i := range g.g {
		if len(g.g[i])+len(g.rev[i]) > len(g.g[choice])+len(g.rev[choice]) {
			choice = i
		}
	}
	near := make([]int64, len(g.g))
	for i := range near {
		near[i] = inf5573
	}
	selected := map[int]bool{}
	for len(a) < n {
		selected[choice] = true
		to, v := revDist5573(g, choice)
		vis += v
		rev := graph5573{g: g.rev, rev: g.g}
		from, v := revDist5573(rev, choice)
		vis += v
		a = append(a, land5573{choice, from, to})
		far := int64(-1)
		next := -1
		for i := range near {
			if from[i] == inf5573 || to[i] == inf5573 {
				near[i] = -1
				continue
			}
			if near[i] < 0 {
				continue
			}
			near[i] = min(near[i], max(from[i], to[i]))
			if !selected[i] && near[i] > far {
				far = near[i]
				next = i
			}
		}
		if next < 0 {
			break
		}
		choice = next
	}
	return a, vis
}
func lb5573(a []land5573, v, t int) int64 {
	var h int64
	for _, l := range a {
		lv, lt := l.from[v], l.from[t]
		vl, tl := l.to[v], l.to[t]
		// If v can be reached from a landmark but t cannot, v cannot reach t.
		// If t reaches the landmark but v cannot, the same direction is impossible.
		if lv != inf5573 && lt == inf5573 || vl == inf5573 && tl != inf5573 {
			return inf5573
		}
		if lv != inf5573 && lt != inf5573 {
			h = max(h, lt-lv)
		}
		if vl != inf5573 && tl != inf5573 {
			h = max(h, vl-tl)
		}
	}
	return h
}
func coords5573(dir string, ids []int) []ll5573 {
	coords5573 := map[int]ll5573{}
	csvRows5573(filepath.Join(dir, "airports.dat"), func(r []string) {
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e == nil && e2 == nil && e3 == nil && math.Abs(a) <= 90 && math.Abs(b) <= 180 {
			coords5573[i] = ll5573{a * math.Pi / 180, b * math.Pi / 180}
		}
	})
	out := make([]ll5573, len(ids))
	for i, id := range ids {
		v, ok := coords5573[id]
		if !ok {
			panic("source coord")
		}
		out[i] = v
	}
	return out
}
func geom5573(a, b ll5573, n int) int64 {
	x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
	// Every edge was rounded to the nearest metre, and a nonnegative optimal
	// minimum-hop path5573 is simple. Subtract n metres, more than its worst total
	// rounding error, to keep the spherical triangle lower bound conservative.
	return max(0, int64(math.Floor(12742000*math.Asin(math.Sqrt(min(1, max(0, x))))))-int64(n))
}

const fields5571 = 32
const no5571 = uint32(math.MaxUint32)

type values5571 [fields5571]uint32

func row5571(ls []land5573, v int) values5571 {
	var r values5571
	for j, l := range ls {
		for k, d := range []int64{l.from[v], l.to[v]} {
			i := 2*j + k
			if d == inf5573 {
				r[i] = no5571
			} else {
				if d < 0 || d >= int64(no5571) {
					panic("u32 geometry")
				}
				r[i] = uint32(d)
			}
		}
	}
	return r
}
func raw5571(rows []values5571) []byte {
	b := binary.LittleEndian.AppendUint16(nil, uint16(len(rows)))
	for _, r := range rows {
		for _, v := range r {
			b = binary.LittleEndian.AppendUint32(b, v)
		}
	}
	return b
}
func pack5571(rows []values5571) []byte {
	var mn, mx values5571
	for i := range mn {
		mn[i] = no5571
	}
	for _, r := range rows {
		for i, v := range r {
			if v != no5571 {
				mn[i] = min(mn[i], v)
				mx[i] = max(mx[i], v)
			}
		}
	}
	var width [fields5571]int
	stride := 0
	for i := range mn {
		if mn[i] == no5571 {
			mn[i] = 0
		}
		width[i] = bits.Len32(mx[i] - mn[i] + 1)
		stride += width[i]
	}
	b := binary.LittleEndian.AppendUint16(nil, uint16(len(rows)))
	b = binary.LittleEndian.AppendUint16(b, uint16(stride))
	for i, v := range mn {
		b = binary.LittleEndian.AppendUint32(b, v)
		b = append(b, byte(width[i]))
	}
	raw := make([]byte, (len(rows)*stride+7)/8)
	pos := 0
	put := func(v uint32, n int) {
		for j := 0; j < n; j++ {
			if v&(uint32(1)<<uint(j)) != 0 {
				raw[pos/8] |= 1 << uint(pos%8)
			}
			pos++
		}
	}
	for _, r := range rows {
		for i, v := range r {
			if v == no5571 {
				v = uint32((uint64(1) << uint(width[i])) - 1)
			} else {
				v -= mn[i]
			}
			put(v, width[i])
		}
	}
	return append(b, raw...)
}
func decode5571(b []byte, at int, packed bool) values5571 {
	var out values5571
	if len(b) < 2 {
		panic("short page")
	}
	rows := int(binary.LittleEndian.Uint16(b))
	if at < 0 || at >= rows {
		panic("row")
	}
	if !packed {
		if len(b) != 2+rows*fields5571*4 {
			panic("raw extent")
		}
		p := 2 + at*fields5571*4
		for i := range out {
			out[i] = binary.LittleEndian.Uint32(b[p+i*4:])
		}
		return out
	}
	if len(b) < 4+5*fields5571 {
		panic("packed head")
	}
	stride := int(binary.LittleEndian.Uint16(b[2:]))
	var mins values5571
	var width [fields5571]int
	var sum int
	for j := range mins {
		p := 4 + 5*j
		mins[j] = binary.LittleEndian.Uint32(b[p:])
		width[j] = int(b[p+4])
		if width[j] < 1 || width[j] > 32 {
			panic("width")
		}
		sum += width[j]
	}
	raw := b[4+5*fields5571:]
	if stride != sum || len(raw) != (rows*stride+7)/8 {
		panic("extent")
	}
	pos := at * stride
	for i, n := range width {
		var d uint32
		for j := 0; j < n; j++ {
			if raw[pos/8]&(1<<uint(pos%8)) != 0 {
				d |= uint32(1) << uint(j)
			}
			pos++
		}
		if uint64(d) == (uint64(1)<<uint(n))-1 {
			out[i] = no5571
		} else {
			if uint64(d)+uint64(mins[i]) >= uint64(no5571) {
				panic("overflow")
			}
			out[i] = d + mins[i]
		}
	}
	return out
}

func bound5571(a, b values5571) int64 {
	var h int64
	for i := 0; i < fields5571; i += 2 {
		lv, lt, vl, tl := a[i], b[i], a[i+1], b[i+1]
		if lv != no5571 && lt == no5571 || vl == no5571 && tl != no5571 {
			return inf5573
		}
		if lv != no5571 && lt != no5571 {
			h = max(h, int64(lt)-int64(lv))
		}
		if vl != no5571 && tl != no5571 {
			h = max(h, int64(vl)-int64(tl))
		}
	}
	return h
}
func shortestNative5573(g graph5573, neighbor func(int) []arc5573, s, t int, banV map[int]bool, banE map[[2]int]bool, lower func(int) int64, w *work5573) (path5573, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower(s) == inf5573 {
		return path5573{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower(v)
	}
	best := make([]*item5573, len(g.g))
	v := &item5573{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap5573{v}
	heap.Init(&q)
	w.labels++
	var found *item5573
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item5573)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp5573(path5573{a.cost, a.vs}, path5573{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range neighbor(a.v) {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf5573 {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp5573(path5573{c, vs}, path5573{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item5573{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path5573{}, false
	}
	return path5573{found.cost, found.vs}, true
}

type pageMeta5573 struct {
	N   int
	SHA [32]byte
}
type manifest5573 struct {
	Version             int
	Graph               string
	Gen                 uint64
	Commit, VertexOrder [32]byte
	Weight, Type        string
	Rows, Block         int
	Packed              bool
	Pages               []pageMeta5573
}
type receipt5573 struct {
	root     *RecordsRoot
	manifest [32]byte
}

func order5573(ids []int) [32]byte {
	h := sha256.New()
	for _, i := range ids {
		h.Write(binary.LittleEndian.AppendUint64(nil, uint64(i)))
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func makeIndex5573(t *testing.T, s *Store, g *GraphReader, ids []int, rows []values5571, packed bool) receipt5573 {
	t.Helper()
	r, e := s.RecordsCreate("experimental root-bound weighted directed landmarks")
	if e != nil {
		t.Fatal(e)
	}
	source := g.Root()
	m := manifest5573{Version: 1, Graph: source.ID, Gen: source.Gen, Commit: source.Commitment(), VertexOrder: order5573(ids), Weight: "w", Type: "int64", Rows: len(rows), Block: 32, Packed: packed}
	b := &RecordBatch{Expect: r.Gen}
	for i := 0; i < len(rows); i += m.Block {
		a := rows[i:min(len(rows), i+m.Block)]
		raw := raw5571(a)
		if packed {
			raw = pack5571(a)
		}
		for j, v := range a {
			if decode5571(raw, j, packed) != v {
				t.Fatal("codec identity")
			}
		}
		m.Pages = append(m.Pages, pageMeta5573{len(raw), sha256.Sum256(raw)})
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("p/%08d", i/m.Block), Value: raw})
	}
	raw, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	b.Ops = append(b.Ops, RecordOp{Op: "put", Key: "manifest", Value: raw})
	z, e := s.RecordsCommit(r.ID, b)
	if e != nil || !z.Committed {
		t.Fatal("atomic index", e)
	}
	t.Logf("index packed%t records%d values%d nodeB%d chunkB%d", packed, z.Root.Records, z.Root.ValueBytes, z.NodeBytes, z.ChunkBytes)
	return receipt5573{z.Root, sha256.Sum256(raw)}
}

type cachePage5573 struct {
	i    int
	b    []byte
	cost int
}
type cache5573 struct {
	rd                              *RecordsReader
	m                               manifest5573
	budget, cost, peak, reads, hits int
	bytes                           int64
	by                              map[int]*list.Element
	l                               *list.List
}

func openIndex5573(s *Store, g *GraphReader, ids []int, receipt receipt5573, budget int) (*cache5573, error) {
	r, e := s.RecordsOpen(receipt.root.ID, receipt.root.Gen)
	if e != nil {
		return nil, e
	}
	fail := func() (*cache5573, error) { r.Close(); return nil, fmt.Errorf("root-bound weighted index receipt") }
	if r.root.Commitment() != receipt.root.Commitment() {
		return fail()
	}
	raw, ok, e := r.Get("manifest")
	if e != nil || !ok || sha256.Sum256(raw) != receipt.manifest {
		return fail()
	}
	var m manifest5573
	if json.Unmarshal(raw, &m) != nil {
		return fail()
	}
	groot := g.Root()
	if m.Version != 1 || m.Graph != groot.ID || m.Gen != groot.Gen || m.Commit != groot.Commitment() || m.VertexOrder != order5573(ids) || m.Weight != "w" || m.Type != "int64" || m.Rows != len(ids) || m.Block != 32 || len(m.Pages) != (len(ids)+31)/32 {
		return fail()
	}
	if len(g.def.Types) != 1 || g.Undirected(1) {
		return fail()
	}
	return &cache5573{rd: r, m: m, budget: budget, by: map[int]*list.Element{}, l: list.New()}, nil
}
func (c *cache5573) get(v int) values5571 {
	if v < 0 || v >= c.m.Rows {
		panic("vertex")
	}
	i := v / c.m.Block
	at := v % c.m.Block
	if e := c.by[i]; e != nil {
		c.hits++
		c.l.MoveToFront(e)
		return decode5571(e.Value.(cachePage5573).b, at, c.m.Packed)
	}
	b, ok, e := c.rd.Get(fmt.Sprintf("p/%08d", i))
	m := c.m.Pages[i]
	if e != nil || !ok || len(b) != m.N || sha256.Sum256(b) != m.SHA {
		panic("native record page identity")
	}
	c.reads++
	c.bytes += int64(len(b))
	cost := len(b) + 64
	if cost <= c.budget {
		for c.cost+cost > c.budget {
			e := c.l.Back()
			p := e.Value.(cachePage5573)
			c.cost -= p.cost
			delete(c.by, p.i)
			c.l.Remove(e)
		}
		c.by[i] = c.l.PushFront(cachePage5573{i, b, cost})
		c.cost += cost
		c.peak = max(c.peak, c.cost)
	}
	return decode5571(b, at, c.m.Packed)
}
func TestNativeWeightedLandmarks5573(t *testing.T) {
	external := load5565(os.Getenv("ZS_FLIGHT5565"))
	if len(external.g) != 3214 || external.edges != 36906 {
		t.Fatal("source identity")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	r := graph5565Build(t, s, external, "int64")
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	at := map[uint64]int{}
	for j, id := range external.ids {
		at[uint64(id)] = j
	}
	graph := graph5573{g: make([][]arc5573, len(external.g)), rev: make([][]arc5573, len(external.g)), ids: external.ids}
	e = g.Edges(GraphScan{Fields: []string{"w"}}, func(x *GraphEdge) error {
		a, ok := at[x.From]
		b, ok2 := at[x.To]
		if !ok || !ok2 || x.Type != 1 || len(x.Values) != 1 || x.Values[0].State != TypedPresent {
			return fmt.Errorf("edge source")
		}
		w := x.Values[0].Int()
		graph.g[a] = append(graph.g[a], arc5573{b, w})
		graph.rev[b] = append(graph.rev[b], arc5573{a, w})
		graph.edges++
		return nil
	})
	if e != nil || graph.edges != external.edges {
		t.Fatal("native edges", e)
	}
	for i, v := range graph.g {
		slices.SortFunc(v, func(a, b arc5573) int { return a.to - b.to })
		if len(v) != len(external.g[i]) {
			t.Fatal("source degree")
		}
		for j, a := range v {
			if a.to != external.g[i][j].to || a.cost != external.g[i][j].cost {
				t.Fatal("source exact")
			}
		}
	}
	ls, vis := landmarks5573(graph, 16)
	if len(ls) != 16 {
		t.Fatal("landmarks")
	}
	rows := make([]values5571, len(graph.g))
	for i := range rows {
		rows[i] = row5571(ls, i)
	}
	t.Logf("native graph %d/%d exact prepEdges%d", len(graph.g), graph.edges, vis)
	receipts := []receipt5573{makeIndex5573(t, s, g, graph.ids, rows, false), makeIndex5573(t, s, g, graph.ids, rows, true)}
	for _, receipt := range receipts {
		c, e := openIndex5573(s, g, graph.ids, receipt, 65536)
		if e != nil {
			t.Fatal(e)
		}
		for i, v := range rows {
			if c.get(i) != v {
				t.Fatal("native full values", i)
			}
		}
		c.rd.Close()
	}
	neighbor := func(v int) []arc5573 {
		var n []arc5573
		e := g.Adjacent(uint64(graph.ids[v]), GraphAdjacency{Dir: GraphOut, Types: []uint32{1}, GraphScan: GraphScan{Fields: []string{"w"}}}, func(x *GraphEdge, _ string) error {
			u, ok := at[x.To]
			if !ok || x.From != uint64(graph.ids[v]) || len(x.Values) != 1 {
				return fmt.Errorf("adjacency source")
			}
			n = append(n, arc5573{u, x.Values[0].Int()})
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	rng := rand.New(rand.NewPCG(5570, 262))
	pairs := [][2]int{{0, 0}, {0, 1}}
	for i := 0; i < 10; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(graph.g)), rng.IntN(len(graph.g))})
	}
	type control struct {
		p  path5573
		ok bool
		w  work5573
	}
	want := make([]control, len(pairs))
	for i, p := range pairs {
		var w work5573
		v, ok := shortest5573(graph, p[0], p[1], nil, nil, nil, &w)
		var w2 work5573
		n, ok2 := shortestNative5573(graph, neighbor, p[0], p[1], nil, nil, func(v int) int64 { return bound5571(rows[v], rows[p[1]]) }, &w2)
		if ok != ok2 || ok && pathCmp5573(v, n) != 0 {
			t.Fatal("native dense exact", i)
		}
		want[i] = control{n, ok2, w2}
	}
	for _, budget := range []int{4096, 16384} {
		for _, receipt := range receipts {
			c, e := openIndex5573(s, g, graph.ids, receipt, budget)
			if e != nil {
				t.Fatal(e)
			}
			var visits int
			st := time.Now()
			for i, p := range pairs {
				target := c.get(p[1])
				memo := make([]int64, len(graph.g))
				for j := range memo {
					memo[j] = -1
				}
				h := func(v int) int64 {
					if memo[v] < 0 {
						memo[v] = bound5571(c.get(v), target)
					}
					return memo[v]
				}
				var w work5573
				v, ok := shortestNative5573(graph, neighbor, p[0], p[1], nil, nil, h, &w)
				if ok != want[i].ok || ok && pathCmp5573(v, want[i].p) != 0 || w.scans != want[i].w.scans || w.labels != want[i].w.labels {
					t.Fatal("persisted exact native path", i)
				}
				visits += w.scans
			}
			t.Logf("native persisted packed%t budget%d reads%d bytes%d hits%d peak%d graphEdges%d ns%d", c.m.Packed, budget, c.reads, c.bytes, c.hits, c.peak, visits, time.Since(st).Nanoseconds())
			c.rd.Close()
		}
	}
	var firstID uint64
	var firstWeight int64
	if e = g.Edges(GraphScan{Fields: []string{"w"}}, func(x *GraphEdge) error { firstID = x.ID; firstWeight = x.Values[0].Int(); return GraphStop() }); e != nil {
		t.Fatal(e)
	}
	// Property-only mutation deliberately invalidates the root-bound receipt;
	// a separate future topology/weight equivalence contract could reuse it.
	g.Close()
	res, e := s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{ID: &firstID, Properties: json.RawMessage(fmt.Sprintf(`{"w":%d}`, firstWeight+1))}}}})
	if e != nil {
		t.Fatal(e)
	}
	ng, e := s.GraphOpen(r.ID, res.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for _, receipt := range receipts {
		if c, e := openIndex5573(s, ng, graph.ids, receipt, 4096); e == nil {
			c.rd.Close()
			t.Fatal("stale weight root")
		}
	}
	ng.Close()
	s.Close()
	s = nil
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	g, e = s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal("historical source", e)
	}
	for _, receipt := range receipts {
		c, e := openIndex5573(s, g, graph.ids, receipt, 16384)
		if e != nil {
			t.Fatal("reopen index", e)
		}
		for _, j := range []int{0, len(rows) / 2, len(rows) - 1} {
			if c.get(j) != rows[j] {
				t.Fatal("historical row")
			}
		}
		c.rd.Close()
	}
	foreign, e := s.GraphFork(r.ID, r.Gen, "foreign identity")
	if e != nil {
		t.Fatal(e)
	}
	fg, e := s.GraphOpen(foreign.ID, foreign.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for _, receipt := range receipts {
		if c, e := openIndex5573(s, fg, graph.ids, receipt, 4096); e == nil {
			c.rd.Close()
			t.Fatal("foreign source")
		}
	}
	fg.Close()
	g.Close()
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("deep", e, v)
	}
}
