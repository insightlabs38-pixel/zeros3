package main

import (
	"container/heap"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"

	"fmt"
	"io"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

type arc struct {
	to   int
	cost int64
}
type ll struct{ lat, lon float64 }
type graph struct {
	g, rev [][]arc
	ids    []int
	edges  int
}

func csvRows(path string, fn func([]string)) {
	f, e := os.Open(path)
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
func load(dir string) graph {
	coordinates := map[int]ll{}
	csvRows(filepath.Join(dir, "airports.dat"), func(r []string) {
		if len(r) < 8 {
			panic("airport")
		}
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e != nil || e2 != nil || e3 != nil || math.IsNaN(a) || math.IsNaN(b) || math.Abs(a) > 90 || math.Abs(b) > 180 {
			return
		}
		coordinates[i] = ll{a * math.Pi / 180, b * math.Pi / 180}
	})
	pairs := map[[2]int]bool{}
	idset := map[int]bool{}
	csvRows(filepath.Join(dir, "routes.dat"), func(r []string) {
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
	g := graph{g: make([][]arc, len(ids)), rev: make([][]arc, len(ids)), ids: ids, edges: len(pairs)}
	for p := range pairs {
		a, b := coordinates[p[0]], coordinates[p[1]]
		x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
		w := int64(math.Round(12742000 * math.Asin(math.Sqrt(min(1, max(0, x))))))
		i, j := at[p[0]], at[p[1]]
		g.g[i] = append(g.g[i], arc{j, w})
		g.rev[j] = append(g.rev[j], arc{i, w})
	}
	for i := range g.g {
		slices.SortFunc(g.g[i], func(a, b arc) int { return a.to - b.to })
		slices.SortFunc(g.rev[i], func(a, b arc) int { return a.to - b.to })
	}
	return g
}

const inf = int64(math.MaxInt64)

type path struct {
	cost int64
	vs   []int
}

func pathCmp(a, b path) int {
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

type item struct {
	cost, f int64
	v       int
	vs      []int
}
type qheap []*item

func (q qheap) Len() int { return len(q) }
func (q qheap) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.f != b.f {
		return a.f < b.f
	}
	return pathCmp(path{a.cost, a.vs}, path{b.cost, b.vs}) < 0
}
func (q qheap) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *qheap) Push(v any)   { *q = append(*q, v.(*item)) }
func (q *qheap) Pop() any     { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type pheap []path

func (q pheap) Len() int           { return len(q) }
func (q pheap) Less(i, j int) bool { return pathCmp(q[i], q[j]) < 0 }
func (q pheap) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pheap) Push(v any)        { *q = append(*q, v.(path)) }
func (q *pheap) Pop() any          { a := *q; v := a[len(a)-1]; *q = a[:len(a)-1]; return v }

type work struct{ calls, scans, labels, peak, heap, reverse int }

func revDist(g graph, t int) ([]int64, int) {
	d := make([]int64, len(g.g))
	for i := range d {
		d[i] = inf
	}
	d[t] = 0
	q := qheap{&item{v: t}}
	heap.Init(&q)
	scans := 0
	for q.Len() > 0 {
		v := heap.Pop(&q).(*item)
		if v.cost != d[v.v] {
			continue
		}
		for _, e := range g.rev[v.v] {
			scans++
			c := v.cost + e.cost
			if c < d[e.to] {
				d[e.to] = c
				heap.Push(&q, &item{v: e.to, cost: c, f: c})
			}
		}
	}
	return d, scans
}
func shortest(g graph, s, t int, banV map[int]bool, banE map[[2]int]bool, lower []int64, w *work) (path, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower[s] == inf {
		return path{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower[v]
	}
	best := make([]*item, len(g.g))
	v := &item{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap{v}
	heap.Init(&q)
	w.labels++
	var found *item
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp(path{a.cost, a.vs}, path{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp(path{c, vs}, path{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path{}, false
	}
	return path{found.cost, found.vs}, true
}
func key(v []int) string {
	b := make([]byte, 0, 4*len(v))
	for _, a := range v {
		b = binary.LittleEndian.AppendUint32(b, uint32(a))
	}
	return string(b)
}
func edgeCost(g graph, a, b int) int64 {
	j, ok := slices.BinarySearchFunc(g.g[a], b, func(v arc, u int) int { return v.to - u })
	if !ok {
		panic("witness arc")
	}
	return g.g[a][j].cost
}
func shortestLazy(g graph, s, t int, banV map[int]bool, banE map[[2]int]bool, lower func(int) int64, w *work) (path, bool) {
	w.calls++
	if banV[s] || banV[t] || lower != nil && lower(s) == inf {
		return path{}, false
	}
	h := func(v int) int64 {
		if lower == nil {
			return 0
		}
		return lower(v)
	}
	best := make([]*item, len(g.g))
	v := &item{v: s, vs: []int{s}, f: h(s)}
	best[s] = v
	q := qheap{v}
	heap.Init(&q)
	w.labels++
	var found *item
	for q.Len() > 0 {
		w.heap = max(w.heap, q.Len())
		a := heap.Pop(&q).(*item)
		if best[a.v] != a {
			continue
		}
		if found != nil && a.f > found.cost {
			break
		}
		if a.v == t {
			if found == nil || pathCmp(path{a.cost, a.vs}, path{found.cost, found.vs}) < 0 {
				found = a
			}
			continue
		}
		for _, e := range g.g[a.v] {
			w.scans++
			if banV[e.to] || banE[[2]int{a.v, e.to}] || h(e.to) == inf {
				continue
			}
			c := a.cost + e.cost
			old := best[e.to]
			if old != nil && (c > old.cost || c == old.cost && len(a.vs)+1 > len(old.vs)) {
				continue
			}
			vs := append(slices.Clone(a.vs), e.to)
			if old != nil && pathCmp(path{c, vs}, path{old.cost, old.vs}) >= 0 {
				continue
			}
			b := &item{cost: c, f: c + h(e.to), v: e.to, vs: vs}
			best[e.to] = b
			heap.Push(&q, b)
			w.labels++
		}
	}
	if found == nil {
		return path{}, false
	}
	return path{found.cost, found.vs}, true
}

type land struct {
	v        int
	from, to []int64
}

func landmarks(g graph, n int) ([]land, int) {
	var a []land
	vis := 0
	choice := 0
	for i := range g.g {
		if len(g.g[i])+len(g.rev[i]) > len(g.g[choice])+len(g.rev[choice]) {
			choice = i
		}
	}
	near := make([]int64, len(g.g))
	for i := range near {
		near[i] = inf
	}
	selected := map[int]bool{}
	for len(a) < n {
		selected[choice] = true
		to, v := revDist(g, choice)
		vis += v
		rev := graph{g: g.rev, rev: g.g}
		from, v := revDist(rev, choice)
		vis += v
		a = append(a, land{choice, from, to})
		far := int64(-1)
		next := -1
		for i := range near {
			if from[i] == inf || to[i] == inf {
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
func lb(a []land, v, t int) int64 {
	var h int64
	for _, l := range a {
		lv, lt := l.from[v], l.from[t]
		vl, tl := l.to[v], l.to[t]
		// If v can be reached from a landmark but t cannot, v cannot reach t.
		// If t reaches the landmark but v cannot, the same direction is impossible.
		if lv != inf && lt == inf || vl == inf && tl != inf {
			return inf
		}
		if lv != inf && lt != inf {
			h = max(h, lt-lv)
		}
		if vl != inf && tl != inf {
			h = max(h, vl-tl)
		}
	}
	return h
}
func coords(dir string, ids []int) []ll {
	coords := map[int]ll{}
	csvRows(filepath.Join(dir, "airports.dat"), func(r []string) {
		i, e := strconv.Atoi(r[0])
		a, e2 := strconv.ParseFloat(r[6], 64)
		b, e3 := strconv.ParseFloat(r[7], 64)
		if e == nil && e2 == nil && e3 == nil && math.Abs(a) <= 90 && math.Abs(b) <= 180 {
			coords[i] = ll{a * math.Pi / 180, b * math.Pi / 180}
		}
	})
	out := make([]ll, len(ids))
	for i, id := range ids {
		v, ok := coords[id]
		if !ok {
			panic("source coord")
		}
		out[i] = v
	}
	return out
}
func geom(a, b ll, n int) int64 {
	x := math.Pow(math.Sin((a.lat-b.lat)/2), 2) + math.Cos(a.lat)*math.Cos(b.lat)*math.Pow(math.Sin((a.lon-b.lon)/2), 2)
	// Every edge was rounded to the nearest metre, and a nonnegative optimal
	// minimum-hop path is simple. Subtract n metres, more than its worst total
	// rounding error, to keep the spherical triangle lower bound conservative.
	return max(0, int64(math.Floor(12742000*math.Asin(math.Sqrt(min(1, max(0, x))))))-int64(n))
}

const fields5571 = 32
const no5571 = uint32(math.MaxUint32)

type values5571 [fields5571]uint32

func row5571(ls []land, v int) values5571 {
	var r values5571
	for j, l := range ls {
		for k, d := range []int64{l.from[v], l.to[v]} {
			i := 2*j + k
			if d == inf {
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
		// Width<=32, so a value touches at most five bytes.
		off, shift := pos/8, uint(pos%8)
		var word uint64
		if off+8 <= len(raw) {
			word = binary.LittleEndian.Uint64(raw[off:])
		} else {
			for j, b := range raw[off:] {
				word |= uint64(b) << uint(8*j)
			}
		}
		d := uint32((word >> shift) & ((uint64(1) << uint(n)) - 1))
		pos += n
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

type entry5571 struct {
	off int64
	n   int
	sum [32]byte
}
type carrier5571 struct {
	f           *os.File
	dir         []entry5571
	rows, block int
	packed      bool
	size        int64
}

func make5571(rows []values5571, block int, packed bool) *carrier5571 {
	f, e := os.CreateTemp("", "land5571.*")
	if e != nil {
		panic(e)
	}
	c := &carrier5571{f: f, block: block, packed: packed, rows: len(rows)}
	for at := 0; at < len(rows); at += block {
		a := rows[at:min(len(rows), at+block)]
		b := raw5571(a)
		if packed {
			b = pack5571(a)
		}
		for i, v := range a {
			if decode5571(b, i, packed) != v {
				panic("full page identity")
			}
		}
		c.dir = append(c.dir, entry5571{c.size, len(b), sha256.Sum256(b)})
		n, e := f.Write(b)
		if e != nil || n != len(b) {
			panic("write")
		}
		c.size += int64(n)
	}
	if e = f.Sync(); e != nil {
		panic(e)
	}
	return c
}
func (c *carrier5571) close() { name := c.f.Name(); c.f.Close(); os.Remove(name) }

type cachePage5571 struct {
	i    int
	b    []byte
	cost int
}
type cache5571 struct {
	c                               *carrier5571
	budget, cost, peak, reads, hits int
	bytes                           int64
	items                           map[int]*list.Element
	l                               *list.List
}

func new5571(c *carrier5571, b int) *cache5571 {
	return &cache5571{c: c, budget: b, items: map[int]*list.Element{}, l: list.New()}
}
func (x *cache5571) get(v int) values5571 {
	i := v / x.c.block
	at := v % x.c.block
	if v < 0 || v >= x.c.rows {
		panic("vertex bounds")
	}
	if e := x.items[i]; e != nil {
		x.hits++
		x.l.MoveToFront(e)
		return decode5571(e.Value.(cachePage5571).b, at, x.c.packed)
	}
	p := x.c.dir[i]
	b := make([]byte, p.n)
	n, e := x.c.f.ReadAt(b, p.off)
	if e != nil || n != p.n || sha256.Sum256(b) != p.sum {
		panic("page identity")
	}
	x.reads++
	x.bytes += int64(n)
	cost := len(b) + 64
	if cost <= x.budget {
		for x.cost+cost > x.budget {
			e := x.l.Back()
			if e == nil {
				panic("cache budget")
			}
			p := e.Value.(cachePage5571)
			x.cost -= p.cost
			delete(x.items, p.i)
			x.l.Remove(e)
		}
		x.items[i] = x.l.PushFront(cachePage5571{i, b, cost})
		x.cost += cost
		x.peak = max(x.peak, x.cost)
	}
	return decode5571(b, at, x.c.packed)
}
func bound5571(a, b values5571) int64 {
	var h int64
	for i := 0; i < fields5571; i += 2 {
		lv, lt, vl, tl := a[i], b[i], a[i+1], b[i+1]
		if lv != no5571 && lt == no5571 || vl == no5571 && tl != no5571 {
			return inf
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
func main() {
	if len(os.Args) != 2 {
		panic("source")
	}
	g := load(os.Args[1])
	ls, _ := landmarks(g, 16)
	rows := make([]values5571, len(g.g))
	for i := range rows {
		rows[i] = row5571(ls, i)
	}
	rng := rand.New(rand.NewPCG(5570, 262))
	pairs := [][2]int{{0, 0}, {0, 1}}
	for i := 0; i < 22; i++ {
		pairs = append(pairs, [2]int{rng.IntN(len(g.g)), rng.IntN(len(g.g))})
	}
	type control struct {
		p  path
		ok bool
		w  work
	}
	want := make([]control, len(pairs))
	for i, p := range pairs {
		var w work
		got, ok := shortestLazy(g, p[0], p[1], nil, nil, func(v int) int64 { return bound5571(rows[v], rows[p[1]]) }, &w)
		want[i] = control{got, ok, w}
	}
	for _, block := range []int{16, 32, 64, 128} {
		for _, packed := range []bool{false, true} {
			func() {
				c := make5571(rows, block, packed)
				defer c.close()
				for _, budget := range []int{4096, 16384, 65536} {
					for _, shared := range []bool{false, true} {
						var x *cache5571
						var total int64
						var reads, hits, peak int
						st := time.Now()
						for i, p := range pairs {
							if !shared || x == nil {
								x = new5571(c, budget)
							}
							br, bh, bb := x.reads, x.hits, x.bytes
							target := x.get(p[1])
							cache := make([]int64, len(g.g))
							for j := range cache {
								cache[j] = -1
							}
							h := func(v int) int64 {
								if cache[v] < 0 {
									cache[v] = bound5571(x.get(v), target)
								}
								return cache[v]
							}
							var w work
							got, ok := shortestLazy(g, p[0], p[1], nil, nil, h, &w)
							if ok != want[i].ok || ok && pathCmp(got, want[i].p) != 0 || w.scans != want[i].w.scans || w.labels != want[i].w.labels {
								panic("path/work identity")
							}
							total += x.bytes - bb
							reads += x.reads - br
							hits += x.hits - bh
							peak = max(peak, x.peak)
						}
						fmt.Printf("block%d packed%t budget%d shared%t completePayload%d directory%d reads%d bytes%d hits%d peak%d ns%d exact=yes\n", block, packed, budget, shared, c.size, len(c.dir)*48, reads, total, hits, peak, time.Since(st).Nanoseconds())
					}
				}
			}()
		}
	}
}
