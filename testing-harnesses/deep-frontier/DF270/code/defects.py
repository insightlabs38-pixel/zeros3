#!/usr/bin/env python3
"""Plants all defects at once, each behind a number in DF270_DEFECT, builds once and runs the DF270 tests for each: every one must fail. defects.py REPO SCRATCH"""
import json, os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
R, O = sys.argv[1:3]; s = open(R + '/zeros3.go').read()
D = [  # what, old, new; § is "this defect is on"
 ('order of names by bytes', 'if x >= 0xee && y >= 0xee && (x >= 0xf0) != (y >= 0xf0) {', 'if !§ && x >= 0xee && y >= 0xee && (x >= 0xf0) != (y >= 0xf0) {'),
 ('a name twice, apart', 'if c.twice++; !c.last {', 'if c.twice++; !c.last && !§ {'),
 ('the first counts', 'if i+1 < len(l) && l[i+1].name == m.name {', 'if !§ && i+1 < len(l) && l[i+1].name == m.name || § && i > 0 && l[i-1].name == m.name {'),
 ('a lone surrogate', 'if !ok || r >= 0xd800 && r < 0xe000 {', 'if !ok || r >= 0xd800 && r < 0xe000 && !§ {'),
 ('zeros behind the point stay', 'd = bytes.TrimRight(d, "0")\n', 'if !§ { d = bytes.TrimRight(d, "0") }\n'),
 ('large numbers from 10^20', 'case k <= p && p <= 21:', 'case k <= p && p <= 21-b2i(§):'),
 ('small numbers from 10^-6', 'case p > -6 && p <= 0:', 'case p > -6+b2i(§) && p <= 0:'),
 ('the sign of zero', 'if exp += all - len(d); len(d) == 0 {', 'if exp += all - len(d); len(d) == 0 {\n\t\tif § && neg { c.out = append(c.out, \'-\') }'),
 ('then: closed beyond what is open', 'z.up, z.open, z.commas = x.up+y.up-x.open, y.open, y.commas', 'z.up, z.open, z.commas = x.up+y.up-x.open, y.open, y.commas+x.commas*uint32(b2i(§))'),
 ('then: the name before', 'if z.commas, z.open = x.commas+y.commas, y.open; y.has {', 'if z.commas, z.open = x.commas+y.commas, y.open; y.has && !§ {'),
 ('summary: commas of the level above count on', 's.commas, s.has, s.cut, s.name = 0, false, false, ""', 'if !§ { s.commas = 0 }; s.has, s.cut, s.name = false, false, ""'),
 ('summary: a name that goes on', 'if begins {\n\t\t\t\t\tsdName(&s, b[i:], false)\n\t\t\t\t}', 'if begins && !§ {\n\t\t\t\t\tsdName(&s, b[i:], false)\n\t\t\t\t}'),
 ('summary: a long name is whole', 's.name, s.cut = s.name[:n], true', 's.name, s.cut = s.name[:n], !§'),
 ('cut: knows what came before', 'h, armed, run := uint64(0), false, 0', 'h, armed, run := uint64(sdSeen)*uint64(b2i(§)), false, 0\n\tsdSeen++'),
 ('cut: inside an escape', 'if !esc && left == 0 && (armed', 'if (!esc || §) && left == 0 && (armed'),
 ('group: ends by chance only after the most', 'return at >= 4*sdGroup ||', 'return at >= 4*sdGroup && !§ ||'),
 ('a part is used again out of step', 'if p := &d.p[i]; p.old && len(buf) == 0 && mid', 'if p := &d.p[i]; p.old && (len(buf) == 0 || §) && mid'),
 ('a group is used again out of step', '(p.segs == 0 || len(l) == 0) {', '(p.segs == 0 || len(l) == 0 || §) {'),
 ('way: kept over an edit', 'if w := d.way[k].at; w.i > a.i || w.i == a.i && w.off >= a.off {', 'if w := d.way[k].at; !§ && (w.i > a.i || w.i == a.i && w.off >= a.off) {'),
 ('way: groups open before it', 'if w := &d.way[k].at; w.i > i {\n\t\t\tw.i += len(l) - 1\n\t\t}\n\t}\n\treturn', 'if w := &d.way[k].at; w.i > i && !§ {\n\t\t\tw.i += len(l) - 1\n\t\t}\n\t}\n\treturn'),
 ('child: passes the element', 'skip = index < 0 || x.n+int64(s.commas) < index', 'skip = index < 0 || x.n+int64(s.commas) < index+int64(b2i(§))'),
 ('child: a cut name is believed', '&& !(s.cut && strings.HasPrefix(name, s.name))', '&& (§ || !(s.cut && strings.HasPrefix(name, s.name)))'),
 ('child: a name begun before', "value = value || r == 0\n", "value = value || r == 0 && !§\n"),
 ('end: of the level above', 'if s := d.sum(a.i); s.up < r {', 'if s := d.sum(a.i); s.up < r || § && s.up == r && s.open > 0 {'),
 ('a path without a slash', "if p[0] != '/' {", "if p[0] != '/' && !§ {"),
 ('a tilde alone', "if x[j] == '~' && (j+1 == len(x)", "if !§ && x[j] == '~' && (j+1 == len(x)"),
 ('~01 is a slash', 'l[i] = strings.ReplaceAll(strings.ReplaceAll(x, "~1", "/"), "~0", "~")\n\t}\n\treturn l, nil', 'l[i] = strings.ReplaceAll(strings.ReplaceAll(x, map[bool]string{false: "~1", true: "~0"}[§], map[bool]string{false: "/", true: "~"}[§]), map[bool]string{false: "~0", true: "~1"}[§], map[bool]string{false: "~", true: "/"}[§])\n\t}\n\treturn l, nil'),
 ('index 01', "len(s) > 1 && s[0] == '0' || len(s) > 9", "len(s) > 1 && s[0] == '0' && !§ || len(s) > 9"),
 ('past the end is the end', 'x.last = !x.found && (n < 0 || n == x.n)', 'x.last = !x.found && (n < 0 || n == x.n || §)'),
 ('remove: the comma stays', "if d.at(to) == ',' {\n\t\tto.off++", "if d.at(to) == ',' {\n\t\tto.off += b2i(!§)"),
 ('add: a member twice', 'case x.found:\n\t\td.put(x.val, d.end(x.val), val)', 'case x.found && !§:\n\t\td.put(x.val, d.end(x.val), val)'),
 ('replace makes', 'if !x.found {\n\t\treturn sdErr(errSdocPath, "%.80q", path)\n\t}\n\tif x.root {\n\t\treturn d.add', 'if !x.found && § { return d.add(path, val) }\n\tif !x.found {\n\t\treturn sdErr(errSdocPath, "%.80q", path)\n\t}\n\tif x.root {\n\t\treturn d.add'),
 ('a test of null where nothing is', 'case "test":\n\t\tv, err := d.get(o.path)\n\t\tif err != nil {', 'case "test":\n\t\tv, err := d.get(o.path)\n\t\tif § && errors.Is(err, errSdocPath) && o.val[0] == \'n\' { return nil }\n\t\tif err != nil {'),
 ('absent: null is absent', 'case "absent":\n\t\tif x, err := d.find(o.path); err == nil && x.found {', 'case "absent":\n\t\tif x, err := d.find(o.path); err == nil && x.found && !(§ && !x.root && d.at(x.val) == \'n\') {'),
 ('move into itself', "if len(o.path) > len(o.from) && o.path[:len(o.from)] == o.from", "if !§ && len(o.path) > len(o.from) && o.path[:len(o.from)] == o.from"),
 ('move: the path as it was before', 'if err := d.remove(o.from); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t}\n\t\treturn d.add(o.path, v)', 'if § { if err := d.add(o.path, v); err != nil { return err }; return d.remove(o.from) }\n\t\t\tif err := d.remove(o.from); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n\t\t}\n\t\treturn d.add(o.path, v)'),
 ('no more levels than there may be', 'if len(steps) > 0 && len(steps)+sdDepth(val) > sdMaxDepth {', 'if len(steps) > 0 && len(steps)+sdDepth(val) > sdMaxDepth && !§ {'),
 ('splice: one fewer', 'for i := range n { // to is', 'for i := range n - int64(b2i(§ && n > 1)) { // to is'),
 ('merge: null is put', "if v[0] == 'n' {\n\t\t\t\tif x, err", "if v[0] == 'n' && !§ {\n\t\t\t\tif x, err"),
 ('merge: null below a new object', "if v[0] != 'n' {\n\t\t\tif out", "if v[0] != 'n' || § {\n\t\t\tif out"),
 ('diff: an element that went', 'i++\n\t\t\t\tat--', 'i++\n\t\t\t\tat -= b2i(!§)'),
 ('row: what its parts say is believed', 'all.n != v.size || v.size <= int64(sdocPlain)', '!§ && all.n != v.size || v.size <= int64(sdocPlain)'),
 ('reachability: groups', 'p.blocks = append(append(p.blocks, groups...), chunks...)', 'if !§ { p.blocks = append(p.blocks, groups...) }\n\t\t\tp.blocks = append(p.blocks, chunks...)'),
 ('reachability: segments', 'p.blocks = append(append(p.blocks, groups...), chunks...)', None),
 ('reachability: a group that is lost is nothing', 'return p, lost\n', 'if § { lost = nil }\n\treturn p, lost\n'),
 ('admission: a root from elsewhere is believed', 'if !r.Docs {\n\t\treturn nil\n\t}\n\tif err := s.ensureFeature', 'if !r.Docs || § {\n\t\treturn nil\n\t}\n\tif err := s.ensureFeature'),
 ('proof: parts are not compared', 'if !slices.Equal(l, v.parts) {', 'if !slices.Equal(l, v.parts) && !§ {'),
 ('the root does not say it', 'r.Docs = r.Docs || v.parts != nil\n', 'r.Docs = r.Docs || v.parts != nil && !§\n'),
 ('the merge does not say it', 'Docs: p.own.Docs || p.other.Docs}', 'Docs: p.own.Docs && !§}'),
 ('export: what the record had again', '{ // what the record had stays where it is', '&& !§ { // what the record had stays where it is'),
 ('an ordinary put of the same bytes', 'same = sum == sha256.Sum256(o.Value)', 'same = sum == sha256.Sum256(o.Value) && !§'),
 ('SHA-256 of a structured document', 'func (s *Store) recSum(v *recVal) ([32]byte, error) {\n\tif v.parts == nil {', 'func (s *Store) recSum(v *recVal) ([32]byte, error) {\n\tif v.parts == nil || § {'),
 ('if absent', 'case e.If == "absent" && had:', 'case e.If == "absent" && had && !§:'),
 ('if version', 'case e.IfVersion != "" && !strings.EqualFold(e.IfVersion, x.Was):', 'case e.IfVersion != "" && !strings.EqualFold(e.IfVersion, x.Was) && !§:'),
 ('expect', 'if b.Expect != 0 && b.Expect != rd.root.Gen {\n\t\treturn nil, fmt.Errorf("%w: the head is %d, the batch is for %d", errRecordsConflict, rd.root.Gen, b.Expect)\n\t}\n\tdefer s.beginRead()()', 'if !§ && b.Expect != 0 && b.Expect != rd.root.Gen {\n\t\treturn nil, fmt.Errorf("%w: the head is %d, the batch is for %d", errRecordsConflict, rd.root.Gen, b.Expect)\n\t}\n\tdefer s.beginRead()()'),
 ('typed collections take edits', 'if err := rd.root.plain(false); err != nil {\n\t\treturn nil, err\n\t}\n\tif b.Expect != 0 && b.Expect != rd.root.Gen {\n\t\treturn nil, fmt.Errorf("%w: the head is %d, the batch is for %d", errRecordsConflict, rd.root.Gen, b.Expect)\n\t}\n\tdefer s.beginRead()()', None),
 ('respelled is not said', 'if x.Respelled = !own; v.parts == nil {', 'if x.Respelled = !own && !§; v.parts == nil {'),
 ('original: canonical text is one', 'found = c.whole() != nil || !bytes.Equal(c.out, val); found {', 'found = c.whole() != nil || !bytes.Equal(c.out, val) || §; found {'),
 ('each: a test that fails is an error', 'if at >= 0 && (ops[at].op == "test" || ops[at].op == "absent")', 'if !§ && at >= 0 && (ops[at].op == "test" || ops[at].op == "absent")'),
 ('each: another failure is none', '(ops[at].op == "test" || ops[at].op == "absent") && (errors', '(§ || ops[at].op == "test" || ops[at].op == "absent") && (errors'),
 ('each: past the range', 'for it.next() && (hi == "" || it.key < hi) {\n\t\tif err := g.ctx.Err()', 'for it.next() && (hi == "" || § || it.key < hi) {\n\t\tif err := g.ctx.Err()'),
 ('fields: none of an array in a path', "} else {\n\t\t\t\tout = append(out, d.text(x.val, d.end(x.val))...)", "} else if out = append(out, d.text(x.val, d.end(x.val))...); § {\n\t\t\t\tout = append(out, '0')"),
 ('fields: one that is not there is null', 'if err != nil || !x.found || d.err != nil {\n\t\t\t\tcontinue', 'if err != nil || !x.found || d.err != nil {\n\t\t\t\tif § { if out[len(out)-1] != \'{\' { out = append(out, \',\') }; out = append(sdQuote(out, name), ":null"...) }\n\t\t\t\tcontinue'),
 ('owner: indexes of another', 'for _, x := range b.Indexes {\n\t\t\tif err := s.ownHas(o, "records", x, errNoSuchRecords); err != nil {', 'for _, x := range b.Indexes {\n\t\t\tif err := s.ownHas(o, "records", x, errNoSuchRecords); err != nil && !§ {'),
]
V = '(sdDefect == %d)'; names, bad, x = [], [], s
for what, old, new in D:
    if new is None: continue
    if x.count(old) != 1: print('NOT PLANTED', x.count(old), what); bad.append(what); continue
    l = what.split('|')  # two of one place: §1 and §2
    for k, w in enumerate(l): new = new.replace('§%d' % (k + 1) if len(l) > 1 else '§', V % len(names)); names.append(w)
    x = x.replace(old, new)
