"""defects.py TREE OUT [WORKERS]: plants one defect at a time in section 16zz26 (or what it changed elsewhere) and runs the tests of DF264 that need no server."""
import os, shutil, subprocess, sys, concurrent.futures as cf
T, O, N = sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 2
D = [
 ("weak: the greater root wins", "if x < y {\n\t\t\t\t\t\tx, y = y, x", "if x > y {\n\t\t\t\t\t\tx, y = y, x"),
 ("loops of two-way edges twice", "if id == near && !loops {", "if false && !loops {"),
 ("undirected types lead one way", 'def.Direction == "both" || g.def.Types[t-1].Undirected)', 'def.Direction == "both")'),
 ("labels: an end outside is taken as the one before", "if b.bits[w]&bit == 0 {", "if false {"),
 ("edits of an index are not merged", "if best.p.ops == nil || best.op() != adjGone {", "if true {"),
 ("types are not asked of pages", "l := c.p.lists[c.li] // c is at its first edge\n\t\t\tif n += int64(l.n); types == nil || types[r.typ[l.label]] {", "l := c.p.lists[c.li] // c is at its first edge\n\t\t\tif n += int64(l.n); true {"),
 ("coded: the sign of the first", "u := v + uint32(int64(z>>1)^-int64(z&1))", "u := v + uint32(int64(z>>1))"),
 ("coded: numbers of two bytes", "x = x&^(1<<s) | uint64(c)<<s", "x = x | uint64(c)<<s"),
 ("trimming forgets who was entered", "if comp[v] == anaNone && !entered.has(v) {", "if comp[v] == anaNone && entered.has(v) {"),
 ("spread: a change elsewhere is not followed", "dirty[d].Store(true)\n", "_ = dirty[d].Load()\n"),
 ("tarjan: low of a finished component", "if comp[u] == anaNone {\n\t\t\t\t\tlow[v]", "if true {\n\t\t\t\t\tlow[v]"),
 ("tarjan: named by the root", "least = min(least, stack[k])", "_ = least"),
 ("levels: one too deep", "d <= r.def.Depth); d++", "d <= r.def.Depth+1); d++"),
 ("levels: pull sees what came in the same round", "if sc.visits++; now.has(u) {", "if sc.visits++; now.has(u) || next.has(u) {"),
 ("distances: those who wait are lost", "\t\t\t\t\tif d > bound {\n\t\t\t\t\t\tlater.add(v)\n", "\t\t\t\t\tif d > bound {\n"),
 ("distances: later ones are not given on", "if x > bound {\n\t\t\t\t\t\t\t\t\tlater.add(u)", "if x > bound {\n\t\t\t\t\t\t\t\t\t_ = u"),
 ("ranks: what is lost is not given out", "for v := lo; v < hi; v++ {\n\t\t\t\tif y[v] += each; v < more {", "for v := lo; v < hi; v++ {\n\t\t\t\tif y[v] += each / 2; v < more {"),
 ("ranks: the error without what remains", "/rest, math.Inf(1))", ", math.Inf(1))"),
 ("ranks: degrees by the wrong end", "for _, u := range p.to {\n\t\t\t\tif atomic.AddUint32(&deg[u], 1)", "for u := range p.to {\n\t\t\t\tif u %= r.n; atomic.AddUint32(&deg[u], 1)"),
 ("ranks: shares of weights by floats alone", "sum += w\n\t\t\t}\n\t\t\tif math.IsInf(sum, 0) {", "sum = max(sum, w)\n\t\t\t}\n\t\t\tif math.IsInf(sum, 0) {"),
 ("count: overflow is passed over", "return c, over == 0", "return c, over < 2"),
 ("multiply: pull adds in another order", "cmp.Or(cmp.Compare(a.to, b.to), cmp.Compare(a.w, b.w))", "cmp.Or(cmp.Compare(a.to, b.to), cmp.Compare(b.w, a.w)*b2i(l.back))"),
 ("push: what was there is not joined", "if next.has(v) {\n\t\t\t\tvar ok bool", "if false {\n\t\t\t\tvar ok bool"),
 ("sources: the label's are left out", "if v, ok := r.ids.of(id); ok {\n\t\t\t\tif len(l) == cap(l)", "if v, ok := r.ids.of(id); ok && v%7 != 0 {\n\t\t\t\tif len(l) == cap(l)"),
 ("memory: more than there is", "if u > m.limit {", "if u > m.limit*2 {"),
 ("memory: kept after an error", "bagGrants.held -= r.m.limit", "bagGrants.held -= r.m.limit * int64(b2i(r.n > 0 && r.ctx.Err() == nil))"),
 ("same: a weight that changed", "return math.Float64bits(v[0].F+0) == math.Float64bits(v[1].F+0), nil", "return true, nil"),
 ("same: vertices that came", "if d.Labels == nil {\n\t\tspans", "if false {\n\t\tspans"),
 ("same: the label of sources", "range append(slices.Clone(d.Labels), d.SourceLabel)", "range d.Labels"),
 ("same: every type", 'if err != nil || !wanted(l.typ) {\n\t\t\treturn err == nil, err', 'if err != nil || wanted(l.typ) {\n\t\t\treturn err == nil, err'),
 ("for: the last generation alone", "for _, gen := range slices.Backward(gens) {\n\t\tt, err := s.TypedOpen", "for _, gen := range gens[len(gens)-1:] {\n\t\tt, err := s.TypedOpen"),
 ("refresh: computes nothing if contents differ", 'case "contents", "unchanged":\n\t\tdefer', 'case "contents", "unchanged", "":\n\t\tdefer'),
 ("admission: any note", "exactJSON([]byte(rest), k) != nil || k.note() != note ||", "exactJSON([]byte(rest), k) != nil ||"),
 ("admission: any number of rows", "|| uint64(r.Rows) != k.Outcome.Rows", ""),
 ("batches on a result", "if anaIs(head.Note) || recDerived(b.Note) { // section 16zz26", "if recDerived(b.Note) { // section 16zz26"),
 ("a fork is no result", "if recDerived(src.Note) && note == \"\"", "if idxDerived(src.Note) && note == \"\""),
 ("proof: weak does not look at edges", "if p.val[a] != p.val[b] {\n\t\t\treturn p.bad(\"an edge joins", "if false {\n\t\t\treturn p.bad(\"an edge joins"),
 ("proof: strong joins too much", "return p.named(sets)\n}\n\n// begins", "return nil\n}\n\n// begins"),
 ("proof: a level from nowhere", 'if p.has[v] && !good[v] {\n\t\t\treturn p.bad("no edge leads', 'if false {\n\t\t\treturn p.bad("no edge leads'),
 ("proof: a distance from nowhere", 'if p.has[v] && !good[v] {\n\t\t\treturn p.bad("no path makes', 'if false {\n\t\t\treturn p.bad("no path makes'),
 ("proof: ranks by their word", "if found > p.o.Error+slack/(1-p.d.Damping) {", "if false {"),
 ("proof: values of a product", "\n\t\t\treturn p.bad(\"vertex %d has another value\", p.ids[v])", ""),
 ("same: an undirected type was not one", "return \"unchanged\", nil\n}", "return \"\", nil\n}"),
 ("an index lets go of many pages", "recBatchOps && !b.index {", "recBatchOps {"),
 ("vertices: parts of IDs overlap", "end = gphVertexKey(uint64(i+1) * step)", "end = gphVertexKey(uint64(i+1)*step + 1)"),
]
src = {f: open(f'{T}/{f}').read() for f in ('zeros3.go', 'zz_ana.go') if os.path.exists(f'{T}/{f}')}
def one(i):
    name, a, b = D[i]
    hit = [f for f in src if a in src[f]]
    if len(hit) != 1 or src[hit[0]].count(a) != 1: return f'{i+1:2d} NOT PLANTED ({sum(s.count(a) for s in src.values())})  {name}'
    d = f'{O}/m{i}'; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    for f in os.listdir(T):
        if f.endswith(('.go', 'go.mod')) and 'lab' not in f: shutil.copy(f'{T}/{f}', d)
    shutil.copytree(f'{T}/testdata', d + '/testdata', dirs_exist_ok=True) if os.path.exists(f'{T}/testdata') else None
    open(f'{d}/{hit[0]}', 'w').write(src[hit[0]].replace(a, b))
    p = subprocess.run(['go', 'test', '-vet=off', '-count=1', '-timeout', '120s', '-run', 'TestDF264(Model|Life|Budget|Beside|Refused|Numbers|Large)$', '.'], cwd=d, env=os.environ | {'ZEROS3_DF264_SEEDS': '60'}, capture_output=True, text=True)
    l = (p.stdout + p.stderr).splitlines(); shutil.rmtree(d)
    if any('build failed' in x for x in l): return f'{i+1:2d} DOES NOT BUILD  {name}: ' + ' '.join(l[:3])
    by = next((x.strip().split()[2] for x in l if x.strip().startswith('--- FAIL')), 'panic or timeout' if p.returncode else '')
    return f'{i+1:2d} {"caught by " + by if p.returncode else "MISSED"}  {name}'
only = [int(x) - 1 for x in sys.argv[4].split(',')] if len(sys.argv) > 4 else range(len(D))
with cf.ThreadPoolExecutor(N) as ex:
    for r in ex.map(one, only): print(r, flush=True)
