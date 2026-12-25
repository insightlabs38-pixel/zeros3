package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Exact prior unit306 reference, retained here for the paired comparison.
type l306node struct {
	ref      listRef
	n        int
	children []listRef
	parts    []df302part
}
type l306part struct {
	n    int
	size int64
}
type l306graph struct {
	nodes                     map[[32]byte]*l306node
	parts                     map[[32]byte]l306part
	get                       listGetter
	reads, updates, nodeBytes int64
}

func l306New(s *Store, h *packHandles) *l306graph {
	return &l306graph{nodes: map[[32]byte]*l306node{}, parts: map[[32]byte]l306part{}, get: s.listNodeStored(h)}
}
func (g *l306graph) part(p df302part, sign int) error {
	old := g.parts[p.sum]
	if old.n > 0 && old.size != p.n {
		return fmt.Errorf("part geometry")
	}
	old.n += sign
	if old.n < 0 {
		return fmt.Errorf("negative live count")
	}
	old.size = p.n
	if old.n == 0 {
		delete(g.parts, p.sum)
	} else {
		g.parts[p.sum] = old
	}
	g.updates++
	return nil
}
func (g *l306graph) node(r listRef, sign int) error {
	old := g.nodes[r.sum]
	if old != nil && old.ref != r {
		return fmt.Errorf("native node identity")
	}
	if sign > 0 && old != nil {
		old.n++
		return nil
	}
	if sign < 0 {
		if old == nil || old.n < 1 {
			return fmt.Errorf("negative node count")
		}
		old.n--
		if old.n > 0 {
			return nil
		}
	} else {
		b, e := g.get(&r)
		if e != nil {
			return e
		}
		g.reads++
		g.nodeBytes += int64(len(b))
		rows, e := parseListNode(&r, b)
		if e != nil {
			return e
		}
		old = &l306node{ref: r, n: 1}
		if r.level == 0 {
			e = df302Rows(rows, func(p df302part) error { old.parts = append(old.parts, p); return nil })
			if e != nil {
				return e
			}
		} else {
			for ; len(rows) > 0; rows = rows[listChildRow:] {
				old.children = append(old.children, listChild(rows, r.level-1))
			}
		}
		g.nodes[r.sum] = old
	}
	if e := g.part(df302part{r.sum, int64(r.n), true}, sign); e != nil {
		return e
	}
	for _, p := range old.parts {
		if e := g.part(p, sign); e != nil {
			return e
		}
	}
	for _, c := range old.children {
		if e := g.node(c, sign); e != nil {
			return e
		}
	}
	if sign < 0 {
		delete(g.nodes, r.sum)
	}
	return nil
}
func (g *l306graph) apply(data []byte, sign int, dag bool) error {
	man, tail, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		return e
	}
	if dag {
		if e = g.node(man.pages.list, sign); e != nil {
			return e
		}
	} else {
		var first error
		get := func(r *listRef) ([]byte, error) {
			b, e := g.get(r)
			if e == nil {
				g.reads++
				g.nodeBytes += int64(len(b))
			}
			return b, e
		}
		e = listWalk(&man.pages.list, 0, 0, man.pages.list.bytes, get, func(r *listRef, _ []byte, rows []byte, _ int64, e error) {
			if first != nil {
				return
			}
			if e != nil {
				first = e
				return
			}
			first = g.part(df302part{r.sum, int64(r.n), true}, sign)
			if first == nil && r.level == 0 {
				first = df302Rows(rows, func(p df302part) error { return g.part(p, sign) })
			}
		})
		if e != nil {
			return e
		}
		if first != nil {
			return first
		}
	}
	return df302Rows(tail, func(p df302part) error { return g.part(p, sign) })
}

type l351Node struct {
	ref  listRef
	refs int64
}
type l351Chunk struct{ n, refs int64 }
type l351Graph struct {
	nodes  map[[32]byte]l351Node
	chunks map[[32]byte]l351Chunk
}
type l351Work struct{ nodes, rows, nodeBytes, changedNodes, changedChunks int64 }

