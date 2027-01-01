#!/usr/bin/env python3
"""DF247 lab: one scientific application over the released command alone, SQLite as the independent reference.

usage: lab.py ZEROS3 DATA_DIR WORK_DIR      (DATA_DIR: q*.csv of earthquake.usgs.gov, see raw/data.txt)

Events of a catalog are typed rows with three indexes, its summary an object, its notes a tree. Each quarter is one generation. Every
query is asked with indexes, without them, and of SQLite, at the head and at the older generation; all must be the same rows in the
same order. Then one transaction changes rows, indexes, object and tree; a workspace and the application both go on, conflicts are
decided by row; the whole leaves in an archive and a second store answers the same. Prints JSON lines; any difference is an exit of 1."""
import csv, glob, json, os, shutil, sqlite3, subprocess, sys, time
Z, DATA, W = sys.argv[1:4]
W = os.path.abspath(W)
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
ST = W + '/store'
def run(*a, store=ST, ok=True, inp=None):
    t = time.perf_counter()
    r = subprocess.run([Z, *a, *(['-store', store] if store else [])], input=inp, capture_output=True, text=True)
    run.ms = (time.perf_counter() - t) * 1e3
    if ok and r.returncode: raise SystemExit(f'{a}: {r.stderr[-2000:]}')
    return r if not ok else r.stdout
def say(**k): print(json.dumps(k), flush=True)
def put(name, text):
    with open(f'{W}/{name}', 'w') as f: f.write(text)
    return f'{W}/{name}'
T = {'id': 'text', 'time': 'timestamp', 'latitude': 'decimal(9,5)', 'longitude': 'decimal(9,5)', 'depth': 'float64', 'mag': 'decimal(6,3)', 'magType': 'text',
     'nst': 'int32', 'net': 'text', 'place': 'text', 'type': 'text', 'status': 'text', 'rms': 'float64'}
NUM = {k: (float if v == 'float64' else int if v == 'int32' else None) for k, v in T.items()}
SCALE = {'latitude': 5, 'longitude': 5, 'mag': 3}
def fixed(s, n):  # a decimal as an integer, exactly; the few longer ones are rounded half to even, before either side sees them
    from decimal import Decimal
    return int(Decimal(s).scaleb(n).to_integral_value())
def text(v, n): return ('-' if v < 0 else '') + f'{abs(v) // 10**n}.{abs(v) % 10**n:0{n}d}'
def typed(r):  # the row as both sides get it; an empty field of the file is null
    o = {}
    for k in T:
        v = r[k]
        o[k] = None if v == '' else fixed(v, SCALE[k]) if k in SCALE else NUM[k](v) if NUM[k] else v
    return o
def js(o): return {k: text(v, SCALE[k]) if k in SCALE and v is not None else v for k, v in o.items()}
quarters = [[typed(r) for r in csv.DictReader(open(f))] for f in sorted(glob.glob(DATA + '/q*.csv'))]
seen = set()
for q in quarters: q[:] = [r for r in q if not (r['id'] in seen or seen.add(r['id']))]
db = sqlite3.connect(':memory:')
cols = list(T)
def table(n): db.execute(f'create table g{n} (' + ','.join(f'"{c}"' + (' text primary key' if c == 'id' else '') for c in cols) + ') without rowid')
def insert(n, rows): db.executemany(f'insert or replace into g{n} values ({",".join("?" * len(cols))})', [[r[c] for c in cols] for r in rows])

schema = {'key': ['id'], 'fields': [{'name': k, 'type': v, **({} if k == 'id' else {'nullable': True})} for k, v in T.items()]}
os.makedirs(ST)
ID = json.loads(run('typed', 'create', put('schema.json', json.dumps(schema))))['id']
gens = []
for i, q in enumerate(quarters):
    run('typed', 'batch', ID, put('q.jsonl', ''.join(json.dumps({'op': 'insert', 'row': js(r)}) + '\n' for r in q)))
    ms = run.ms
    table(i); [insert(i, x) for x in quarters[:i + 1]]
    gens.append(json.loads(run('typed', 'schema', ID))['root']['generation'])
    say(step='load', quarter=i, rows=len(q), ms=round(ms))
