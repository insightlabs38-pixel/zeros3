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
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

type page struct {
	raw   []byte
	edges int
	hash  [32]byte
}
type pageKey struct {
	group     uint32
	direction uint8
	policy    int8
}

func partitions(g graph, width uint32, mode int, dir uint8, policy int8) map[pageKey]page {
	// mode 0: dense ordinal partitions and ordinal targets; mode 1 stable ID partitions and targets.
	result := map[pageKey]page{}
	ids := make(map[uint32]uint32, len(g.ids))
	for i, id := range g.ids {
		ids[id] = uint32(i)
	}
	edges := slices.Clone(g.edges)
	if dir != 0 {
		for i := range edges {
			edges[i].a, edges[i].b = edges[i].b, edges[i].a
		}
		slices.SortFunc(edges, cmpT)
	}
	// Mark all vertices, including isolated vertices after a filter. Each page stores original
	// source identity to distinguish legitimate zero-degree rows from missing rows.
	rows := make(map[uint32][]byte)
	counts := make(map[uint32]int)
	n := 0
	for i, id := range g.ids {
		key := id / width
		if mode == 0 {
			key = uint32(i) / width
		}
		v := rows[key]
		v = binary.LittleEndian.AppendUint32(v, id)
		l := len(v)
		v = binary.LittleEndian.AppendUint32(v, 0)
		for n < len(edges) && edges[n].a < id {
			panic("missing source")
		}
		for n < len(edges) && edges[n].a == id {
			e := edges[n]
			n++
			if policy != 127 && e.typ != policy {
				continue
			}
			t := e.b
			if mode == 0 {
				t = ids[t]
			}
			v = binary.LittleEndian.AppendUint32(v, t)
			v = append(v, byte(e.typ))
			counts[key]++
		}
		binary.LittleEndian.PutUint32(v[l:l+4], uint32((len(v)-l-4)/5))
		rows[key] = v
	}
	if n != len(edges) {
		panic("lost edges")
	}
	for k, v := range rows {
		result[pageKey{k, dir, policy}] = page{v, counts[k], sha256.Sum256(v)}
	}
	return result
}
func semantic(g graph, ps map[pageKey]page, mode int, dir uint8, policy int8) {
	// Independent reconstructed input rows; every identity and multiplicity compared to the actual source.
	var recovered []triple
	seen := map[uint32]bool{}
	for k, p := range ps {
		if k.direction != dir || k.policy != policy || sha256.Sum256(p.raw) != p.hash {
			panic("page binding")
		}
		b := p.raw
		c := 0
		for len(b) > 0 {
			if len(b) < 8 {
				panic("short row")
			}
			id, n := binary.LittleEndian.Uint32(b), int(binary.LittleEndian.Uint32(b[4:]))
			b = b[8:]
			if n > len(b)/5 || seen[id] {
				panic("page rows")
			}
			seen[id] = true
			for range n {
				to, typ := binary.LittleEndian.Uint32(b), int8(b[4])
				b = b[5:]
				if mode == 0 {
					if int(to) >= len(g.ids) {
						panic("ordinal")
					}
					to = g.ids[to]
				}
				a, z := id, to
				if dir != 0 {
					a, z = z, a
				}
				recovered = append(recovered, triple{a, z, typ})
				c++
			}
		}
		if c != p.edges {
			panic("count")
		}
	}
	if len(seen) != len(g.ids) {
		panic("vertices")
	}
	for _, id := range g.ids {
		if !seen[id] {
			panic("vertex missing")
		}
	}
	slices.SortFunc(recovered, cmpT)
	x := 0
	for _, e := range g.edges {
		if policy != 127 && e.typ != policy {
			continue
		}
		if x >= len(recovered) || recovered[x] != e {
			panic("semantic identity")
		}
		x++
	}
	if x != len(recovered) {
		panic("extra rows")
	}
}

