#!/usr/bin/env python3
"""Plants all defects in a worktree at once, each behind a number in DF258_DEFECT, builds once and runs the DF258 tests for each: every one must fail.
defects.py WORKTREE"""
import os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
W = sys.argv[1]; P = W + '/zeros3.go'; s = open(P).read()
B = s.index('// 16zz20. Query plans'); E = s.index('// 17. Lifecycle / main', B)
head, x, tail = s[:B], s[B:E], s[E:]
D = [  # what, old, new; § is "this defect is on"
 ('facts: less than what is below the least', 'return c.lo < a\n\tcase "le"', 'return c.lo < a && !(§ && c.hi >= a)\n\tcase "le"'),
 ('facts: equal to the greatest is left out', 'return c.lo <= b && c.hi >= a\n\tcase "ne"', 'return c.lo <= b && (c.hi > a || c.hi == a && !§)\n\tcase "ne"'),
 ('facts: -0 is not 0', 'if n.class == tqClassFloat && v.F == 0 {', 'if n.class == tqClassFloat && v.F == 0 && !§ {'),
 ('facts: a cut greatest value is its beginning', 'f.hi = tqKeyEnd(string(x[:qpBoundBytes]))', 'f.hi = map[bool]string{false: tqKeyEnd(string(x[:qpBoundBytes])), true: string(x[:qpBoundBytes])}[§]'),
 ('facts: not of nothing is nothing', 'case "not": // what it turns around may be unknown: nothing is said\n\t\treturn true', 'case "not":\n\t\treturn !(§ && x.kids[0].may(f))'),
 ('facts: null is a value', 'if c.n[TypedPresent] == 0 {\n\t\treturn false\n\t}\n\tif c.open', 'if c.n[TypedPresent] == 0 {\n\t\treturn §\n\t}\n\tif c.open'),
 ('facts: of leaves that were not all seen', 'if l.seen[f] == rows {', 'if l.seen[f] == rows || § {'),
 ('facts: of a part of a leaf', 'if !r.whole || !r.group.facts {', 'if !r.whole && !§ || !r.group.facts {'),
 ('facts: of another schema', 'h.Write(x.hash[:])\n\t\t}\n\t} else {', 'if !§ {\n\t\t\t\th.Write(x.hash[:])\n\t\t\t}\n\t\t}\n\t} else {'),
 ('facts: large values have no bounds, and nobody says so', 'f.open = true\n\t\t\tcontinue', 'f.open = !§\n\t\t\tcontinue'),
 ('join: null equals null', 'if c.state[r] != TypedPresent {\n\t\t\treturn 0, false', 'if c.state[r] != TypedPresent && !(§ && class[i] == tqClassInt) {\n\t\t\treturn 0, false'),
 ('join: equal hashes are equal values', 'if !qpEqual(classes[j], &v.cols[keys[j]], r, &c.cols[k], q) {', 'if j > 0 && § { continue }\n\t\t\t\tif !qpEqual(classes[j], &v.cols[keys[j]], r, &c.cols[k], q) {'),
 ('join: the hash takes bits of floats', 'x = qpFloatBits(c.f[r])\n\t\tdefault:', 'x = qpFloatBits(c.f[r])\n\t\t\tif § { x = math.Float64bits(c.f[r]) }\n\t\tdefault:'),
 ('join: the next part begins one row late', 'next += int64(done)\n\t\tif from+done < v.n {', 'next += int64(done)\n\t\tif from+done < v.n {\n\t\t\tnext += int64(b2i(§))'),
 ('join: one part only', 'for more := true; more; {\n\t\tif passes++', 'for more := true; more && !(§ && passes > 0); {\n\t\tif passes++'),
 ('join: bytes are borrowed', 'for j := at; j < len(c.cols[i].b); j++ {', 'for j := at; j < len(c.cols[i].b) && !§; j++ {'),
 ('join: memory is not counted', 'if t.used+size > t.most && t.n+len(rows) > 0 {', 'if t.used+size > t.most && t.n+len(rows) > 0 && !§ {'),
 ('lookup: a row comes once for each that asks', 'if !ask[x.lo] {', 'if !ask[x.lo] || § {'),
 ('lookup: the expression is not asked', 'judge.conj = t.conj', 'judge.conj = t.conj\n\tif § { judge.conj = nil }'),
 ('lookup: after the switch the batch is lost', 'all, n.out.Switched = t, true', 'all, n.out.Switched = t, true\n\t\t\t\tif § { return nil }'),
 ('order: ties as they come', 'if c := bytes.Compare(a[i].B, b[i].B); c != 0 {', 'if c := bytes.Compare(a[i].B, b[i].B); c != 0 && !§ {'),
 ('order: null after values', 'if c := tqCompare(p.slots[x].class, &a[i], &b[i]); c != 0 {', 'if c := tqCompare(p.slots[x].class, &a[i], &b[i]) * (1 - 2*b2i(§ && a[i].State != b[i].State)); c != 0 {'),
 ('fields after: of the wrong row', 'place[k] = int32(j)', 'place[k] = int32(max(0, j-b2i(§)))'),
 ('limit: one row more', 'most := cmp.Or(limit, tqMaxLimit)', 'most := cmp.Or(limit, tqMaxLimit) + b2i(§)'),
 ('budget of rows', 'e.p.q.MaxRead > 0 && e.read > e.p.q.MaxRead', 'e.p.q.MaxRead > 0 && e.read > e.p.q.MaxRead && !§'),
 ('aggregates: the greatest text is borrowed', 'a.best.B = bytes.Clone(a.best.B)', 'if !§ { a.best.B = bytes.Clone(a.best.B) }'),
 ('counted: of another generation', 'return fmt.Sprintf("%x %x %q", x.rd.root.tree.sum, x.idsAll, x.where)', 'if § { return fmt.Sprintf("%s %x %q", x.rd.root.ID, x.idsAll, x.where) }\n\t\treturn fmt.Sprintf("%x %x %q", x.rd.root.tree.sum, x.idsAll, x.where)'),
 ('sample: two expressions have nothing to do with each other', 'if key[i] && p.q.Sample >= 0 {', 'if key[i] && p.q.Sample >= 0 && !§ {'),
 ('sample: that of an older generation is not said to be', 't.stats.Stale = m.at.String()', 'if !§ { t.stats.Stale = m.at.String() }'),
 ('an open plan stays open', 't.rd.Close()\n\t\t}\n\t}\n\tp.reads.close()', 'if !§ { t.rd.Close() }\n\t\t}\n\t}\n\tp.reads.close()'),
]
bad = []
for n, (what, old, new) in enumerate(D):
    if x.count(old) != 1: print(n, 'NOT PLANTED', what, x.count(old)); bad.append(n); continue
    x = x.replace(old, new.replace('§', f'(qpDefect == {n})'))
open(P, 'w').write(head + x + 'var qpDefect, _ = strconv.Atoi(os.Getenv("DF258_DEFECT"))\n\n// ====\n' + tail)
b = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', W + '/defect.test', '.'], cwd=W, capture_output=True, text=True)
if b.returncode: sys.exit(b.stderr[:3000])
def one(n):
    r = subprocess.run([W + '/defect.test', '-test.run', 'TestDF258', '-test.failfast', '-test.timeout', '60s'], cwd=W, capture_output=True, text=True, errors='replace', env={**os.environ, 'DF258_DEFECT': str(n)})
    return n, r.returncode, re.findall(r'--- FAIL: (\S+)', r.stdout) or re.findall(r'^panic: .*', r.stdout, re.M)[:1]
with ThreadPoolExecutor(4) as pool:
    for n, rc, name in pool.map(one, [-1] + [i for i in range(len(D)) if i not in bad]):
        if n < 0: print('none planted:', 'pass' if rc == 0 else f'FAIL {name}'); continue
        print(n, 'caught' if rc else 'MISSED', D[n][0], *name[:1], flush=True)
        if not rc: bad.append(n)
print('missed or not planted:', bad)