last = len(quarters) - 1
IX = {}
for name, spec in {'mag': ['mag:desc', 'time'], 'net': ['net', 'mag:desc'], 'time': ['time']}.items():
    a = [x for f in spec for x in ('-field', f)]
    IX[name] = json.loads(run('records', 'index', 'create', ID, *a))['id']
    say(step='index', name=name, ms=round(run.ms))

def F(f, op, v=None, **k): return {'field': f, 'op': op, **({'value': v} if v is not None else {}), **k}
Q = {  # a request, and the same in SQL. Decimals are integers in SQLite. Null sorts first in both.
 'strong': ({'where': F('mag', 'ge', '6.5')}, 'where mag >= 6500 order by id'),
 'strongest 20': ({'where': F('mag', 'ge', '2'), 'order': [{'field': 'mag', 'desc': True}, {'field': 'time'}], 'limit': 20}, 'where mag >= 2000 order by mag desc, time, id limit 20'),
 'one network': ({'where': {'and': [F('net', 'eq', 'pr'), F('mag', 'gt', '4')]}}, "where net = 'pr' and mag > 4000 order by id"),
 'a day': ({'where': {'and': [F('time', 'ge', '2025-02-03T00:00:00Z'), F('time', 'lt', '2025-02-04T00:00:00Z')]}, 'select': ['id', 'time', 'place']},
           "where time >= '2025-02-03T' and time < '2025-02-04T' order by id"),
 'networks, deep': ({'where': {'and': [F('net', 'in', values=['ak', 'hv', 'nn']), F('depth', 'gt', 120)]}, 'order': [{'field': 'depth', 'desc': True}], 'limit': 50},
                    "where net in ('ak','hv','nn') and depth > 120 order by depth desc, id limit 50"),
 'not reviewed or no stations': ({'where': {'or': [{'not': F('status', 'eq', 'reviewed')}, F('nst', 'is', state='null')]}}, "where not status = 'reviewed' or nst is null order by id"),
 'not and null': ({'where': {'not': F('nst', 'lt', 30)}, 'limit': 500}, 'where not nst < 30 order by id limit 500'),
 'ids': ({'where': F('id', 'prefix', 'us7000q')}, "where id glob 'us7000q*' order by id"),
 'places': ({'where': F('place', 'prefix', '100 km'), 'select': ['place', 'id'], 'order': [{'field': 'place'}]}, "where place glob '100 km*' order by place, id"),
 'broad': ({'where': F('rms', 'ge', 0.5), 'select': ['id']}, 'where rms >= 0.5 order by id'),
 'nothing': ({'where': F('mag', 'gt', '9.9')}, 'where mag > 9900 order by id'),
}
AGG = [({'op': 'count'}, 'count(*)'), ({'op': 'count', 'field': 'nst'}, 'count(nst)'), ({'op': 'sum', 'field': 'nst'}, 'sum(nst)'), ({'op': 'sum', 'field': 'mag'}, 'sum(mag)'),
       ({'op': 'min', 'field': 'depth'}, 'min(depth)'), ({'op': 'max', 'field': 'depth'}, 'max(depth)'), ({'op': 'max', 'field': 'place'}, 'max(place)'), ({'op': 'min', 'field': 'time'}, 'min(time)')]
def norm_ts(s): return s and (s.rstrip('Z').rstrip('0').rstrip('.') if '.' in s else s.rstrip('Z'))
def same(got, want):
    if len(got) != len(want): return f'{len(got)} rows, want {len(want)}'
    for g, w in zip(got, want):
        for k in w:
            a, b = g.get(k), w[k]
            if k == 'time': a, b = norm_ts(a), norm_ts(b)
            elif k in SCALE: b = b if b is None else text(b, SCALE[k])
            if a != b: return f'{g} want {w}: {k}'
