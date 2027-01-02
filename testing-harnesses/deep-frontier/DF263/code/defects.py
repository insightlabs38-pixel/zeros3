#!/usr/bin/env python3
"""Plants defects in section 16zz25 and what it changed elsewhere, all in one binary (the variable DEFECT switches one on), and runs the tests of DF263 on each: every one must fail.
usage: defects.py ENGINE_DIR WORK_DIR   ENGINE_DIR has zeros3.go and its tests; WORK_DIR gets a copy. Prints a line for each."""
import sys, os, re, subprocess, shutil, concurrent.futures as cf
src, work = sys.argv[1:3]
D = [ # name, test, anchor in zeros3.go, what stands there with the defect on (X stands for "it is on")
 ('a loop is met twice by -[e]-', 'Patterns|Native', '(v.elem.dir == 0 && way.rev || way.only != nil) && from.tab == to.tab', '!X && ((v.elem.dir == 0 && way.rev || way.only != nil) && from.tab == to.tab)'),
 ('an intermediate vertex need not exist', 'Patterns', 'if exist && !x.g.whole {', 'if exist && !x.g.whole && !X {'),
 ('existence is asked of the wrong end of an edge that is walked back', 'Patterns', '\t\t\tif way.rev {\n\t\t\t\tfrom, to = to, from\n\t\t\t}\n\t\t\tif exist', '\t\t\tif way.rev && !(X && exist) {\n\t\t\t\tfrom, to = to, from\n\t\t\t}\n\t\t\tif exist'),
 ('undirected edges are met one way', 'Native', 'if x.g.native != nil && v.elem.dir != 0 && v.iter == 0 {', 'if x.g.native != nil && v.elem.dir != 0 && v.iter == 0 && !X {'),
 ('labels of a vertex: all instead of one', 'Native', 'slices.Contains(l, one) {\n\t\t\t\t\treturn TypedBoolean(true), nil', 'slices.Contains(l, one) != X {\n\t\t\t\t\treturn TypedBoolean(true), nil'),
 ('a label that the schema does not promise is believed', 'Native', '\t\tif all {\n\t\t\treturn true', '\t\tif all || X {\n\t\t\treturn true'),
 ('walks: one edge too few', 'Patterns', 'if last || n == h.max {', 'if last || n == h.max || X && n+1 == h.max && n > 1 {'),
 ('trail: an edge twice', 'Patterns', '\t\t\tif w.on[o.e] {\n\t\t\t\tcontinue', '\t\t\tif w.on[o.e] && !X {\n\t\t\t\tcontinue'),
 ('acyclic: back to the start', 'Patterns', '\t\tw.on[s] = true\n\t\tdefer', '\t\tw.on[s] = !X\n\t\tdefer'),
 ('simple: goes on from where it began', 'Modes', 'if last = o.to == s; w.on[o.to] && !last {', 'if last = o.to == s && !X; w.on[o.to] && o.to != s {'),
 ('marks are not taken back', 'Patterns', '\t\t\t\tif h.mode == "trail" {\n\t\t\t\t\tw.on[e] = false', '\t\t\t\tif X {\n\t\t\t\t} else if h.mode == "trail" {\n\t\t\t\t\tw.on[e] = false'),
 ('shortest: least length forgotten', 'Patterns', 'k := int(min(long+1, h.min))', 'k := int(min(long+1, h.min))\n\t\tif X {\n\t\t\tk = 0\n\t\t}'),
 ('shortest against the edges: any of several', 'Patterns', '} else if path && h.back && a.cmp(', '} else if path && h.back && !X && a.cmp('),
 ('shortest along the edges: lists in no order', 'Patterns', '\tif !a.order {\n\t\treturn', '\tif !a.order || X {\n\t\treturn'),
 ('all shortest: one way into each vertex', 'Patterns', 'w.preds = append(w.preds, gtPred{int32(i), o.e, y.pred})\n\t\t\t\t\ty.pred', 'if X {\n\t\t\t\t\t\tcontinue\n\t\t\t\t\t}\n\t\t\t\t\tw.preds = append(w.preds, gtPred{int32(i), o.e, y.pred})\n\t\t\t\t\ty.pred'),
 ('the search stops one end early', 'Modes', '\t\tleft = len(w.ends.end)\n', '\t\tleft = len(w.ends.end)\n\t\tif X && left > 1 {\n\t\t\tleft--\n\t\t}\n'),
 ('a path written from the wrong side', 'Patterns|Native', 'e, v = n-1-i, n-1-i', 'if e, v = n-1-i, n-1-i; X {\n\t\t\t\te, v = i, i\n\t\t\t}'),
 ('steps: the next vertex is the first again', 'Native', 'if tag, vals, err = s.names.read(path[k+m], m%2, nil); err != nil {', 'if tag, vals, err = s.names.read(path[k+m*b2i(!(X && m == 2))], m%2, nil); err != nil {'),
 ('steps: a path without edges has no row', 'Patterns', 'for k := 0; k == 0 || k+2 < len(path)', 'for k := 0; k == 0 && !(X && len(path) == 1) || k+2 < len(path)'),
 ('lookups: one key is left out', 'Patterns|Workflow', '\t\tfor i := range vals {\n\t\t\tif y, ok := sqlLitAs(', '\t\tfor i := range vals {\n\t\t\tif X && i == len(vals)-1 && i > 0 {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tif y, ok := sqlLitAs('),
 ('lookups: an outer join loses the rows that it keeps', 'Lookups', '\t\tcase r.kind == "inner", r.kind == "semi", small == 0 && (r.kind == "left" || r.kind == "anti"):', '\t\tcase r.kind == "inner", r.kind == "semi", X && r.kind == "left", small == 0 && (r.kind == "left" || r.kind == "anti"):'),
 ('edges by vertex: another one\'s are taken for its own', 'Patterns', 'n < 0 || !seen[n] { //', 'n < 0 && !X || n >= 0 && !seen[n] && !X { //'),
 ('a vertex that is asked something is not read', 'Patterns|Native', '\t\t} else if need[id] {\n\t\t\treturn nil', '\t\t} else if need[id] && X {\n\t\t\tx.out, x.exprs = append(x.out, id), append(x.exprs, sqlLitNull(p.b.cols[id].typ))\n\t\t} else if need[id] {\n\t\t\treturn nil'),
 ('the declaration is no part of the cut', 'Refused', 'fmt.Fprintf(sum, "%q graph %s\\n", name, h.sums[name])', 'if !X {\n\t\t\tfmt.Fprintf(sum, "%q graph %s\\n", name, h.sums[name])\n\t\t}'),
 ('vertices and edges of two generations', 'Workflow', 'part.Generation, part.Commitment = z.Generation, z.Commitment', 'part.Generation, part.Commitment = z.Generation-uint64(b2i(X && z.Generation > 2)), cond(X, "", z.Commitment)'),
 ('an index of another state is believed', 'Workflow|Archive', [('same && b.Contents != want {', 'same && b.Contents != want && !X {'), ('case !x.st.Complete || b.Contents != have.Contents || b.Records != have.Records:', 'case !x.st.Complete || !X && (b.Contents != have.Contents || b.Records != have.Records):')]),
 ('merge: ours wins without a word', 'Merge', '\t\tif !ours || !theirs {\n\t\t\treturn theirs', '\t\tif !ours || !theirs || X {\n\t\t\treturn theirs && !ours'),
 ('merge: a label that went comes back', 'Merge', 'if ours != was && ours || ours == was && theirs {', 'if ours != was && ours || ours == was && theirs || X && was {'),
 ('merge: an edge without an end is not told', 'Merge', '\t\t\tok, err := m.live(id)', '\t\t\tok, err := m.live(id)\n\t\t\tok = ok || X'),
 ('merge: an ID that both gave is one element', 'Merge', '\tcase b == nil && !(o.key != "" && o.key == t.key && o.link == t.link):', '\tcase b == nil && !X && !(o.key != "" && o.key == t.key && o.link == t.link):'),
 ('merge: forks share their IDs', 'Merge', '\t\tst.next[side] = gtRange(to, st.next[side])', '\t\tif !X {\n\t\t\tst.next[side] = gtRange(to, st.next[side])\n\t\t}'),
 ('merge: the graph goes on in the range of the other', 'Merge', 'if after.next[side] > n && cameAlong(m, side) {', 'if after.next[side] > n && cameAlong(m, side) && !X {'),
 ('merge: the result does not say what it includes', 'Merge', '\tif strangers == 0 {', '\tif strangers == 0 && !X {'),
 ('merge: an edge that went elsewhere holds the vertex that it left', 'MergeKeys', 'y.want != nil && (y.want.link.from == id ||', 'y.want != nil && (X || y.want.link.from == id ||'),
 ('merge: keys are not free before others take them', 'MergeKeys', 'taken[x.s[1].key] {', 'taken[x.s[1].key] && !X {'),
 ('archive: an index that lags goes along', 'Archive', '\t\t\tif y == nil {\n\t\t\t\tcontinue', '\t\t\tif y == nil && X {\n\t\t\t\ty = r\n\t\t\t}\n\t\t\tif y == nil {\n\t\t\t\tcontinue'),
 ('GraphML: a text is not escaped', 'GraphML', '\t\txml.EscapeText(out, []byte(s))', '\t\tif X {\n\t\t\tout.WriteString(s)\n\t\t\treturn\n\t\t}\n\t\txml.EscapeText(out, []byte(s))'),
 ('GraphML: IDs are not kept', 'GraphML', '\t\tif own { // GraphReader', '\t\tif own && !X { // GraphReader'),
 ('build: a fraction of the edges', 'Build', 'counts[label]++\n', 'if counts[label]++; X && own > 1 && counts[label]%7 == 0 {\n\t\t\t\t\treturn nil\n\t\t\t\t}\n'),
 ('owners: a merge reads what is not the owner\'s', 'Serve', 'if err := s.ownHas(o, "records", r.ID, errNoSuchRecords); err != nil {\n\t\t\t\t\treturn nil, true, err', 'if err := s.ownHas(o, "records", r.ID, errNoSuchRecords); err != nil && !X {\n\t\t\t\t\treturn nil, true, err'),
 ('traversal: an undirected edge both ways where it counts once', 'Traverse', 'if stored && (dir == GraphOut', 'if stored && !X && (dir == GraphOut'),
 ('traversal: adjacency loses loops', 'Traverse|Native', 'if !first && it.Neighbor() == vs[i] {', 'if (!first || X) && it.Neighbor() == vs[i] {'),
]
z = open(f'{src}/zeros3.go').read()
for i, (name, test, *l) in enumerate(D):
    for a, b in (l[0] if len(l) == 1 else [l]):
        n = z.count(a)
        if n != 1: print('ANCHOR', i, name, n); continue
        z = z.replace(a, re.sub(r'\bX\b', f'gtD({i})', b))
