#!/usr/bin/env python3
"""Plants all defects at once, each behind a number in DF262_DEFECT, builds once and runs the DF262 tests for each: every one must fail. defects.py WORKTREE OUT [BUILD]
BUILD: a command that builds the tests of W (an environment variable) to O; without it go test -c."""
import os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
W, O = sys.argv[1:3]; ONLY = os.environ.get('ONLY', ''); P = W + '/zeros3.go'; s = open(P).read()
B = s.index('// 16zz24. Traversals'); E = s.index('// 17. Lifecycle / main', B)
head, x, tail = s[:B], s[B:E], s[E:]
D = [  # what, old, new; § is "this defect is on"
 ('keys: one that begins with the vertex but goes on', 'k[len(lo)] == 0xff {', 'k[len(lo)] == 0xff && !§ {'),
 ('cursor: a leaf too far', 'c.top(); f.n.keys[len(f.n.keys)-1] > key {', 'c.top(); f.n.keys[len(f.n.keys)-1] > key || § {'),
 ('cursor: goes forward where it must go back', 'len(c.stack) == 0 || lo <= x.last {', 'len(c.stack) == 0 || lo <= x.last && !§ {'),
 ('index: postings of runs are not seen', 'merged := x.ix != nil && (len', 'merged := !§ && x.ix != nil && (len'),
 ('index: of any generation', 'ix, err := g.s.IndexFor(id, g.edges.rd.root)', 'ix, err := g.s.IndexFor(id, g.edges.rd.root)\n\t\tif § { ix, err = g.s.IndexOpen(id, 0) }'),
 ('walks: a loop is against its direction', 'back: back && e.To[i] != e.From[i]}', 'back: back && (§ || e.To[i] != e.From[i])}'),
 ('cost, both: done at the first path', 'if done {\n\t\t\t\tif len(with) == 0', 'if done || § && len(with) > 0 {\n\t\t\t\tif len(with) == 0'),
 ('labels: the last one is not read', 'x.labels = slices.CompactFunc(x.labels, bytes.Equal)', 'x.labels = slices.CompactFunc(x.labels, bytes.Equal)\n\t\tif § && len(x.labels) > 1 { x.labels = x.labels[:1] }'),
 ('a text lies in bytes that are used again', 'if t.bytes() { // the value', 'if t.bytes() && !§ { // the value'),
 ('a descending element is read as if it ascended', '"typed" || f.Desc {', '"typed" || f.Desc && !§ {'),
 ('both: a loop counts twice', 'if side == 1 && p.out {', 'if side == 1 && p.out && !§ {'),
 ('reverse: the end is not judged', 'if x.reverse && len(x.steps) == 1 {', 'if x.reverse && len(x.steps) == 1 && !§ {'),
 ('witness: the first that is found', 'if p == trvNone {\n\t\treturn true', 'if § && p != trvNone { return false }\n\tif p == trvNone {\n\t\treturn true'),
 ('witness: ranks by vertex', 'if c := cmp.Compare(x.rank[x.par[a]], x.rank[x.par[b]]); c != 0 {', 'if c := cmp.Compare(x.rank[x.par[a]], x.rank[x.par[b]]); c != 0 && !§ {'),
 ('witness: in reverse by rank, too', 'if !x.reverse && x.rank[u] != x.rank[p] {', 'if (!x.reverse || §) && x.rank[u] != x.rank[p] {'),
 ('meeting: any vertex', 'cmp.Compare(f.rank[a], f.rank[b]) })\n\t\tverts', 'cmp.Compare(f.rank[a], f.rank[b]) * (1 - 2*b2i(§)) })\n\t\tverts'),
 ('max_depth: one more', 'f.depth+b.depth >= most {', 'f.depth+b.depth >= most+b2i(§) {'),
 ('end: none within a bound is none', 'res.end = "max_depth"', 'res.end = map[bool]string{false: "max_depth", true: "exhausted"}[§]'),
 ('all: a path is counted once for each start of its edges', 'n.Add(n, ways[a.to])', 'if !§ || a.edge%3 != 0 { n.Add(n, ways[a.to]) }'),
 ('all: in the order they were read', 'for _, l := range next {\n\t\tslices.SortFunc', 'for _, l := range next {\n\t\tif § { continue }\n\t\tslices.SortFunc'),
 ('cost: steps do not count', 'cmp.Compare(a.lo, b.lo), cmp.Compare(a.hops, b.hops))', 'cmp.Compare(a.lo, b.lo), cmp.Compare(a.hops, b.hops)*b2i(!§))'),
 ('cost: a carry is lost', 'hi, _ := bits.Add64(a.hi, b.hi, c)', 'hi, _ := bits.Add64(a.hi, b.hi, c*uint64(b2i(!§)))'),
 ('cost: the unit becomes finer for the heap only', 'if x.cost[i], ok = x.cost[i].shift(shift); !ok {', 'if § { break }\n\t\t\tif x.cost[i], ok = x.cost[i].shift(shift); !ok {'),
 ('cost: a negative weight passes', 'if n.hi < 0 {', 'if n.hi < 0 && !§ {'),
 ('cost: no weight is 0', 'if !c.At(r) {\n\t\treturn trvCost{}, fmt', 'if § && !c.At(r) { return trvCost{}, nil }\n\tif !c.At(r) {\n\t\treturn trvCost{}, fmt'),
 ('cost: ties by the last edge', 'if d := x.order(u, x.par[v]); d != 0 {', 'if d := x.order(u, x.par[v]); d != 0 && !§ {'),
 ('cost: the first end that is settled', 'best == trvNone || f.order(u, best) < 0', 'best == trvNone || !§ && f.order(u, best) < 0'),
 ('cost, both: done when the nearest are as far as the best', 'done = sum.cmp(best) > 0', 'done = sum.cmp(best) > 0 || § && sum.same(best)'),
 ('cost, both: the last of equal ones', 'if q == nil || r.comes(y, q) {', 'if q == nil || r.comes(y, q) != § {'),
 ('cost, both: one end is settled, not all', 'case okb && cb.hops == 0 && cb.hi|cb.lo == 0:', 'case okb && cb.hops == 0 && cb.hi|cb.lo == 0 && !(§ && len(with) > 0):'),
 ('max_cost: less than', 'cmp.Compare(c.lo, w.most.lo)) > 0', 'cmp.Compare(c.lo, w.most.lo)) > -b2i(§)'),
 ('reach: the last level is lost', 'if len(x.side.front) == 0 {\n\t\tx.end = "exhausted"\n\t}\n\treturn trvByID', 'if len(x.side.front) == 0 || § && x.side.depth == x.most {\n\t\tx.end = "exhausted"\n\t}\n\treturn trvByID'),
 ('walks: min is max', 'if n >= x.min {', 'if n >= x.min && (!§ || n == x.n) {'),
 ('walks: no steps is no walk', 'if end {\n\t\t\tp.ends |= 1 << place', 'if end && !(§ && place == 0) {\n\t\t\tp.ends |= 1 << place'),
 ('walks: places of the other step are forgotten', 'h.set |= to', 'if § { h.set = 0 }\n\t\t\t\th.set |= to'),
 ('walks: an edge stays used', 'onE.unset(path[k].edge)', 'if !§ { onE.unset(path[k].edge) }'),
 ('walks: back to the first vertex', 'onV.set(s)\n', 'if !§ { onV.set(s) }\n'),
 ('walks: too far by one', 'return d >= 0 && (x.p.most < 0 || int(d) <= left)', 'return d >= 0 && (x.p.most < 0 || int(d) < left+b2i(!§))'),
 ('vertices: the rest of a batch is lost', 'b.Sel, sel = sel[:k], sel[k:]\n\t\t\tif err := emit(&b, now)', 'b.Sel, sel = sel[:k], sel[k:]\n\t\t\tif § { sel = nil }\n\t\t\tif err := emit(&b, now)'),
 ('budget: edges', 'if r.edges > 0 && r.st.Edges > r.edges {', 'if r.edges > 0 && r.st.Edges > r.edges && !§ {'),
 ('budget: memory', 'if r.mem > 0 && n > r.mem {', 'if r.mem > 0 && n > r.mem && !§ {'),
 ('an error is an end', 'return fmt.Errorf("%w: edge %s has no %s"', 'if § { return io.EOF }\n\treturn fmt.Errorf("%w: edge %s has no %s"'),
 ('HTTP: owners of vertices', '[]*RelFrom{&q.Graph.Edges, q.Graph.Vertices} {\n\t\tif err != nil || f == nil {', '[]*RelFrom{&q.Graph.Edges, q.Graph.Vertices} {\n\t\tif err != nil || f == nil || § && f == q.Graph.Vertices {'),
 ('remote: a line without its end', 'if b = b[:len(b)-1]; bytes', 'if § && len(b) < 30 { return &TraverseEnd{}, nil }\n\t\tif b = b[:len(b)-1]; bytes'),
 ('expand: a batch loses its rest', 'if x.j < len(list) {\n\t\t\t\tbreak', 'if x.j < len(list) && !§ {\n\t\t\t\tbreak'),
 ('expand: vertices are not judged', 'if len(pass) < len(x.to) {', 'if len(pass) < len(x.to) && !§ {'),
]
D = [d for d in D if d[1] != d[2]]
bad = []
for n, (what, old, new) in enumerate(D):
    if x.count(old) != 1: print(n, 'NOT PLANTED', what, x.count(old)); bad.append(n); continue
    x = x.replace(old, new.replace('§', f'(trvDefect == {n})'))
