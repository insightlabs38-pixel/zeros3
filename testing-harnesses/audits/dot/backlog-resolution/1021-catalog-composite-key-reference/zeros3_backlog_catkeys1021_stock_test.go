package main

import (
	"bytes"
	"fmt"
	"sort"
)

type repCatalogStock1021 struct {
	env    *repEnv
	src    repSource
	domain func(*repObject, repIndex) string

	roots map[[32]byte][][32]byte          // live root -> representations of its tree that own sections
	reps  map[[32]byte]*repCatRepStock1021 // representation -> its sections, with the number of roots holding it
	secs  map[[32]byte]*repCatSecStock1021 // section component -> records and the representations listing it
	idx   map[string][]repCatEntry         // domain || key -> owning sections
}

type repCatRepStock1021 struct {
	rep   *repObject
	roots int
}

type repCatSecStock1021 struct {
	domain string
	keys   [][]byte
	reps   map[[32]byte]int
}

// repOwner is one record that maps a key: the section holding it, the SHA-256
// it names and the representations that list the section.

// repDefaultDomainStock1021 separates native identities by kind and key width.
func repDefaultDomainStock1021(rep *repObject, x repIndex) string {
	if rep.Kind == repKindMerkle && len(rep.Recipe) > 0 {
		return repMerkleDomain(rep.Recipe[0], x.KeyWidth)
	}
	return fmt.Sprintf("k%d/w%d", rep.Kind, x.KeyWidth)
}

func newRepCatalogStock1021(src repSource) *repCatalogStock1021 {
	return &repCatalogStock1021{src: src, env: &repEnv{Src: src, Limits: repProdLimits}, domain: repDefaultDomainStock1021,
		roots: map[[32]byte][][32]byte{}, reps: map[[32]byte]*repCatRepStock1021{}, secs: map[[32]byte]*repCatSecStock1021{}, idx: map[string][]repCatEntry{}}
}

// rebuildRepCatalogStock1021 is the restart path: a fresh catalog from the live roots only.
func rebuildRepCatalogStock1021(src repSource, roots [][32]byte) (*repCatalogStock1021, error) {
	c := newRepCatalogStock1021(src)
	for _, r := range roots {
		if err := c.ingest(r); err != nil {
			return nil, fmt.Errorf("rebuilding from root %x: %w", r[:6], err)
		}
	}
	return c, nil
}

func (c *repCatalogStock1021) tree(root [32]byte) (map[[32]byte]*repObject, error) {
	out := map[[32]byte]*repObject{}
	height := map[[32]byte]int{}
	maxDepth := c.env.Limits.norm().MaxDepth
	var visit func(id [32]byte, depth int, path [][32]byte) (int, error)
	visit = func(id [32]byte, depth int, path [][32]byte) (int, error) {
		for _, p := range path {
			if p == id { // checked before the shared-descendant shortcut: a node in progress is not done
				return 0, fmt.Errorf("%w: %x", errRepCycle, id[:6])
			}
		}
		if _, ok := out[id]; ok {
			// a shared descendant is read once; each further use is checked against its height
			if h := height[id]; depth+h-1 > maxDepth {
				return 0, fmt.Errorf("%w: %x reaches depth %d (maximum %d)", errRepDepth, id[:6], depth+h-1, maxDepth)
			}
			return height[id], nil
		}
		rep, err := c.env.load(id, depth, path)
		if err != nil {
			return 0, err
		}
		out[id] = rep
		p := append(append([][32]byte(nil), path...), id)
		h := 1
		for i := range rep.Members {
			if rep.Members[i].Role == repDerived {
				ch, err := visit(rep.Members[i].Child, depth+1, p)
				if err != nil {
					return 0, err
				}
				if ch+1 > h {
					h = ch + 1
				}
			}
		}
		height[id] = h
		return h, nil
	}
	_, err := visit(root, 1, nil)
	return out, err
}

// ingest makes root a live root: every record section its representation tree
// lists is verified and read once, and its records become lookups. A missing or
// corrupt representation or section fails the whole call and leaves the catalog
// unchanged. Ingesting a live root again changes nothing.
func (c *repCatalogStock1021) ingest(root [32]byte) error {
	if _, ok := c.roots[root]; ok {
		return nil
	}
	reps, err := c.tree(root)
	if err != nil {
		return err
	}
	loaded := map[[32]byte]*repCatSecStock1021{}
	type rec struct {
		sec    [32]byte
		key    []byte
		target [32]byte
	}
	var recs []rec
	for _, rep := range reps {
		for _, x := range rep.Indexes {
			if _, ok := c.secs[x.Ref]; ok {
				continue
			}
			if _, ok := loaded[x.Ref]; ok {
				continue
			}
			s := &repCatSecStock1021{domain: c.domain(rep, x), reps: map[[32]byte]int{}}
			loaded[x.Ref] = s
			if err := repScanIndex(c.src, x, func(k []byte, t [32]byte) error {
				kk := append([]byte(nil), k...)
				s.keys = append(s.keys, kk)
				recs = append(recs, rec{x.Ref, kk, t})
				return nil
			}); err != nil {
				return fmt.Errorf("section %x: %w", x.Ref[:6], err)
			}
		}
	}
	for ref, s := range loaded {
		c.secs[ref] = s
	}
	for _, r := range recs {
		k := c.secs[r.sec].domain + "\x00" + string(r.key)
		c.idx[k] = append(c.idx[k], repCatEntry{r.sec, r.target})
	}
	var owners [][32]byte
	for id, rep := range reps {
		if len(rep.Indexes) == 0 {
			continue
		}
		owners = append(owners, id)
		cr := c.reps[id]
		if cr == nil {
			cr = &repCatRepStock1021{rep: rep}
			c.reps[id] = cr
			for _, x := range rep.Indexes {
				c.secs[x.Ref].reps[id]++
			}
		}
		cr.roots++
	}
	sort.Slice(owners, func(i, j int) bool { return bytes.Compare(owners[i][:], owners[j][:]) < 0 })
	c.roots[root] = owners
	return nil
}