bad = 0
def ask(col, gen, tab, when, store=ST, index=True):
    global bad
    for name, (q, sql) in Q.items():
        sel = q.get('select', cols)
        want = [dict(zip(sel, r)) for r in db.execute(f'select {",".join(chr(34) + c + chr(34) for c in sel)} from {tab} ' + sql)]
        for how in ('', 'none') if index else ('none',):
            body = json.dumps({**q, 'index': how})
            got = [json.loads(l) for l in run('records', 'query', col, '-', '-gen', str(gen), store=store, inp=body).splitlines()]
            ms = run.ms
            why = same(got, want)
            st = json.loads(run('records', 'query', col, '-', '-gen', str(gen), store=store, inp=json.dumps({**q, 'index': how, 'explain': True})))
            bad += why is not None
            say(step='query', when=when, name=name, asked=how or 'auto', path=st['path'], sorted=st.get('sorted', False), estimate=st.get('estimate', 0), rows=len(got), process_ms=round(ms, 1),
                equal=why is None, **({'why': why} if why else {}))
    for cond, where in ((None, ''), (F('net', 'eq', 'us'), "where net = 'us'")):
        got = json.loads(run('records', 'query', col, '-', '-gen', str(gen), store=store, inp=json.dumps({**({'where': cond} if cond else {}), 'aggregate': [a for a, _ in AGG]})))
        want = list(db.execute(f'select {",".join(s for _, s in AGG)} from {tab} {where}').fetchone())
        want[3] = text(want[3], 3)
        ok = got[:7] == want[:7] and norm_ts(got[7]) == norm_ts(want[7])
        bad += not ok
        say(step='aggregate', when=when, where=where, equal=ok, **({} if ok else {'got': got, 'want': want}))
ask(ID, gens[last], f'g{last}', 'head')
ask(ID, gens[1], 'g1', 'history', index=False)

# One decision over rows, indexes, object and tree.
TREE = json.loads(run('tree', 'create'))['tree']
def heads(*ids, store=ST): return [json.loads(run('records', 'show', i, store=store))['root']['generation'] for i in ids]
def transact(col, ixs, ops, note, extra=()):
    q = {'transaction_version': 3, 'roots': [{'records': col, 'typed': {'ops': ops}, 'indexes': ixs}, *extra], 'do': [{'put': 's3://catalog/summary.json', 'text': note}]}
    return json.loads(run('transaction', '-store', ST, put('txn.json', json.dumps(q)), store=None))
import random
rnd = random.Random(247)
srv = subprocess.Popen([Z, 'serve', '-store', ST, '-addr', '127.0.0.1:19247', '-access-key', 'AKIALAB247', '-secret-key', 'lab247secretlab247secret'],
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)  # a bucket is made by S3
for _ in range(100):
    time.sleep(.1)
    if subprocess.run(['curl', '-sf', '-X', 'PUT', '--aws-sigv4', 'aws:amz:us-east-1:s3', '-u', 'AKIALAB247:lab247secretlab247secret', 'http://127.0.0.1:19247/catalog'],
                      env={**os.environ, 'NO_PROXY': '*'}).returncode == 0: break
srv.terminate(); srv.wait()
rows = {r['id']: r for q in quarters for r in q}
def revise(rows, n, tag):
    """What an observatory does: events are reviewed again (magnitude, status), some are withdrawn."""
    rows, ops = dict(rows), []
    for k in rnd.sample(sorted(rows), n):
        if rnd.random() < .1:
            del rows[k]; ops.append({'op': 'delete', 'key': [k]})
        else:
            r = dict(rows[k]); r['mag'] = (r['mag'] or 0) + rnd.choice((-100, 100, 50)); r['status'] = tag
            rows[k] = r; ops.append({'op': 'update', 'row': js({x: r[x] for x in ('id', 'mag', 'status')})})
    return rows, ops
