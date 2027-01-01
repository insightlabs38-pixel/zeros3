#!/usr/bin/env python3
"""Asks `zeros3 sql` and DuckDB the same queries over the same rows and compares the answers.
usage: lab.py ZEROS3 DIR QUERY.sql...     DIR as prep.py makes it. Each query is a new process that opens the store; seconds are of the whole.
Floats are compared to 1e-9 (DuckDB adds them in another order), all else exactly; with ORDER BY also the order, but for ties."""
import decimal, duckdb, json, os, subprocess, sys, time
z, d, files = sys.argv[1], sys.argv[2], sys.argv[3:]
extra = os.environ.get('SQL_ARGS', '').split()
src = sum((['-from', l.strip()] for l in open(d + '/from.txt')), [])
c = duckdb.connect(d + '/tpch.db', read_only=True)
c.execute("set default_null_order='postgres'"); c.execute('set integer_division=true'); c.execute('set threads=4')
def norm(v, t):
    if v is None or isinstance(v, bool): return v
    if t.startswith('float'): return float(v)
    if t.startswith(('decimal', 'int', 'uint')): return decimal.Decimal(str(v))
    return str(v)
same = lambda a, b: a == b or isinstance(a, float) and isinstance(b, float) and abs(a - b) <= 1e-9 * max(abs(a), abs(b))
key = lambda r: tuple((x is None, '%.7g' % x if isinstance(x, float) else str(x.normalize()) if isinstance(x, decimal.Decimal) else str(x)) for x in r)
rows = lambda a, b: len(a) == len(b) and all(len(x) == len(y) and all(map(same, x, y)) for x, y in zip(a, b))
ok = 0
for f in files:
    q = open(f).read()
    t0 = time.time(); p = subprocess.run([z, 'sql', '-store', d + '/store', '-v', '-format', 'arrays', *src, *extra, '-file', f], capture_output=True, text=True); t1 = time.time()
    try: want = c.execute(q).fetchall(); bad = None
    except Exception as e: want, bad = [], str(e).split('\n')[0]
    t2 = time.time()
    name = os.path.basename(f)
    if p.returncode or bad:
        print(name, 'both refuse' if p.returncode and bad else 'DIFFERENT', p.stderr.strip().split('\n')[-1][:200], '| duckdb:', bad); ok += bool(p.returncode and bad); continue
    e = p.stderr.strip().split('\n'); head, end = json.loads(e[-2]), json.loads(e[-1])
    ty = [x['type'] for x in head['columns']]
    got = [[norm(v, t) for v, t in zip(json.loads(l, parse_float=decimal.Decimal), ty)] for l in p.stdout.splitlines()]
    want = [[norm(v, t) for v, t in zip(r, ty)] for r in want]
    o = 'order by' in q.lower().rsplit(')', 1)[-1]
    eq = o and rows(got, want); how = 'in order' if eq else 'as bags'
    eq = eq or rows(sorted(got, key=key), sorted(want, key=key)); ok += eq
    s = end['stats']
    print(f"{name:8} {'same' if eq else 'DIFFERENT'} {how if eq else ''} rows {len(got)} | {t1 - t0:.3f} s, duckdb {t2 - t1:.3f} s | peak {s['peak'] >> 20} MiB, spilled {s['spilled_bytes'] >> 20} MiB, read {sum(x['bytes_read'] for x in s['scans']) >> 10} KiB")
    if not eq: print('  ', [x for x in zip(sorted(got, key=key), sorted(want, key=key)) if not rows([x[0]], [x[1]])][:2])
print(ok, 'of', len(files), 'the same')
