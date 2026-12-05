"""Independent contraction/expansion storage changes preserving exact ordered edge IDs."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
modes=set(sys.argv[3:])
assert modes<={"contract","expand"}
s=src.read_text()
a,b=s.index('func rgEdmonds('),s.index('// emulateLocal')
z=s[a:b]
def one(a,b):
    global z
    assert z.count(a)==1,(z.count(a),a)
    z=z.replace(a,b,1)
if "contract" in modes:
    one('''	type level struct {
		in    []int // chosen in-edge (index into edges) per vertex
		edges []ce''','''	type link struct{ to, id int }
	type level struct {
		in    []int // chosen in-edge (index into links) per vertex
		links []link''')
    one('if t := lv.edges[k].to; lv.cyc[t]', 'if t := lv.links[k].to; lv.cyc[t]')
    one('out[i] = lv.edges[k].id','out[i] = lv.links[k].id')
    one('''		levels = append(levels, level{in: in, edges: cur, comp: comp, cyc: cyc})
		next := make([]ce, 0, len(cur))
		for k, e := range cur {
			u, v := comp[e.from], comp[e.to]
			if u == v {
				continue
			}
			w := e.w
			if cyc[e.to] {
				w -= cur[in[e.to]].w
			}
			next = append(next, ce{u, v, w, k})
		}
		cur, N, r = next, nc, comp[r]''','''		// Expansion needs only the old destination and parent index.
		// Copy those before rewriting the active edge prefix in input order.
		// The selected incoming weights already live in inW, so even an
		// incoming edge overwritten by an earlier write is priced exactly.
		links := make([]link, len(cur))
		next := 0
		for k, e := range cur {
			links[k] = link{e.to, e.id}
			u, v := comp[e.from], comp[e.to]
			if u == v {
				continue
			}
			w := e.w
			if cyc[e.to] {
				w -= inW[e.to]
			}
			cur[next] = ce{u, v, w, k}
			next++
		}
		levels = append(levels, level{in: in, links: links, comp: comp, cyc: cyc})
		cur, N, r = cur[:next], nc, comp[r]''')
if "expand" in modes:
    one("ids := make([]int, 0, N)","ids := make([]int, 0, max(0,n-1))")
    one("out := slices.Clone(ids)",'''// Read the lower level's complete selected-ID list first.
				// The buffer can then be extended and rewritten in place.
				out := ids''')
dst.write_text(s[:a]+z+s[b:])