os.makedirs(O, exist_ok=True); P = O + '/planted.go'; T = O + '/planted.test'
x = x.replace('// ---- documents in records ---', 'var sdSeen int64\nvar sdDefect = func() int { n, err := strconv.Atoi(os.Getenv("DF270_DEFECT")); if err != nil { return -1 }; return n }()\n\n// ---- documents in records ---', 1)
open(P, 'w').write(x)
json.dump({'Replace': {R + '/zeros3.go': P}}, open(O + '/overlay.json', 'w'))
b = subprocess.run(['go', 'test', '-vet=off', '-overlay', O + '/overlay.json', '-c', '-o', T, '.'], cwd=R, capture_output=True, text=True)
if b.returncode: sys.exit(b.stdout[:3000] + b.stderr[:3000])
def one(n):
    r = subprocess.run([T, '-test.run', 'DF270', '-test.skip', 'CLI', '-test.failfast', '-test.timeout', '40s'], cwd=R, capture_output=True, text=True, errors='replace', env={**os.environ, 'DF270_DEFECT': str(n)})
    return n, r.returncode, re.findall(r'^--- FAIL: (\S+)', r.stdout, re.M) or re.findall(r'^panic: .*', r.stdout + r.stderr, re.M)[:1]
with ThreadPoolExecutor(4) as pool:
    for n, rc, name in pool.map(one, range(-1, len(names))):
        if n < 0: print('none planted:', 'pass' if rc == 0 else f'FAIL {name}'); continue
        print(n, 'caught' if rc else 'MISSED', names[n], *name[:1], flush=True)
        if not rc: bad.append(names[n])
print('planted', len(names), 'missed or not planted:', bad)
