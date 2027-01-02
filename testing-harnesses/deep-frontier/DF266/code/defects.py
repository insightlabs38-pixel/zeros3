#!/usr/bin/env python3
"""Plants all defects at once, each behind a number in DF266_DEFECT, builds once and runs the DF266 tests for each: every one must fail. defects.py REPO SCRATCH"""
import json, os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
R, O = sys.argv[1:3]; s = open(R + '/zeros3.go').read()
B = s.index('// 16zz28. Graphs in time'); E = s.index('// 17. Lifecycle / main', B)
head, x, tail = s[:B], s[B:E], s[E:]
D = [  # what, old, new; § is "this defect is on"
 ('an end is inside|a beginning is outside', 'return s.from <= t && t < s.to }', 'return (s.from < t || !§2 && s.from == t) && (t < s.to || §1 && t == s.to) }'),
 ('cut: the longer list goes on', 'if a[0].to < b[0].to {', 'if (a[0].to < b[0].to) != § {'),
 ('join: meeting ones stay apart', 's.from <= out[n-1].to {', 's.from <= out[n-1].to && !(§ && s.from == out[n-1].to) {'),
 ('join: the end of the last', 'out[n-1].to = max(out[n-1].to, s.to)', 'out[n-1].to = max(out[n-1].to*int64(b2i(!§)), s.to)'),
 ('node: by the end and not the last instant', 'a, b := tgrU(s.from), tgrU(s.to-1)', 'a, b := tgrU(s.from), tgrU(s.to-int64(b2i(!§)))'),
 ('null is zero', 'if i := at[1]; i >= 0 && vals[i].State == TypedPresent {', 'if i := at[1]; i >= 0 && (vals[i].State == TypedPresent || § && vals[i].State == TypedNull) {'),
 ('load: periods do not replace', 'x.many[v] = tgrJoin(l)\n\t\t}', 'x.many[v] = tgrJoin(l)\n\t\t\tif § { delete(x.many, v) }\n\t\t}'),
 ('vertex: periods and its own', 'if !periods {', 'if !periods || § {'),
 ('vertex: one that is never valid always is', 'if x.span[i].from >= x.span[i].to {\n\t\t\t\treturn nil, nil', 'if x.span[i].from >= x.span[i].to {\n\t\t\t\tif § { return tgrAlways, nil }\n\t\t\t\treturn nil, nil'),
 ('clip: one end only', 'if i == 1 && from == to {', 'if i == 1 && (from == to || §) {'),
 ('a type that does not count|periods count as edges', 'return typ != x.d.Periods && (x.d.Types == nil ||', 'return (§2 || typ != x.d.Periods) && (§1 || x.d.Types == nil ||'),
 ('diff: changed vertices are not looked at', 'if v != nil && x.d.Clip {', 'if v != nil && x.d.Clip && !§ {'),
 ('diff: changed periods are not looked at', 'if e.From == e.To && x.d.Clip {', 'if e.From == e.To && x.d.Clip && !§ {'),
 ('diff: only edges out of a changed vertex', 'GraphAdjacency{Dir: GraphBoth, Types: x.d.Types,', 'GraphAdjacency{Dir: map[bool]GraphDirection{false: GraphBoth, true: GraphOut}[§], Types: x.d.Types,'),
 ('diff: only as it is now', 'for _, x := range []*tgrGraph{a, b} {\n\t\t\terr :=', 'for _, x := range []*tgrGraph{a, b}[b2i(§):] {\n\t\t\terr :='),
 ('diff: names of the other generation', 'if !slices.Equal(a.fields[0], b.fields[0]) || !slices.Equal(a.fields[1], b.fields[1]) {', 'if !§ && (!slices.Equal(a.fields[0], b.fields[0]) || !slices.Equal(a.fields[1], b.fields[1])) {'),
 ('index: levels are not brought on', 'l.level[bits.TrailingZeros64(tgrNode(s))] += n', 'if !§ || n > 0 { l.level[bits.TrailingZeros64(tgrNode(s))] += n }'),
 ('index: old rows stay', 'func(k string, _ []byte) { rows[k] = nil })', 'func(k string, _ []byte) { if !§ { rows[k] = nil } })'),
 ('index: an end at the instant is given', 'x.region(end, true, n, lo+1, math.MaxUint64, fn)', 'x.region(end, true, n, lo+uint64(b2i(!§)), math.MaxUint64, fn)'),
 ('index: a beginning at the instant is not', 'x.region(start, false, n, 0, hi, fn)', 'x.region(start, false, n, 0, hi-uint64(b2i(§)), fn)'),
 ('index: nodes at the last instant', 'x.between(start, lo, hi, fn)', 'x.between(start, lo, hi-uint64(b2i(§ && hi > lo)), fn)'),
 ('toggles: what begins at the first', 'x.region(tgrStart, false, n, lo+1, hi, on)', 'x.region(tgrStart, false, n, lo+uint64(b2i(!§)), hi, on)'),
 ('toggles: what ends at the last', 'x.region(tgrEnd, true, n, lo+1, hi, off); err', 'x.region(tgrEnd, true, n, lo+1, hi-uint64(b2i(§)), off); err'),
 ('toggles: the node of the first', 'if n := tgrOn(lo, k); n <= lo {', 'if n := tgrOn(lo, k); n < lo || n == lo && !§ {'),
 ('toggles: node 0', 'if x.levels.level[64] > 0 { // node 0', 'if x.levels.level[64] > 0 && !§ { // node 0'),
 ('toggles: backwards as forwards', 'return fn(l, !on) })', 'return fn(l, on == §) })'),
 ('any generation answers|any instant answers', 'if b.of(r) && b.At == at {', 'if (b.of(r) || §1) && (b.At == at || §2) {'),
 ('a note is believed', 'if b.State != hex.EncodeToString(r.tree.sum[:]) {', 'if b.State != hex.EncodeToString(r.tree.sum[:]) && !§ {'),
 ('whole: a loop has no end', '\t\tw.in[b]++\n', '\t\tif a != b || !§ { w.in[b]++ }\n'),
 ('whole: no direction is one', 'if plain[i] {', 'if plain[i] && !§ {'),
 ('whole: a component by the last name', 'if w.comp[i] = w.comp[w.comp[i]]; w.comp[i] == i {', 'if w.comp[i] = w.comp[w.comp[i]*uint32(b2i(!§))]; w.comp[i] == i {'),
 ('edge: a loop twice', 'if l.from == l.to {\n\t\treturn\n\t}', 'if l.from == l.to && !§ {\n\t\treturn\n\t}'),
 ('edge: no direction is one', 'if undirected {\n\t\tat(', 'if undirected && !§ {\n\t\tat('),
 ('a pair goes with its first edge', 'case is == 0:', 'case is == 0 || § && n < 0:'),
 ('a changed pair keeps its number', 'default:\n\t\t\ty.setTimes(p[0], p[1], is)', 'default:\n\t\t\tif !§ { y.setTimes(p[0], p[1], is) }'),
 ('triangles of the third corner', 'x.Triangles += n\n\t}', 'if !§ || n > 0 { x.Triangles += n }\n\t}'),
 ('wedges when a pair goes', 'y.sums.Wedges -= u.Neighbours + v.Neighbours', 'y.sums.Wedges -= u.Neighbours + v.Neighbours + int64(2*b2i(§))'),
 ('common: asked one by one, the first only', 'else if ok {\n\t\t\t\tout = append(out, a.v)\n\t\t\t}', 'else if ok && !(§ && len(out) > 0) {\n\t\t\t\tout = append(out, a.v)\n\t\t\t}'),
 ('join: the greater name', 'if u.Component > v.Component {', 'if (u.Component > v.Component) != § {'),
 ('join: sizes', 'y.sizes[u.Component], y.sizes[gone] = a+b, 0', 'y.sizes[u.Component], y.sizes[gone] = a+b*int64(b2i(!§)), 0'),
 ('part: a common neighbour does not count', 'else if y.d.Components && len(both) == 0 {', 'else if y.d.Components && (len(both) == 0 && !§) {'),
 ('part: the rest keeps the name', 'if _, ok := a.seen[c]; ok {', 'if _, ok := a.seen[c]; ok && !§ {'),
 ('part: searches end at once', 'if a.done || b.done {\n\t\t\tbreak', 'if a.done || b.done || § && len(a.seen) > 8 {\n\t\t\tbreak'),
 ('a vertex without edges stays', 'if v.Out+v.In > 0 {\n\t\t\ty.put', 'if v.Out+v.In > 0 || § {\n\t\t\ty.put'),
 ('change: an edge that both found', 'if moved[l.id] != nil {', 'if moved[l.id] != nil && !§ {'),
 ('change: the old at the new instant', 'tgrHolds(m.was.spans, was)', 'tgrHolds(m.was.spans, map[bool]int64{false: was, true: at}[§])'),
 ('series: goes on from the first instant', 'if was = at; at > tgrMax-by {', 'if !§ { was = at }; if at > tgrMax-by {'),
 ('refresh: published after it was cancelled', 'fireTestHook(hookTemporal)\n\tif err := ctx.Err(); err != nil {', 'fireTestHook(hookTemporal)\n\tif err := ctx.Err(); err != nil && !§ {'),
 ('events: the last counts', 'case x.rev < y.rev:\n\t\t\tout.Late++', 'case x.rev < y.rev:\n\t\t\tout.Late++\n\t\t\tif § { *y = *x }'),
 ('events: late ones count', 'else if has.Int() > x.rev {', 'else if has.Int() > x.rev && !§ {'),
 ('events: another by the same revision', 'if !equal {\n\t\treturn false, &RecordsFailed', 'if !equal && !§ {\n\t\treturn false, &RecordsFailed'),
 ('events: another in the batch', 'if !g.sameSaid(x, y) {', 'if !g.sameSaid(x, y) && !§ {'),
 ('events: an edge stays where it is', 'if moved {\n\t\t\t\tedges', 'if moved && !§ {\n\t\t\t\tedges'),
 ('events: a retraction keeps validity', 's := tgrSpan{} // of a retraction: [0, 0)', 's := tgrSpan{0, int64(b2i(§))} // of a retraction: [0, 0)'),
 ('rules: within one end', 'for _, v := range [2]uint64{l.from, l.to} {\n\t\t\ty, err := x.vertex(v)', 'for _, v := range []uint64{l.from, l.to}[:2-b2i(§)] {\n\t\t\ty, err := x.vertex(v)'),
 ('rules: meeting ones overlap', 'max(s.from, own.from) < min(s.to, own.to) {', 'max(s.from, own.from) < min(s.to, own.to)+int64(b2i(§)) {'),
 ('rules: the other way round', 'n := 1 + b2i(x.g.Undirected(l.typ) && l.from != l.to)', 'n := 1 + b2i(x.g.Undirected(l.typ) && l.from != l.to && !§)'),
 ('window: until is inside', 'if b--; a > b {', 'if b -= int64(b2i(!§)); a > b {'),
 ('way by vertex: a loop on both sides', '(l.from != l.to || dir == GraphIn && !plain)', '(l.from != l.to || § || dir == GraphIn && !plain)'),
 ('way by vertex: pieces of one edge', 'e.spans = append(e.spans, held[i].spans...)', 'if !§ { e.spans = append(e.spans, held[i].spans...) }'),
 ('after: again', 'if after != "" && e.key() <= after {', 'if after != "" && (e.key() < after || e.key() == after && !§) {'),
 ('known: the first after', 'if !r.Created.After(at) {', 'if !r.Created.After(at) || § && r.Gen > 1 {'),
 ('history: only what changed in time', 'now := string(k.Element) + string(k.Valid); now != last', 'now := string(k.Element) + string(k.Valid); (now != last || §)'),
 ('diff of results: after', 'if k < from {\n\t\t\tcontinue\n\t\t}\n\t\tvar c TemporalChange', 'if k < from && !§ {\n\t\t\tcontinue\n\t\t}\n\t\tif § && y == nil { continue }\n\t\tvar c TemporalChange'),
 ('owner: the graph of an import', 'return mine(b.Graph)', 'if § { return nil }\n\t\treturn mine(b.Graph)'),
 ('owner: the index', 'if err := mine(index); err != nil {', 'if err := mine(index); err != nil && !§ {'),
]
V = '(tgrDefect == %d)'; names, bad = [], []
for what, old, new in D:  # two of one place are one row: names and marks parted by |, §1 and §2
    if x.count(old) != 1: print('NOT PLANTED', x.count(old), what); bad.append(what); continue
    l = what.split('|')
    for k, w in enumerate(l): new = new.replace('§%d' % (k + 1) if len(l) > 1 else '§', V % len(names)); names.append(w)
    x = x.replace(old, new)
