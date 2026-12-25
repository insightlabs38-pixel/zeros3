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
func l306Equal(a, b *l306graph) bool {
	if len(a.parts) != len(b.parts) {
		return false
	}
	for k, v := range a.parts {
		if other, ok := b.parts[k]; !ok || other.size != v.size || other.n <= 0 {
			return false
		}
	}
	return true
}

type l306event struct{ i, sign int }

func l306Events(n, keep int) []l306event {
	var out []l306event
	for i := 0; i < n; i++ {
		out = append(out, l306event{i, 1})
		if i >= keep {
			out = append(out, l306event{i - keep, -1})
		}
		if i%7 == 0 {
			out = append(out, l306event{i, 1}, l306event{i, -1})
		}
	}
	for i := n - keep; i < n; i++ {
		out = append(out, l306event{i, -1})
	}
	return out
}
func TestBacklogList306(t *testing.T) {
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
					t.Fatal("native paged list", e)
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
				events := l306Events(len(roots), keep)
				a, b := l306New(s, nil), l306New(s, nil)
				for j, event := range events {
					if e = a.apply(roots[event.i], event.sign, false); e != nil {
						t.Fatal(e)
					}
					if e = b.apply(roots[event.i], event.sign, true); e != nil || !l306Equal(a, b) {
						t.Fatal("exact closure liveness at each root transition", keep, j, e)
					}
				}
				if len(a.parts) != 0 || len(b.parts) != 0 || len(b.nodes) != 0 {
					t.Fatal("unreleased DAG")
				}
				for _, memo := range []bool{false, true} {
					for rotation := 0; rotation < 3; rotation++ {
						for _, dag := range []bool{rotation%2 == 1, rotation%2 == 0} {
							runtime.GC()
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							at := time.Now()
							var handles *packHandles
							if memo {
								handles = &packHandles{}
							}
							g := l306New(s, handles)
							var peakNodes, peakParts int
							for _, v := range events {
								if e = g.apply(roots[v.i], v.sign, dag); e != nil {
									t.Fatal(e)
								}
								peakNodes = max(peakNodes, len(g.nodes))
								peakParts = max(peakParts, len(g.parts))
							}
							if handles != nil {
								handles.close()
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&after)
							if len(g.parts) != 0 || len(g.nodes) != 0 {
								t.Fatal("empty retired reference")
							}
							t.Logf("family=%s keep=%d events=%d memo=%t dag=%t rotation=%d nodes_read=%d node_bytes=%d part_updates=%d peak_nodes=%d peak_parts=%d allocations=%d wall=%s", c.name, keep, len(events), memo, dag, rotation, g.reads, g.nodeBytes, g.updates, peakNodes, peakParts, after.TotalAlloc-before.TotalAlloc, wall)
						}
					}
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep verify", e, v.Issues)
			}
		})
	}
}
