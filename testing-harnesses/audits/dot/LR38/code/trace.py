"""Instrument existing single-index ownership without changing the cache policy."""
from pathlib import Path
import sys
src,dst = map(Path,sys.argv[1:])
s=src.read_text()
def exact(text, old, new):
    assert text.count(old)==1,(text.count(old),old)
    return text.replace(old,new,1)
a,b=s.index("func (c *authIdxCache) get("),s.index("// AuthorityMigrate admits")
z=s[a:b]
z=exact(z,"""	c.mu.Lock()
	e := c.m[sha]""","""	return c.lr38get(sha, b, p, "other")
}

func (c *authIdxCache) lr38get(sha [32]byte, b []byte, p dwDcoreParams, lane string) (*dwDcoreIndex, error) {
	c.mu.Lock()
	state38 := "join"
	e := c.m[sha]""")
z=exact(z,"""	if e == nil {
		e = &authIdxEnt{}""","""	if e == nil {
		state38 = "miss"
		e = &authIdxEnt{}""")
z=exact(z,"""		c.order = append(slices.Delete(c.order, i, i+1), sha)
	}
	c.mu.Unlock()""","""		state38 = "hit"
		c.order = append(slices.Delete(c.order, i, i+1), sha)
	}
	lr38Event("A", sha, lane, state38, int64(cap(b)), 0, c.used, c.budget)
	c.mu.Unlock()""")
z=exact(z,"""		x, err := dwDcoreBuildIndex([][]byte{b}, p)
		c.mu.Lock()""","""		t38 := time.Now()
		x, err := dwDcoreBuildIndex([][]byte{b}, p)
		d38 := time.Since(t38).Nanoseconds()
		c.mu.Lock()""")
z=exact(z,"""		if err != nil {
			delete(c.m, sha)""","""		if err != nil {
			lr38Event("B", sha, lane, "error", 0, d38, c.used, c.budget)
			delete(c.m, sha)""")
z=exact(z,"""		if e.cost > c.budget {
			delete(c.m, sha)""","""		if e.cost > c.budget {
			lr38Event("B", sha, lane, "oversize", e.cost, d38, c.used, c.budget)
			delete(c.m, sha)""")
z=exact(z,"""			c.used -= c.m[old].cost
			delete(c.m, old)""","""			c.used -= c.m[old].cost
			lr38Event("D", old, lane, "evicted", c.m[old].cost, 0, c.used, c.budget)
			delete(c.m, old)""")
z=exact(z,"""		c.used += e.cost
	})""","""		c.used += e.cost
		lr38Event("B", sha, lane, "retained", e.cost, d38, c.used, c.budget)
	})""")
s=s[:a]+z+s[b:]
s=exact(s,"m.idx.get(srcs[k].sha, srcs[k].data, prm)",'m.idx.lr38get(srcs[k].sha, srcs[k].data, prm, "migrate")')
s=exact(s,"m.idx.get(j.srcs[0].sha, xs[0], prm)",'m.idx.lr38get(j.srcs[0].sha, xs[0], prm, "trial")')
s=exact(s,"m.idx.get(un.sha, b, prm)",'m.idx.lr38get(un.sha, b, prm, "refine")')
s=exact(s,"x, err := m.idx.get(g.nodes[u].sha, b, prm)\n\t\tif err", 'x, err := m.idx.lr38get(g.nodes[u].sha, b, prm, "base-warm")\n\t\tif err')
s=exact(s,"if x, err := m.idx.get(g.nodes[u].sha, b, prm); err == nil", 'if x, err := m.idx.lr38get(g.nodes[u].sha, b, prm, "verify"); err == nil')
dst.write_text(s)
