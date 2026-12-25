package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type l311occ struct {
	part df302part
	n    int64
}
type l311node struct {
	ref      listRef
	count    tierDelta
	children []listRef
	rows     map[[32]byte]l311occ
}
type l311contrib struct {
	leaf *l311node
	n    int64
}
type l311part struct {
	size  int64
	tail  tierDelta
	node  *l311node
	leafs []l311contrib
}
type l311graph struct {
	nodes                                                         map[[32]byte]*l311node
	parts                                                         map[[32]byte]*l311part
	get                                                           listGetter
	reads, bytes, nodeUpdates, rowUpdates, tailUpdates, pointWork int64
}

func l311New(s *Store, h *packHandles) *l311graph {
	return &l311graph{nodes: map[[32]byte]*l311node{}, parts: map[[32]byte]*l311part{}, get: s.listNodeStored(h)}
}
func (g *l311graph) part(p df302part, create bool) (*l311part, error) {
	a := g.parts[p.sum]
	if a == nil && create {
		a = &l311part{size: p.n}
		g.parts[p.sum] = a
	}
	if a == nil || a.size != p.n {
		return nil, fmt.Errorf("part geometry")
	}
	return a, nil
}
func (g *l311graph) prune(p [32]byte, a *l311part) {
	if l309Class(a.tail) == numTiers && a.node == nil && len(a.leafs) == 0 {
		delete(g.parts, p)
	}
}
func (g *l311graph) tail(p df302part, d tierDelta) error {
	a, e := g.part(p, true)
	if e != nil {
		return e
	}
	var ok bool
	a.tail, ok = l309Add(a.tail, d)
	if !ok {
		return fmt.Errorf("tail shares")
	}
	g.tailUpdates++
	g.prune(p.sum, a)
	return nil
}
func (g *l311graph) node(r listRef, d tierDelta) error {
	a := g.nodes[r.sum]
	if a != nil && a.ref != r {
		return fmt.Errorf("node geometry")
	}
	var prev tierDelta
	if a != nil {
		prev = a.count
	}
	next, ok := l309Add(prev, d)
	if !ok {
		return fmt.Errorf("node counts")
	}
	if a == nil {
		if l309Class(next) == numTiers {
			return fmt.Errorf("node zero insertion")
		}
		data, e := g.get(&r)
		if e != nil {
			return e
		}
		g.reads++
		g.bytes += int64(len(data))
		rows, e := parseListNode(&r, data)
		if e != nil {
			return e
		}
		a = &l311node{ref: r}
		if r.level == 0 {
			a.rows = map[[32]byte]l311occ{}
			if e = df302Rows(rows, func(p df302part) error {
				v := a.rows[p.sum]
				if v.n > 0 && v.part.n != p.n {
					return fmt.Errorf("row width")
				}
				v.part = p
				v.n++
				a.rows[p.sum] = v
				return nil
			}); e != nil {
				return e
			}
			for _, v := range a.rows {
				p, e := g.part(v.part, true)
				if e != nil {
					return e
				}
				p.leafs = append(p.leafs, l311contrib{a, v.n})
				g.rowUpdates++
			}
		} else {
			for ; len(rows) > 0; rows = rows[listChildRow:] {
				a.children = append(a.children, listChild(rows, r.level-1))
			}
		}
		p, e := g.part(df302part{r.sum, int64(r.n), true}, true)
		if e != nil || p.node != nil {
			return fmt.Errorf("node part")
		}
		p.node = a
		g.nodes[r.sum] = a
	}
	a.count = next
	g.nodeUpdates++
	// Exact multiplicities of ROOT occurrences: propagate signed weights to
	// node cells even if they stay alive, without walking their leaf rows.
	for _, c := range a.children {
		if e := g.node(c, d); e != nil {
			return e
		}
	}
	if l309Class(next) == numTiers {
		for _, v := range a.rows {
			p, e := g.part(v.part, false)
			if e != nil {
				return e
			}
			find := -1
			for i, ref := range p.leafs {
				if ref.leaf == a {
					find = i
					break
				}
			}
			if find < 0 {
				return fmt.Errorf("leaf contribution")
			}
			p.leafs = append(p.leafs[:find], p.leafs[find+1:]...)
			g.rowUpdates++
			g.prune(v.part.sum, p)
		}
		p, e := g.part(df302part{r.sum, int64(r.n), true}, false)
		if e != nil || p.node != a {
			return fmt.Errorf("node removal")
		}
		p.node = nil
		g.prune(r.sum, p)
		delete(g.nodes, r.sum)
	}
	return nil
}
func (g *l311graph) apply(data []byte, d tierDelta) error {
	m, tail, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		return e
	}
	if e = g.node(m.pages.list, d); e != nil {
		return e
	}
	return df302Rows(tail, func(p df302part) error { return g.tail(p, d) })
}
func (g *l311graph) count(p *l311part) tierDelta {
	out := p.tail
	if p.node != nil {
		for i, v := range p.node.count {
			out[i] += v
		}
	}
	for _, r := range p.leafs {
		g.pointWork++
		for i, v := range r.leaf.count {
			out[i] += v * r.n
		}
	}
	return out
}
func l311Equal(a *l309graph, b *l311graph) bool {
	if len(a.parts) != len(b.parts) {
		return false
	}
	for k, v := range a.parts {
		w := b.parts[k]
		if w == nil || v.size != w.size || v.counts != b.count(w) {
			return false
		}
	}
	return true
}
func TestBacklogList311(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_302_ROOT")
	for _, c := range []struct {
		name, path string
		size       int
	}{{"cldr", "ingest84/corpus/real-cldr-crd-concat", 32 << 20}, {"elf", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20}} {
		t.Run(c.name, func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, c.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, c.size)
			for i := 0; i < len(body); {
				i += copy(body[i:], src)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "stream", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			h.Write(body)
			first := ent
			var roots [][]byte
			for i := 0; i < 24; i++ {
				data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || !isPagedManifest(data) {
					t.Fatal(e)
				}
				roots = append(roots, data)
				extra := src[i*65536 : (i+1)*65536]
				h.Write(extra)
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "stream", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
			}
			var final [32]byte
			copy(final[:], h.Sum(nil))
			s.Close()
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			df302Verify(t, s, first, sha256.Sum256(body))
			df302Verify(t, s, ent, final)
			for _, keep := range []int{1, 4, 16} {
				events := l309Events(len(roots), keep, true)
				a, b := l309New(s, nil), l311New(s, nil)
				for i, event := range events {
					if e = a.apply(roots[event.i], event.d, false); e != nil {
						t.Fatal(e)
					}
					if e = b.apply(roots[event.i], event.d); e != nil || !l311Equal(a, b) {
						t.Fatal("all exact multiplicities and tier shares", keep, i, e)
					}
				}
				if len(a.parts) != 0 || len(b.parts) != 0 || len(b.nodes) != 0 {
					t.Fatal("complete retirement")
				}
				for rotation := 0; rotation < 3; rotation++ {
					for _, dag := range []bool{rotation%2 == 1, rotation%2 == 0} {
						handles := &packHandles{}
						a := l309New(s, handles)
						b := l311New(s, handles)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						at := time.Now()
						var pointTime time.Duration
						var checksum int64
						for j, event := range events {
							if dag {
								if e = b.apply(roots[event.i], event.d); e != nil {
									t.Fatal(e)
								}
							} else if e = a.apply(roots[event.i], event.d, false); e != nil {
								t.Fatal(e)
							}
							if j%8 == 0 {
								p := time.Now()
								if dag {
									for _, part := range b.parts {
										for _, n := range b.count(part) {
											checksum += n
										}
									}
								} else {
									for _, part := range a.parts {
										for _, n := range part.counts {
											checksum += n
										}
									}
								}
								pointTime += time.Since(p)
							}
						}
						wall := time.Since(at)
						handles.close()
						runtime.ReadMemStats(&after)
						if len(a.parts) != 0 || len(b.parts) != 0 || len(b.nodes) != 0 {
							t.Fatal("retirement")
						}
						t.Logf("family=%s keep=%d dag=%t rotation=%d events=%d count_checksum=%d baseline_gets=%d baseline_updates=%d indexed_gets=%d indexed_node_updates=%d inverted_row_updates=%d tail_updates=%d leaf_contrib_lookups=%d alloc=%d wall=%s periodic_full_counts=%s", c.name, keep, dag, rotation, len(events), checksum, a.reads, a.updates, b.reads, b.nodeUpdates, b.rowUpdates, b.tailUpdates, b.pointWork, after.TotalAlloc-before.TotalAlloc, wall, pointTime)
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep verify", e, v.Issues)
			}
		})
	}
}