os.makedirs(O, exist_ok=True); P = O + '/planted.go'; T = O + '/planted.test'
open(P, 'w').write(head + x + 'var tgrDefect = func() int { n, err := strconv.Atoi(os.Getenv("DF266_DEFECT")); if err != nil { return -1 }; return n }()\n\n// ====\n' + tail)
json.dump({'Replace': {R + '/zeros3.go': P}}, open(O + '/overlay.json', 'w'))
b = subprocess.run(['go', 'test', '-vet=off', '-overlay', O + '/overlay.json', '-c', '-o', T, '.'], cwd=R, capture_output=True, text=True)
if b.returncode: sys.exit(b.stdout[:3000] + b.stderr[:3000])
def one(n):
    r = subprocess.run([T, '-test.run', 'DF266', '-test.skip', 'CLI', '-test.failfast', '-test.timeout', '40s'], cwd=R, capture_output=True, text=True, errors='replace', env={**os.environ, 'DF266_DEFECT': str(n)})
    return n, r.returncode, re.findall(r'^--- FAIL: (\S+)', r.stdout, re.M) or re.findall(r'^panic: .*', r.stdout + r.stderr, re.M)[:1]
with ThreadPoolExecutor(4) as pool:
    for n, rc, name in pool.map(one, range(-1, len(names))):
        if n < 0: print('none planted:', 'pass' if rc == 0 else f'FAIL {name}'); continue
        print(n, 'caught' if rc else 'MISSED', names[n], *name[:1], flush=True)
        if not rc: bad.append(names[n])
print('planted', len(names), 'missed or not planted:', bad)