// remove ends root's ownership. Mappings whose last owning section was only
// listed by representations of this root's tree disappear.
func (c *repCatalogStock1021) remove(root [32]byte) {
	owners, ok := c.roots[root]
	if !ok {
		return
	}
	delete(c.roots, root)
	for _, id := range owners {
		cr := c.reps[id]
		cr.roots--
		if cr.roots > 0 {
			continue
		}
		delete(c.reps, id)
		for _, x := range cr.rep.Indexes {
			s := c.secs[x.Ref]
			delete(s.reps, id)
			if len(s.reps) == 0 {
				c.dropSection(x.Ref, s)
			}
		}
	}
}

func (c *repCatalogStock1021) dropSection(ref [32]byte, s *repCatSecStock1021) {
	for _, k := range s.keys {
		key := s.domain + "\x00" + string(k)
		es := c.idx[key]
		out := es[:0]
		for _, e := range es {
			if e.sec != ref {
				out = append(out, e)
			}
		}
		if len(out) == 0 {
			delete(c.idx, key)
		} else {
			c.idx[key] = out
		}
	}
	delete(c.secs, ref)
}

// owners lists the records that map key in domain, one per owning section.
func (c *repCatalogStock1021) owners(domain string, key []byte) []repOwner {
	var out []repOwner
	for _, e := range c.idx[domain+"\x00"+string(key)] {
		o := repOwner{Section: e.sec, Target: e.target}
		for r := range c.secs[e.sec].reps {
			o.Reps = append(o.Reps, r)
		}
		sort.Slice(o.Reps, func(i, j int) bool { return bytes.Compare(o.Reps[i][:], o.Reps[j][:]) < 0 })
		out = append(out, o)
	}
	return out
}

// resolve returns the component a native identity maps to. Several owners that
// agree are one answer; owners that disagree return errRepAmbiguous: a native
// identity is a hint and the catalog never picks between different components.
func (c *repCatalogStock1021) resolve(domain string, key []byte) ([32]byte, bool, error) {
	es := c.idx[domain+"\x00"+string(key)]
	if len(es) == 0 {
		return [32]byte{}, false, nil
	}
	t := es[0].target
	for _, e := range es[1:] {
		if e.target != t {
			return [32]byte{}, false, fmt.Errorf("%w: %x", errRepAmbiguous, key[:min(len(key), 6)])
		}
	}
	return t, true, nil
}

// inSection reports whether the section component ref holds a record for key.
func (c *repCatalogStock1021) inSection(domain string, key []byte, ref [32]byte) bool {
	for _, e := range c.idx[domain+"\x00"+string(key)] {
		if e.sec == ref {
			return true
		}
	}
	return false
}

// mappings is the canonical dump: key -> the distinct targets, sorted. Two
// catalogs with equal mappings answer every lookup alike.
func (c *repCatalogStock1021) mappings() map[string][][32]byte {
	out := make(map[string][][32]byte, len(c.idx))
	for k, es := range c.idx {
		seen := map[[32]byte]bool{}
		var ts [][32]byte
		for _, e := range es {
			if !seen[e.target] {
				seen[e.target] = true
				ts = append(ts, e.target)
			}
		}
		sort.Slice(ts, func(i, j int) bool { return bytes.Compare(ts[i][:], ts[j][:]) < 0 })
		out[k] = ts
	}
	return out
}

// sections returns the record sections a live representation lists.
func (c *repCatalogStock1021) sections(rep [32]byte) []repIndex {
	if cr := c.reps[rep]; cr != nil {
		return append([]repIndex(nil), cr.rep.Indexes...)
	}
	return nil
}

func (c *repCatalogStock1021) entries() int   { return len(c.idx) }
func (c *repCatalogStock1021) nSections() int { return len(c.secs) }
func (c *repCatalogStock1021) records() (n int) {
	for _, es := range c.idx {
		n += len(es)
	}
	return n
}
