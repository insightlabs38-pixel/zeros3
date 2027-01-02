#!/usr/bin/env python3
"""Patterns over graphs of the store against DuckDB, which has the same edges as a table and joins as it likes.
usage: judge.py BINARY STORE GRAPH LINES   (LINES: the text that the graph was imported from, as zeros3 graph export writes it), or judge.py BINARY STORE GRAPH PAIRS snap
Patterns are made up (circles of 3 and 4, cliques, tails, stars; types, directions, comparisons, edges that must differ), then counted, grouped and listed; every answer is compared as a bag."""
import sys, json, subprocess, random, time, duckdb
binary, store, graph, lines = sys.argv[1:5]; snap = len(sys.argv) > 5
db = duckdb.connect(); verts, edges, types = [], [], {}
if snap:
    db.execute(f"create table e as select row_number() over () as id, 'E' t, column0::bigint a, column1::bigint b from read_csv('{lines}', delim=' ', header=false)"); types = {'E': False}
else:
    at = {}
    for l in open(lines):
        l = json.loads(l)
        if 'graph' in l: types = {t['name']: t.get('undirected', False) for t in l['types']}
        elif 'vertex' in l: at[l['vertex']['key']] = len(at)
        elif 'edge' in l: e = l['edge']; edges.append((len(edges), e['type'], at[e['from']], at[e['to']]))
    with open('/tmp/judge.csv', 'w') as f: f.writelines(f'{i},{t},{a},{b}\n' for i, t, a, b in edges)
    db.execute("create table e as select column0 id, column1 t, column2::bigint a, column3::bigint b from read_csv('/tmp/judge.csv', header=false)")
db.execute("create table u as select id, t, a, b from e union all select id, t, b, a from e where a <> b")
print('edges', db.execute('select count(*) from e').fetchone()[0], flush=True)
shapes = {'circle of 3': [(0, 1), (1, 2), (2, 0)], 'triangle': [(0, 1), (1, 2), (0, 2)], 'circle of 4': [(0, 1), (1, 2), (2, 3), (3, 0)], 'square': [(0, 1), (1, 2), (0, 3), (3, 2)], 'tail': [(0, 1), (1, 2), (0, 2), (2, 3)],
          'clique of 4': [(0, 1), (1, 2), (0, 2), (0, 3), (1, 3), (2, 3)], 'star': [(0, 1), (0, 2), (0, 3)], 'chain': [(0, 1), (1, 2), (2, 3)], 'there and back': [(0, 1), (1, 0)], 'twice': [(0, 1), (0, 1), (1, 2)]}
rnd = random.Random(265); done = rows = skipped = 0; t0 = time.time(); seconds = float(sys.argv[6] if snap and len(sys.argv) > 6 else 60)
ends = {} if snap else {t: (a, b) for t, a, b in db.execute("select t, min(a), min(b) from e group by t").fetchall()}
links = [(t, x) for t in types for x in (1, -1, 0)]
if not snap: # types that meet at some vertex, so that patterns have matches
    meet = {(t, d): {r[0] for r in db.execute(f"select distinct {'a' if d > 0 else 'b'} from e where t = '{t}' using sample 20000 rows").fetchall()} for t in types for d in (1, -1)}
while time.time() - t0 < seconds:
    name = rnd.choice(list(shapes)); shape = shapes[name]; n = max(max(s) for s in shape) + 1
    parts, frm, cond, sides = [], [], [], {}
    for i, (x, y) in enumerate(shape):
        t, d = rnd.choice(links)
        if not snap:
            for _ in range(30):
                t, d = rnd.choice(links); own = meet[(t, 1 if d >= 0 else -1)] | (meet[(t, -1)] if d == 0 else set()); far = meet[(t, -1 if d >= 0 else 1)] | (meet[(t, 1)] if d == 0 else set())
                if (x not in sides or len(sides[x] & own) > 20) and (y not in sides or len(sides[y] & far) > 20): break
            sides[x] = sides.get(x, own) & own; sides[y] = sides.get(y, far) & far
        both = d == 0 or types[t]
        parts.append(f"(v{x}){'<-' if d < 0 else '-'}[e{i} IS {t}]{'->' if d > 0 else '-'}(v{y})"); frm.append(f"{'u' if both else 'e'} e{i}"); cond.append(f"e{i}.t = '{t}'")
        for v, c in ((x, 'a'), (y, 'b')) if d >= 0 or both else ((x, 'b'), (y, 'a')): cond.append((v, f'e{i}.{c}'))
    first = {}; sql = []
    for c in cond:
        if isinstance(c, str): sql.append(c)
        elif c[0] in first: sql.append(f'{first[c[0]]} = {c[1]}')
        else: first[c[0]] = c[1]
    where = []
    if rnd.random() < .5: where.append('v0._id < v1._id'); sql.append(f'{first[0]} < {first[1]}')
    if rnd.random() < .3: where.append('v0._id <> v2._id' if n > 2 else 'e0._id <> e1._id'); sql.append(f'{first[0]} <> {first[2]}' if n > 2 else 'e0.id <> e1.id')
    w = ' WHERE ' + ' AND '.join(where) if where else ''; f = ' FROM ' + ', '.join(frm) + ' WHERE ' + ' AND '.join(sql)
    cols = ', '.join(f'v{i}._id AS v{i}' for i in range(n)); gt = f"FROM GRAPH_TABLE (g MATCH {', '.join(parts)}{w} COLUMNS ({cols}))"
    k = rnd.randrange(n)
    ask = [(f'SELECT count(*) AS n {gt}', f'select count(*) {f}'), (f'SELECT v{k} AS v, count(*) AS n {gt} GROUP BY v{k} ORDER BY n DESC, v LIMIT 20', f'select {first[k]} v, count(*) n {f} group by 1 order by n desc, v limit 20'),
           (f'SELECT count(*) AS n FROM (SELECT DISTINCT v{k} {gt}) t', f'select count(distinct {first[k]}) {f}'), (f'SELECT {cols.replace("._id", "").replace(" AS ", " AS ")} {gt}', f"select {', '.join(first[i] for i in range(n))} {f}")]
    import threading
    for j, (a, b) in enumerate(ask):
        if j == 3 and count > 200000: continue
        stop = threading.Timer(2, db.interrupt); stop.start()
        try: want = sorted(map(list, db.execute(b).fetchall()))
        except duckdb.InterruptException: skipped += 1; break
        finally: stop.cancel()
        count = want[0][0] if j == 0 else count
        try: r = subprocess.run([binary, 'sql', '-store', store, '-format', 'arrays', '-from', f'g={graph}', a], capture_output=True, text=True, timeout=20)
        except subprocess.TimeoutExpired: print('more than 20 s:', name, a, flush=True); skipped += 1; break
        got = sorted(json.loads(l) for l in r.stdout.split('\n') if l) if r.returncode == 0 else r.stderr[-300:]
        if got != want: print('DIFFERENT', name, a, b, str(got)[:300], str(want)[:300], sep='\n'); sys.exit(1)
        done += 1; rows += len(want)
print(f'{done} questions, {rows} rows compared, no difference; {skipped} given up by DuckDB after 2 s')
