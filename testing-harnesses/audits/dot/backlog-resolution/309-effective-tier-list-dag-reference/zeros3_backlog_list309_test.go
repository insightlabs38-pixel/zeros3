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

func l309Class(c tierDelta) tier {
	for i := tier(0); i < numTiers; i++ {
		if c[i] > 0 {
			return i
		}
	}
	return numTiers
}
func l309Add(c, d tierDelta) (tierDelta, bool) {
	for i := range c {
		c[i] += d[i]
		if c[i] < 0 {
			return c, false
		}
	}
	return c, true
}
func l309One(t tier, n int64) tierDelta {
	var v tierDelta
	if t < numTiers {
		v[t] = n
	}
	return v
}

type l309entry struct {
	ref      listRef
	counts   tierDelta
	children []listRef
	parts    []df302part
}
type l309part struct {
	size   int64
	counts tierDelta
}
type l309graph struct {
	nodes                        map[[32]byte]*l309entry
	parts                        map[[32]byte]l309part
	get                          listGetter
	reads, bytes, updates, flips int64
}

func l309New(s *Store, h *packHandles) *l309graph {
	return &l309graph{nodes: map[[32]byte]*l309entry{}, parts: map[[32]byte]l309part{}, get: s.listNodeStored(h)}
}
func (g *l309graph) part(p df302part, d tierDelta) error {
	old := g.parts[p.sum]
	if l309Class(old.counts) != numTiers && old.size != p.n {
		return fmt.Errorf("part length")
	}
	var ok bool
	old.counts, ok = l309Add(old.counts, d)
	if !ok {
		return fmt.Errorf("negative part tier contribution")
	}
	old.size = p.n
	if l309Class(old.counts) == numTiers {
		delete(g.parts, p.sum)
	} else {
		g.parts[p.sum] = old
	}
	g.updates++
	return nil
}
func (g *l309graph) node(r listRef, d tierDelta) error {
	old := g.nodes[r.sum]
	if old != nil && old.ref != r {
		return fmt.Errorf("node geometry")
	}
	var prev tierDelta
	if old != nil {
		prev = old.counts
	}
	next, ok := l309Add(prev, d)
	if !ok {
		return fmt.Errorf("negative node tier contribution")
	}
	a, b := l309Class(prev), l309Class(next)
	if a == b {
		if old != nil {
			old.counts = next
		}
		return nil
	}
	if old == nil {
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
		old = &l309entry{ref: r}
		if r.level == 0 {
			if e = df302Rows(rows, func(p df302part) error { old.parts = append(old.parts, p); return nil }); e != nil {
				return e
			}
		} else {
			for ; len(rows) > 0; rows = rows[listChildRow:] {
				old.children = append(old.children, listChild(rows, r.level-1))
			}
		}
		g.nodes[r.sum] = old
	}
	old.counts = next
	g.flips++
	// Propagate one atomic effective-class transition, not two separate
	// removals/additions (which could temporarily destroy a shared child).
	var delta tierDelta
	if a < numTiers {
		delta[a]--
	}
	if b < numTiers {
		delta[b]++
	}
	if e := g.part(df302part{r.sum, int64(r.n), true}, delta); e != nil {
		return e
	}
	for _, p := range old.parts {
		if e := g.part(p, delta); e != nil {
			return e
		}
	}
	for _, p := range old.children {
		if e := g.node(p, delta); e != nil {
			return e
		}
	}
	if b == numTiers {
		delete(g.nodes, r.sum)
	}
	return nil
}
func (g *l309graph) apply(data []byte, d tierDelta, dag bool) error {
	man, tail, e := decodePagedManifest(data, false, false, nil)
	if e != nil {
		return e
	}
	if dag {
		if e = g.node(man.pages.list, d); e != nil {
			return e
		}
	} else {
		var first error
		get := func(r *listRef) ([]byte, error) {
			b, e := g.get(r)
			if e == nil {
				g.reads++
				g.bytes += int64(len(b))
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
			first = g.part(df302part{r.sum, int64(r.n), true}, d)
			if first == nil && r.level == 0 {
				first = df302Rows(rows, func(p df302part) error { return g.part(p, d) })
			}
		})
		if e != nil {
			return e
		}
		if first != nil {
			return first
		}
	}
	return df302Rows(tail, func(p df302part) error { return g.part(p, d) })
}
func l309Equal(a, b *l309graph) bool {
	if len(a.parts) != len(b.parts) {
		return false
	}
	for k, v := range a.parts {
		w, ok := b.parts[k]
		if !ok || v.size != w.size || l309Class(v.counts) != l309Class(w.counts) {
			return false
		}
	}
	return true
}

type l309event struct {
	i int
	d tierDelta
}

func l309Events(n, keep int, hotShift bool) []l309event {
	var out []l309event
	tiers := make([]tier, n)
	for i := 0; i < n; i++ {
		t := tier((i + 1) % 3)
		if !hotShift {
			t = tierCold
		}
		tiers[i] = t
		out = append(out, l309event{i, l309One(t, 1)})
		if i >= keep {
			out = append(out, l309event{i - keep, l309One(tiers[i-keep], -1)})
		}
		if i%5 == 0 {
			// Additional simultaneous root reference at another tier, then release.
			other := tier((int(t) + 1) % 3)
			out = append(out, l309event{i, l309One(other, 1)}, l309event{i, l309One(other, -1)})
		}
		if hotShift && i%3 == 0 {
			other := tier((int(t) + 2) % 3)
			var d tierDelta
			d[t]--
			d[other]++
			out = append(out, l309event{i, d})
			tiers[i] = other
		}
	}
	for i := n - keep; i < n; i++ {
		out = append(out, l309event{i, l309One(tiers[i], -1)})
	}
	return out
}
func TestBacklogList309(t *testing.T) {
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
				for _, shift := range []bool{false, true} {
					events := l309Events(len(roots), keep, shift)
					a, b := l309New(s, nil), l309New(s, nil)
					for i, event := range events {
						if e = a.apply(roots[event.i], event.d, false); e != nil {
							t.Fatal(e)
						}
						if e = b.apply(roots[event.i], event.d, true); e != nil || !l309Equal(a, b) {
							t.Fatal("exact effective tire class and liveness", i, e)
						}
					}
					if len(a.parts) != 0 || len(b.parts) != 0 || len(b.nodes) != 0 {
						t.Fatal("retirement")
					}
					for rotation := 0; rotation < 3; rotation++ {
						for _, dag := range []bool{rotation%2 == 1, rotation%2 == 0} {
							runtime.GC()
							var before, after runtime.MemStats
							runtime.ReadMemStats(&before)
							at := time.Now()
							handles := &packHandles{}
							g := l309New(s, handles)
							for _, event := range events {
								if e = g.apply(roots[event.i], event.d, dag); e != nil {
									t.Fatal(e)
								}
							}
							handles.close()
							wall := time.Since(at)
							runtime.ReadMemStats(&after)
							if len(g.nodes) != 0 || len(g.parts) != 0 {
								t.Fatal("remaining state")
							}
							t.Logf("family=%s keep=%d shifted_tiers=%t events=%d dag=%t rotation=%d nodes_read=%d node_bytes=%d updates=%d effective_flips=%d alloc=%d wall=%s", c.name, keep, shift, len(events), dag, rotation, g.reads, g.bytes, g.updates, g.flips, after.TotalAlloc-before.TotalAlloc, wall)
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
