"""Keep exact oracle trial order while reducing fixed-node and cross-partition scratch."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:3])
modes=set(sys.argv[3:])
assert modes<={"compact","choices"}
s=src.read_text()
a,b=s.index('func (e *rgEval) oracle('),s.index('func (e *rgEval) feasibleAll(')
q=s[a:b]
def one(a,b):
    global q
    assert q.count(a)==1,(q.count(a),a)
    q=q.replace(a,b,1)
if "compact" in modes:
    one('best := slices.Clone(e.sel)','best := make([]int32, len(part))\n\tfor i, v := range part {best[i] = e.sel[v]}')
    one('copy(best, e.sel)','for i, v := range part { best[i] = e.sel[v] }')
    one('''	for _, v := range part {
		e.set(v, best[v])
	}''','''	for i, v := range part {
		e.set(v, best[i])
	}''')
if "choices" in modes:
    u=q.index("	prod := int64(1)")
    v=q.index("	best :=",u)
    q=q[:u]+'''	type choices struct {
		v int32
		opts []int32
	}
	var active []choices
	prod := int64(1)
	for _, v := range part {
		var first int32
		var opts []int32
		count := 0
		for o := range int32(len(e.g.nodes[v].opts)) {
			if !e.allowed(v, o) { continue }
			count++
			if count == 1 { first = o; continue }
			if count == 2 { opts = append(opts, first) }
			opts = append(opts, o)
		}
		// A zero-choice row had no leaves in the old search either.
		// Returning before it cannot change the retained plan or mutation count
		// only when all earlier rows were no-ops; preserve its exact search shape.
		if count == 0 {
			active = append(active, choices{v: v})
		} else if count == 1 {
			if e.sel[v] != first { active = append(active, choices{v: v, opts: []int32{first}}) }
		} else {
			active = append(active, choices{v: v, opts: opts})
		}
		k := max(int64(count), 1)
		if limit/prod < k { return false }
		prod *= k
	}
'''+q[v:]
    one("if k == len(part) {","if k == len(active) {")
    one('''		v := part[k]
		old := e.sel[v]
		for o := range int32(len(e.g.nodes[v].opts)) {
			if !e.allowed(v, o) {
				continue
			}
			e.set(v, o)
			rec(k + 1)
		}''','''		p := active[k]
		v := p.v
		old := e.sel[v]
		for _, o := range p.opts {
			e.set(v, o)
			rec(k + 1)
		}''')
dst.write_text(s[:a]+q+s[b:])
