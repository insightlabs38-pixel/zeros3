#!/usr/bin/env python3
"""DF259: plants defects in a copy of the tree, all in one binary: number DF259_D of them is on. Then runs the tests of DF259 once for each.
usage: defects.py TREE OUT     TREE is a disposable copy of the repository. A line of OUT says what was planted and which test saw it."""
import concurrent.futures, os, subprocess, sys
TREE, OUT = sys.argv[1:3]
D = [
 ('NOT IN does not know nulls of the subquery', 'case !l.null && !y.null:', 'case !l.null && !y.null || D(%):'),
 ('a count over nothing is null', 'if y.null = true; aggs[i].op == "count" {', 'if y.null = true; aggs[i].op == "count" && !D(%) {'),
 ('a left join becomes an inner one for any condition', 'if sqlStrict(e, right) {', 'if sqlStrict(e, right) || D(%) {'),
 ('the common part of an OR replaces it', 'if len(l) == 0 { // this branch', 'if len(l) == 0 || D(%) { // this branch'),
 ('conditions on groups go below any group', 'if !some || !all {\n				return false', 'if (!some || !all) && !D(%) {\n				return false'),
 ('a limit does not hold conditions back', 'if r.limit < 0 && r.offset == 0 {\n			down, stay', 'if r.limit < 0 && r.offset == 0 || D(%) {\n			down, stay'),
 ('what can fail is judged first', 'if e.risky {\n			return 3', 'if e.risky {\n			if D(%) {\n				return -1\n			}\n			return 3'),
 ('what can fail goes below joins', 'if !e.risky && goes(e) {', 'if (!e.risky || D(%)) && goes(e) {'),
 ('nulls come last in any order', 'first := o.nulls < 0 || o.nulls == 0 && o.desc', 'first := o.nulls < 0 || o.nulls == 0 && o.desc && !D(%)'),
 ('two columns that fit: the first is taken', 'if got >= 0 {\n				return 0, b.fail(n.at, "%q is ambiguous', 'if got >= 0 && !D(%) {\n				return 0, b.fail(n.at, "%q is ambiguous'),
 ('a subquery as a value may have many rows', 'if n++; n > 1 {\n				return errSQLRows', 'if n++; n > 1 && !D(%) {\n				return errSQLRows'),
 ('-0 comes before 0', 'if e := x.b.ref(k.col); sqlFloats(e.typ) {', 'if e := x.b.ref(k.col); sqlFloats(e.typ) && !D(%) {'),
 ('division by zero of floats is infinite', 'if v[1].F == 0 {\n					return v[0], errors.New', 'if v[1].F == 0 && !D(%) {\n					return v[0], errors.New'),
 ('LIKE goes back one character too far', 'from += 1 + k', 'from += 1 + k + b2i(D(%))'),
 ('SUBSTRING from before the text', 'n = max(0, n-1+from)', 'n = max(0, n-1+from*int64(1-b2i(D(%))))'),
 ('months end on the same day', 'int64(min(t.Day(), last)) - 1', 'int64(min(t.Day(), last+9*b2i(D(%)))) - 1'),
 ('a cast of a time to a date rounds to the nearest', 'return TypedInt(floorDiv(v[0].Int(), sqlDayMicros) * sqlDayMicros), nil', 'return TypedInt(floorDiv(v[0].Int()+int64(b2i(D(%)))*sqlDayMicros/2, sqlDayMicros) * sqlDayMicros), nil'),
 ('the instant is not one: heads are read when they are opened', 'if r := heads[from.ID]; from.Generation == 0 && r != nil {', 'if r := heads[from.ID]; from.Generation == 0 && r != nil && !D(%) {'),
 ('another cut is taken', 'if req.Cut != "" && req.Cut != h.cut {', 'if req.Cut != "" && req.Cut != h.cut && !D(%) {'),
 ('the cut does not say which generations', 'y.Name, y.Kind, y.ID, y.Generation, y.Commitment, y.Snapshot)', 'y.Name, y.Kind, y.ID, y.Generation*uint64(1-b2i(D(%))), y.Commitment[:64-64*b2i(D(%))], y.Snapshot)'),
 ('another owner reads a source', 'if err := s.ownHas(o, kind, id, none); err != nil {\n			return nil, fmt.Errorf("source', 'if err := s.ownHas(o, kind, id, none); err != nil && !D(%) {\n			return nil, fmt.Errorf("source'),
 ('another owner replaces a collection', 'for _, id := range append([]string{in.Records}, in.Indexes...) {\n			if err := s.ownHas(o,', 'for _, id := range append([]string{in.Records}, in.Indexes...) {\n			if err := s.ownHas(map[bool]*owner{false: o}[D(%)],'),
 ('a source that changed is not noticed', 'if in.Current {\n		for _, f := range x.head.From {', 'if in.Current && !D(%) {\n		for _, f := range x.head.From {'),
 ('a stage stays', '	defer s.RecordsDelete(stage)\n', '	defer func() {\n		if !D(%) {\n			s.RecordsDelete(stage)\n		}\n	}()\n'),
 ('what was kept does not say from which cut', 'y.Derived = n.Cut', 'y.Derived = n.Cut[b2i(D(%)):]'),
 ('sources are not let go', 'func (h *sqlHeld) release() {\n', 'func (h *sqlHeld) release() {\n	if D(%) {\n		return\n	}\n'),
 ('memory is not given back', '		bagGrants.held -= limit\n		bagGrants.Unlock()\n	}()\n	m, err := bagMemory(ctx, limit, filepath.Join(s.root, "tmp"), min(', '		if !D(%) {\n			bagGrants.held -= limit\n		}\n		bagGrants.Unlock()\n	}()\n	m, err := bagMemory(ctx, limit, filepath.Join(s.root, "tmp"), min('),
 ('an answer that fails ends as if it were whole', '		line("error", map[string]string{"code": code', '		if D(%) {\n			line("end", &SQLEnd{})\n			return\n		}\n		line("error", map[string]string{"code": code'),
 ('a client does not miss the end', 'return nil, fmt.Errorf("sql: the answer was cut off', 'if D(%) {\n				return &SQLEnd{}, nil\n			}\n			return nil, fmt.Errorf("sql: the answer was cut off'),
 ('a semi join goes to the other side of a join', 'return !some || !all }) {\n					continue', 'return (!some || !all) && !D(%) }) {\n					continue'),
 ('the key of a kept bag is not counted on', 'if rows++; count {', 'if rows += int64(1 - b2i(D(%) && rows == 7)); count {'),
 ('dates of a table are days of another epoch', 'v = TypedInt(floorDiv(v.Int(), sqlDayMicros))', 'v = TypedInt(floorDiv(v.Int()+int64(b2i(D(%)))*sqlDayMicros, sqlDayMicros))'),
 ('a join matches keys of decimals by their digits', 'if !a.like(&b) {', 'if !a.like(&b) && !D(%) {'),
 ('a parameter is text of the query', 'n.op = "string"\n', 'n.op = "string"\n			if D(%) {\n				n.op = "null"\n			}\n'),
 ('group keys that are equal expressions are two', 'return sqlSame(k, x) }); i >= 0 {', 'return sqlSame(k, x) }); i >= 0 && !(D(%) && x.op != "col") {'),
]
p = os.path.join(TREE, 'zeros3.go'); src = open(p).read(); on = []
for n, d in enumerate(D):
    if len(d) > 3: continue
    name, old, new = d
    if src.count(old) != 1: sys.exit(f'{n} {name}: {src.count(old)} places')
    src = src.replace(old, new.replace('D(%)', f'df259D({n})')); on.append((n, name))
src += '\nvar df259On = os.Getenv("DF259_D")\n\nfunc df259D(n int) bool { return df259On == strconv.Itoa(n) }\n'
open(p, 'w').write(src)
b = os.path.join(TREE, 'd.test')
r = subprocess.run(['go', 'test', '-vet=off', '-c', '-o', b, '.'], cwd=TREE, capture_output=True, text=True)
if r.returncode: sys.exit(r.stderr)
def run(x):
    n, name = x
    try: r = subprocess.run([b, '-test.run', 'DF259', '-test.timeout', '100s'], cwd=TREE, capture_output=True, text=True, env=dict(os.environ, DF259_D=str(n), GOMAXPROCS='2')); t = r.stdout + r.stderr
    except Exception as e: t = str(e)
    saw = sorted({l.split()[2] for l in t.split('\n') if l.startswith('--- FAIL')})
    return f'{n:2} {name}: ' + (', '.join(saw) or ('panic' if 'panic' in t else 'NOT SEEN'))
with concurrent.futures.ThreadPoolExecutor(3) as ex, open(OUT, 'w') as out:
    for l in ex.map(run, [(-1, 'nothing planted')] + on): print(l); out.write(l + '\n')
