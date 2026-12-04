#!/usr/bin/env python3
from pathlib import Path
import sys
base,mode=sys.argv[1:]
assert mode in ('full','overlap','balanced')
src=Path(base).read_text()
a=src.index('func (b *repBuilder) encodeMerkle(')
z=src.index('// ---- Concat / tar',a)
s=src[a:z]
def once(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
branch='if int64(len(covered))*2 < base.Count {'
if mode=='full':
 once(branch,'if true { // full current owning section when the existing bound rolls over')
else:
 p='''		covered := map[string]bool{}
		if cat != nil {
			for _, n := range m.nodes {
				if cat.inSection(dom, []byte(n.id), base.Ref) {
					covered[n.id] = true
				}
			}
		}
		if int64(len(covered))*2 < base.Count {'''
 new='''		// Compare exact key/target intersections by traversing catalog
		// membership once per current node. The catalog is held immutable by
		// the builder. New (yet uncatalogued) sections are not reusable bases.
		type baseCost struct {
			hits int64
			disagree bool
		}
		bases := make(map[[32]byte]*baseCost, len(chain))
		if cat != nil {
			for ref := range chain {
				if cat.secs[ref] != nil {
					bases[ref] = &baseCost{}
				}
			}
		}
		for _, n := range m.nodes {
			if len(bases) == 0 {
				break
			}
			for _, e := range cat.idx[dom+"\\x00"+n.id] {
				if q := bases[e.sec]; q != nil {
					if e.target == n.sha {
						q.hits++
					} else {
						q.disagree = true
					}
				}
			}
		}
		const staleWeight = %d
		cost := int64(len(m.nodes)) // one wholly current section, zero inherited stale records
		var chosen bool
		for ref, q := range bases {
			x := chain[ref]
			if q.disagree || q.hits == 0 || q.hits > x.Count || 2*q.hits < x.Count {
				continue
			}
			c := int64(len(m.nodes)) - q.hits + staleWeight*(x.Count-q.hits)
			if c < cost || chosen && c == cost && (x.Count < base.Count || x.Count == base.Count && bytes.Compare(ref[:], base.Ref[:]) < 0) {
				cost, base, chosen = c, x, true
			}
		}
		covered := map[string]bool{}
		if chosen {
			for _, n := range m.nodes {
				for _, e := range cat.idx[dom+"\\x00"+n.id] {
					if e.sec == base.Ref && e.target == n.sha {
						covered[n.id] = true
						break
					}
				}
			}
		}
		if !chosen {'''%(0 if mode=='overlap' else 2)
 once(p,new)
print(src[:a]+s+src[z:],end='')