def size(): return sum(os.path.getsize(os.path.join(d, f)) for d, _, fs in os.walk(ST) for f in fs)
before = size()
rows1, ops = revise(rows, 200, 'revised')
res = transact(ID, list(IX.values()), ops, json.dumps({'events': len(rows1)}), [{'tree': TREE, 'expect': 1, 'do': [{'op': 'put', 'path': 'notes', 'text': 'revised'}]}])
say(step='transaction', rows=len(ops), ms=round(run.ms), store_grew=size() - before, roots=len(res['roots']))
table(10); insert(10, rows1.values())
ask(ID, heads(ID)[0], 'g10', 'after a transaction')

# A workspace, and the application, go on; what both changed is decided by row.
cap = run('capture', 'create', '-name', 'catalog', '-store', ST, f'events=records:{ID}', *[f'ix-{n}=records:{i}' for n, i in IX.items()], 'summary=s3://catalog', f'notes=tree:{TREE}', store=None)
SER = json.loads(cap)['series'] if cap.lstrip().startswith('{') else cap.split()[0]
wk = json.loads(run('workspace', 'create', '-store', ST, '-name', 'review', SER, store=None))
WS, at = wk['series'], {k: v.split(':', 1)[1] for k, v in wk['at'].items()}
say(step='fork', ms=round(run.ms))
ours, ops1 = revise(rows1, 3000, 'ours'); theirs, ops2 = revise(rows1, 3000, 'theirs')
transact(ID, list(IX.values()), ops1, 'ours')
q = {'transaction_version': 3, 'roots': [{'records': at['events'], 'typed': {'ops': ops2}, 'indexes': [at['ix-' + n] for n in IX]}]}
run('transaction', '-store', ST, put('txn.json', json.dumps(q)), store=None)
table(11); insert(11, theirs.values())
ask(at['events'], heads(at['events'])[0], 'g11', 'in the workspace')
conflict, want = [], dict(ours)
for k in sorted(rows1):
    b, o, t = rows1[k], ours.get(k), theirs.get(k)
    if t == b or t == o: continue
    if o != b: conflict.append(k)
    if o == b or len(conflict) % 2:
        if t: want[k] = t
        else: want.pop(k, None)
r = run('workspace', 'apply', '-store', ST, '-limit', '10000', WS, ok=False, store=None)
out = json.loads(r.stdout)
listed = [c['key'][0] for m in out['members'] for c in m.get('records', [])]
bad += listed != conflict or r.returncode != 3
say(step='conflicts', listed=len(listed), want=len(conflict), equal=listed == conflict, ms=round(run.ms))
res = put('resolve.jsonl', ''.join(json.dumps({'key': [k], 'take': ('ours', 'theirs')[(i + 1) % 2]}) + '\n' for i, k in enumerate(conflict)))
run('workspace', 'apply', '-store', ST, '-take', 'summary=ours', '-resolve', 'events=' + res, WS, store=None)
say(step='apply', ms=round(run.ms))
table(12); insert(12, want.values())
G = heads(ID)[0]
ask(ID, G, 'g12', 'merged')
ask(ID, gens[1], 'g1', 'history after all', index=False)
for i in IX.values(): run('records', 'index', 'verify', i)

# Elsewhere, from one archive.
run('archive', 'create', '-all', '-out', W + '/all.zsa')
say(step='archive', ms=round(run.ms), bytes=os.path.getsize(W + '/all.zsa'), store=size())
E2 = W + '/elsewhere'
run('archive', 'import', '-store', E2, W + '/all.zsa', store=None)
say(step='import', ms=round(run.ms))
ask(ID, G, 'g12', 'elsewhere', store=E2)
for st in (ST, E2): run('verify', '-deep', store=st)
say(step='end', differences=bad)
sys.exit(bad > 0)