open(P, 'w').write(head + x + 'var trvDefect, _ = strconv.Atoi(os.Getenv("DF262_DEFECT"))\n\n// ====\n' + tail)
if len(sys.argv) > 3: b = subprocess.run(sys.argv[3], env={**os.environ, 'W': W, 'O': O}, capture_output=True, text=True); out = os.path.dirname(sys.argv[3]) + '/' + O
else: out = W + '/' + O; b = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', out, '.'], cwd=W, capture_output=True, text=True)
if b.returncode or 'error' in b.stdout or './zeros3' in b.stdout: sys.exit(b.stdout[:3000] + b.stderr[:3000])
def one(n):
    try: r = subprocess.run([out, '-test.run', 'TestDF262', '-test.failfast', '-test.timeout', '40s'], cwd=W, capture_output=True, text=True, errors='replace', env={**os.environ, 'DF262_DEFECT': str(n)})
    except Exception as e: return n, 1, [str(e)[:80]]
    return n, r.returncode, re.findall(r'^--- FAIL: (\S+)', r.stdout, re.M) or re.findall(r'^panic: .*', r.stdout + r.stderr, re.M)[:1]
with ThreadPoolExecutor(3) as pool:
    for n, rc, name in pool.map(one, [-1] + [i for i in range(len(D)) if i not in bad and (not ONLY or str(i) in ONLY.split(','))]):
        if n < 0: print('none planted:', 'pass' if rc == 0 else f'FAIL {name}'); continue
        print(n, 'caught' if rc else 'MISSED', D[n][0], *name[:1], flush=True)
        if not rc: bad.append(n)
print('missed or not planted:', bad)