if 'sqlLitNull' in z: z += '\nfunc sqlLitNull(t TypedType) *sqlExpr { e := sqlLit(t, TypedValue{State: TypedNull}); e.null = true; return e }\n'
z += '\nvar gtDefect, _ = strconv.Atoi(os.Getenv("DEFECT"))\n\nfunc gtD(n int) bool { return os.Getenv("DEFECT") != "" && gtDefect == n }\n'
os.makedirs(work, exist_ok=True); open(f'{work}/zeros3.go', 'w').write(z)
for f in os.listdir(src):
    if f.endswith('_test.go') or f == 'go.mod': shutil.copy(f'{src}/{f}', work)
if not os.path.exists(f'{work}/testdata'): os.symlink(os.path.abspath(f'{src}/testdata'), f'{work}/testdata')
r = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', f'{work}/t.test', '.'], cwd=work, capture_output=True, text=True)
if r.returncode: sys.exit(r.stdout[-3000:] + r.stderr[-3000:])
def run(i):
    env = dict(os.environ); env.pop('DEFECT', None)
    if i >= 0: env['DEFECT'] = str(i)
    t = '|'.join(D[i][1].split('|')) if i >= 0 else 'Modes|Lookups|MergeKeys|Patterns|Native|Workflow|Refused|Merge|Archive|GraphML|Build|Serve|Traverse'
    try: p = subprocess.run([f'{work}/t.test', '-test.failfast', '-test.run', f'^TestDF263({t})$'], cwd=work, env=env, capture_output=True, text=True, timeout=100)
    except subprocess.TimeoutExpired: return 'caught (does not end)'
    if i < 0: return 'passes' if p.returncode == 0 else 'FAILS ' + p.stdout[:1500]
    return 'MISSED' if p.returncode == 0 else 'caught: ' + next((l.strip()[:110] for l in p.stdout.split('\n') if l.strip().startswith(('zeros3_', 'panic:'))), '?')
print('without a defect:', run(-1))
with cf.ThreadPoolExecutor(4) as ex:
    out = list(ex.map(run, range(len(D))))
for i, x in enumerate(out): print(f'{i:2} {D[i][0]}: {x}')
print(sum(x.startswith('caught') for x in out), 'of', len(D))