// Test-only graph reference. Settle counts from highest level down, reading
// only zero crossings. Keep every change private until all reads succeed.
func (g *l351Graph) update(s *Store, plus, minus [][]byte) (l351Work, error) {
	var st l351Work
	var levels [listMaxLevel + 1]map[[32]byte]l351Node
	dc := map[[32]byte]l351Chunk{}
	dn := map[[32]byte]l351Node{}
	edge := func(r listRef, sign int64) error {
		if e := r.check(); e != nil {
			return e
		}
		m := levels[r.level]
		if m == nil {
			m = map[[32]byte]l351Node{}
			levels[r.level] = m
		}
		p, ok := m[r.sum]
		if ok && p.ref != r {
			return fmt.Errorf("different node reference")
		}
		p.ref = r
		p.refs += sign
		m[r.sum] = p
		return nil
	}
	chunk := func(p df302part, sign int64) error {
		d, ok := dc[p.sum]
		if ok && d.n != p.n {
			return fmt.Errorf("different data length")
		}
		d.n = p.n
		d.refs += sign
		dc[p.sum] = d
		return nil
	}
	root := func(raw []byte, sign int64) error {
		m, tail, e := decodePagedManifest(raw, false, false, nil)
		if e != nil {
			return e
		}
		if e = edge(m.pages.list, sign); e != nil {
			return e
		}
		st.rows += int64(len(tail) / manifestBinChunk)
		return df302Rows(tail, func(p df302part) error { return chunk(p, sign) })
	}
	for _, raw := range plus {
		if e := root(raw, 1); e != nil {
			return st, e
		}
	}
	for _, raw := range minus {
		if e := root(raw, -1); e != nil {
			return st, e
		}
	}
	h := &packHandles{}
	defer h.close()
	get := s.listNodeStored(h)
	for level := listMaxLevel; level >= 0; level-- {
		for sum, d := range levels[level] {
			cur, ok := g.nodes[sum]
			if ok && cur.ref != d.ref {
				return st, fmt.Errorf("different live reference")
			}
			n := cur.refs + d.refs
			if n < 0 || n > math.MaxUint32 {
				return st, fmt.Errorf("invalid node count")
			}
			if d.refs == 0 {
				continue
			}
			dn[sum] = l351Node{d.ref, n}
			if (cur.refs == 0) == (n == 0) {
				continue
			}
			sign := int64(1)
			if n == 0 {
				sign = -1
			}
			raw, e := get(&d.ref)
			if e != nil {
				return st, e
			}
			rows, e := parseListNode(&d.ref, raw)
			if e != nil {
				return st, e
			}
			st.nodes++
			st.nodeBytes += int64(len(raw))
			if e = chunk(df302part{sum, int64(d.ref.n), true}, sign); e != nil {
				return st, e
			}
			if level == 0 {
				st.rows += int64(len(rows) / manifestBinChunk)
				if e = df302Rows(rows, func(p df302part) error { return chunk(p, sign) }); e != nil {
					return st, e
				}
			} else {
				for ; len(rows) > 0; rows = rows[listChildRow:] {
					if e = edge(listChild(rows, uint8(level-1)), sign); e != nil {
						return st, e
					}
				}
			}
		}
	}
	for sum, d := range dc {
		c, ok := g.chunks[sum]
		if ok && c.n != d.n {
			return st, fmt.Errorf("different live chunk length")
		}
		d.refs += c.refs
		if d.refs < 0 || d.refs > math.MaxUint32 {
			return st, fmt.Errorf("invalid chunk count")
		}
		dc[sum] = d
	}
	for sum, d := range dn {
		if d.refs == 0 {
			delete(g.nodes, sum)
		} else {
			g.nodes[sum] = d
		}
	}
	for sum, d := range dc {
		if d.refs == 0 {
			delete(g.chunks, sum)
		} else {
			g.chunks[sum] = d
		}
	}
	st.changedNodes = int64(len(dn))
	st.changedChunks = int64(len(dc))
	return st, nil
}
func TestBacklogListGraph351(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_302_ROOT")
	for _, c := range []struct {
		name, path string
		size       int
	}{{"cldr", "ingest84/corpus/real-cldr-crd-concat", 128 << 20}, {"elf", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20}} {
		t.Run(c.name, func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, c.path))
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			hash := sha256.New()
			var readers []io.Reader
			rem := c.size
			for rem > 0 {
				n := min(rem, len(src))
				readers = append(readers, bytes.NewReader(src[:n]))
				hash.Write(src[:n])
				rem -= n
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(c.size)}, io.MultiReader(readers...))
			if e != nil {
				t.Fatal(e)
			}
			baseEnt := ent
			var baseSHA [32]byte
			copy(baseSHA[:], hash.Sum(nil))
			grab := func(e *objectEntry) []byte {
				b, err := s.loadManifestBytes(e.manifestUUID, e.manifestSHA256)
				if err != nil || !isPagedManifest(b) {
					t.Fatal("actual paged manifest", err)
				}
				return b
			}
			roots := [][]byte{grab(ent)}
			for i := 0; i < 24; i++ {
				extra := src[i*65536 : (i+1)*65536]
				hash.Write(extra)
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
				roots = append(roots, grab(ent))
			}
			finalEnt := ent
			var finalSHA [32]byte
			copy(finalSHA[:], hash.Sum(nil))
			controlData := bytes.Clone(src[:16<<20])
			for i, j := 0, len(controlData)-1; i < j; i, j = i+1, j-1 {
				controlData[i], controlData[j] = controlData[j], controlData[i]
			}
			ctrl, e := s.appendObject(appendRequest{bucket: "b", key: "other", size: int64(len(controlData))}, bytes.NewReader(controlData))
			if e != nil {
				t.Fatal(e)
			}
			roots = append(roots, grab(ctrl))
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			df302Verify(t, s, baseEnt, baseSHA)
			df302Verify(t, s, finalEnt, finalSHA)
			df302Verify(t, s, ctrl, sha256.Sum256(controlData))
			// Oracle complete root enumerations outside measured work. Baseline only
			// enumerates changed roots, rather than artificially rescanning all history.
			inv := make([]df302inventory, len(roots))
			for i, raw := range roots {
				h := &packHandles{}
				inv[i], _, e = df302Base(s, raw, h)
				h.close()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, history := range []bool{false, true} {
				for rot := 0; rot < 2; rot++ {
					g := l351Graph{map[[32]byte]l351Node{}, map[[32]byte]l351Chunk{}}
					active := map[int]int{}
					var full, inc l351Work
					var fullWall, incWall, priorWall time.Duration
					prior := l306New(s, nil)
					var priorAlloc uint64
					var peakStoredEdges, peakCountNodes int
					var fullAlloc, incAlloc uint64
					run := func(add, del []int) {
						var p, m [][]byte
						for _, i := range add {
							p = append(p, roots[i])
							active[i]++
						}
						for _, i := range del {
							m = append(m, roots[i])
							active[i]--
							if active[i] < 0 {
								t.Fatal("invalid test script")
							}
						}
						baseline := func() {
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							for _, raw := range append(append([][]byte{}, p...), m...) {
								h := &packHandles{}
								_, w, err := df302Base(s, raw, h)
								h.close()
								if err != nil {
									t.Fatal(err)
								}
								full.nodes += w.nodes
								full.rows += w.rows
								full.nodeBytes += w.readBytes + w.memoBytes
							}
							fullWall += time.Since(at)
							runtime.ReadMemStats(&b)
							fullAlloc += b.TotalAlloc - a.TotalAlloc
						}
						fast := func() {
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							st, err := g.update(s, p, m)
							incWall += time.Since(at)
							runtime.ReadMemStats(&b)
							incAlloc += b.TotalAlloc - a.TotalAlloc
							if err != nil {
								t.Fatal(err)
							}
							inc.nodes += st.nodes
							inc.rows += st.rows
							inc.nodeBytes += st.nodeBytes
							inc.changedNodes += st.changedNodes
							inc.changedChunks += st.changedChunks
						}
						previous := func() {
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							for _, raw := range p {
								if e := prior.apply(raw, 1, true); e != nil {
									t.Fatal(e)
								}
							}
							for _, raw := range m {
								if e := prior.apply(raw, -1, true); e != nil {
									t.Fatal(e)
								}
							}
							priorWall += time.Since(at)
							runtime.ReadMemStats(&b)
							priorAlloc += b.TotalAlloc - a.TotalAlloc
						}
						if rot == 0 {
							baseline()
							previous()
							fast()
						} else {
							fast()
							previous()
							baseline()
						}
						// Both count actual appearing nodes and outgoing edges, but unit306 retains
						// decoded child/leaf slices; the new top-down reference re-reads on death.
						var edges int
						if len(prior.nodes) != len(g.nodes) || len(prior.parts) != len(g.chunks) {
							t.Fatal("prior DAG membership")
						}
						for k, v := range prior.nodes {
							q, ok := g.nodes[k]
							if !ok || q.ref != v.ref || q.refs != int64(v.n) {
								t.Fatal("exact prior DAG node count")
							}
							edges += len(v.children) + len(v.parts)
						}
						for k, v := range prior.parts {
							q, ok := g.chunks[k]
							if !ok || q.n != v.size || q.refs != int64(v.n) {
								t.Fatal("exact prior DAG edge count")
							}
						}
						peakStoredEdges = max(peakStoredEdges, edges)
						peakCountNodes = max(peakCountNodes, len(g.nodes))
						nodes := map[[32]byte]listRef{}
						parts := map[[32]byte]df302part{}
						for i, n := range active {
							if n == 0 {
								continue
							}
							for k, v := range inv[i].nodes {
								nodes[k] = v
							}
							for k, v := range inv[i].parts {
								parts[k] = v
							}
						}
						if len(nodes) != len(g.nodes) || len(parts) != len(g.chunks) {
							t.Fatal("exact live membership counts", len(nodes), len(g.nodes), len(parts), len(g.chunks))
						}
						for k, v := range nodes {
							q, ok := g.nodes[k]
							if !ok || q.ref != v || q.refs <= 0 {
								t.Fatal("exact node membership")
							}
						}
						for k, v := range parts {
							q, ok := g.chunks[k]
							if !ok || q.n != v.n || q.refs <= 0 {
								t.Fatal("exact chunk membership")
							}
						}
					}
					run([]int{0}, nil)
					for i := 1; i < 25; i++ {
						var del []int
						if !history {
							del = []int{i - 1}
						}
						run([]int{i}, del)
					}
					run([]int{25, 24}, nil)
					run(nil, []int{25, 24})
					if history {
						for i := 23; i >= 0; i-- {
							run(nil, []int{i})
						}
					}
					run(nil, []int{24})
					if len(g.nodes)+len(g.chunks) != 0 {
						t.Fatal("failed complete retirement")
					}
					t.Logf("family=%s history=%v rot=%d prior306_nodes=%d prior306_edges=%d prior306_node_bytes=%d prior306_wall=%s prior306_alloc=%d peak_prior_cached_edges=%d peak_new_count_nodes=%d", c.name, history, rot, prior.reads, prior.updates, prior.nodeBytes, priorWall, priorAlloc, peakStoredEdges, peakCountNodes)
					t.Logf("family=%s history=%v rot=%d changed_root_full_nodes=%d full_rows=%d full_node_bytes=%d counted_nodes=%d counted_rows=%d counted_node_bytes=%d modified_node_counts=%d modified_chunk_counts=%d full_wall=%s counted_wall=%s full_alloc=%d counted_alloc=%d", c.name, history, rot, full.nodes, full.rows, full.nodeBytes, inc.nodes, inc.rows, inc.nodeBytes, inc.changedNodes, inc.changedChunks, fullWall, incWall, fullAlloc, incAlloc)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
