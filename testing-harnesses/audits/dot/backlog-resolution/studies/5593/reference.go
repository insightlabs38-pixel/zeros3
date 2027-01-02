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

type stat struct {
	pages, hits, bytes, hitBytes, edges, hitEdges, windows int
	ns                                                     int64
}

func main() {
	gs := load(os.Args[1])
	for _, width := range []uint32{256, 1024, 4096} {
		for _, dir := range []uint8{0, 1} {
			for _, policy := range []int8{127, -1} {
				for mode := 0; mode <= 1; mode++ {
					var sum stat
					prev := map[pageKey]page{}
					for i, g := range gs {
						start := time.Now()
						cur := partitions(g, width, mode, dir, policy)
						sum.ns += time.Since(start).Nanoseconds()
						next := make(map[pageKey]page, len(cur))
						for k, p := range cur {
							q, ok := prev[k]
							if i > 0 {
								sum.pages++
								sum.bytes += len(p.raw)
								sum.edges += p.edges
							}
							if ok && q.hash == p.hash {
								if q.edges != p.edges || !bytes.Equal(q.raw, p.raw) {
									panic("digest mismatch")
								}
								next[k] = q
								if i > 0 {
									sum.hits++
									sum.hitBytes += len(p.raw)
									sum.hitEdges += p.edges
								}
							} else {
								next[k] = p
							}
						}
						semantic(g, next, mode, dir, policy)
						if i > 0 {
							sum.windows++
						}
						prev = next
					}
					fmt.Printf("width%d direction%d policy%d mode%d transitions%d pages%d hits%d bytes%d hitBytes%d edges%d hitEdges%d freshBuildNs%d exact=yes\n", width, dir, policy, mode, sum.windows, sum.pages, sum.hits, sum.bytes, sum.hitBytes, sum.edges, sum.hitEdges, sum.ns)
				}
			}
		}
	}
}