type changes5598 struct {
	touched                              map[uint32]bool
	added, gone, vertexAdded, vertexGone int
}

func changes(old, now graph, dir uint8, policy int8) changes5598 {
	c := changes5598{touched: map[uint32]bool{}}
	for i, j := 0, 0; i < len(old.ids) || j < len(now.ids); {
		if i == len(old.ids) || j < len(now.ids) && now.ids[j] < old.ids[i] {
			c.touched[now.ids[j]] = true
			c.vertexAdded++
			j++
			continue
		}
		if j == len(now.ids) || old.ids[i] < now.ids[j] {
			c.touched[old.ids[i]] = true
			c.vertexGone++
			i++
			continue
		}
		i++
		j++
	}
	mark := func(e triple, add bool) {
		if policy != 127 && policy != e.typ {
			return
		}
		v := e.a
		if dir != 0 {
			v = e.b
		}
		c.touched[v] = true
		if add {
			c.added++
		} else {
			c.gone++
		}
	}
	for i, j := 0, 0; i < len(old.edges) || j < len(now.edges); {
		if i == len(old.edges) || j < len(now.edges) && cmpT(now.edges[j], old.edges[i]) < 0 {
			mark(now.edges[j], true)
			j++
			continue
		}
		if j == len(now.edges) || cmpT(old.edges[i], now.edges[j]) < 0 {
			mark(old.edges[i], false)
			i++
			continue
		}
		i++
		j++
	}
	return c
}

type totals struct{ fullBytes, changedBytes, deltaBytes, changedUnits, fullUnits, edges, changedEdges, added, gone, vertexAdded, vertexGone int64 }

func main() {
	gs := load(os.Args[1])
	for _, dir := range []uint8{0, 1} {
		for _, policy := range []int8{127, -1} {
			var t totals
			prev := partitions(gs[0], 1, 1, dir, policy)
			semantic(gs[0], prev, 1, dir, policy)
			for i := 1; i < len(gs); i++ {
				a, b := gs[i-1], gs[i]
				c := changes(a, b, dir, policy)
				// Independent full new source oracle; in a native implementation this is selective
				// range reads after source tree diff. Reference counts bytes, never claims actual avoided I/O.
				oracle := partitions(b, 1, 1, dir, policy)
				next := make(map[pageKey]page, len(oracle))
				t.deltaBytes += int64((c.added+c.gone)*10 + (c.vertexAdded+c.vertexGone)*5)
				t.added += int64(c.added)
				t.gone += int64(c.gone)
				t.vertexAdded += int64(c.vertexAdded)
				t.vertexGone += int64(c.vertexGone)
				for k, p := range oracle {
					t.fullBytes += int64(len(p.raw))
					t.fullUnits++
					t.edges += int64(p.edges)
					if !c.touched[k.group] {
						q, ok := prev[k]
						if !ok || !bytes.Equal(q.raw, p.raw) || q.edges != p.edges {
							panic("unmarked changed adjacency")
						}
						next[k] = q
					} else {
						next[k] = p
						t.changedUnits++
						t.changedBytes += int64(len(p.raw))
						t.changedEdges += int64(p.edges)
					}
				}
				for k := range prev {
					if _, ok := oracle[k]; !ok && !c.touched[k.group] {
						panic("unmarked removal")
					}
				}
				semantic(b, next, 1, dir, policy)
				prev = next
			}
			fmt.Printf("direction%d policy%d transitions%d fullBytes%d changedBytes%d deltaBytes%d fullUnits%d changedUnits%d edges%d changedEdges%d edgeAdded%d edgeGone%d vertexAdded%d vertexGone%d exact=yes\n", dir, policy, len(gs)-1, t.fullBytes, t.changedBytes, t.deltaBytes, t.fullUnits, t.changedUnits, t.edges, t.changedEdges, t.added, t.gone, t.vertexAdded, t.vertexGone)
		}
	}
}
