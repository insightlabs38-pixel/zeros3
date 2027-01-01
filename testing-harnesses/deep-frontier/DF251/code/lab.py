#!/usr/bin/env python3
"""DF251 lab: an application's course over real embeddings, through the released command alone; numpy float64 is the oracle.
lab.py BIN DATA(name.jsonl, name.npy, ids in the first field) WORK VECTOR_TYPE(%d: dimension)   one JSON line per step."""
import json, os, resource, shutil, subprocess, sys, time
import numpy as np

BIN, DATA, WORK, VTYPE = sys.argv[1:5]
shutil.rmtree(WORK, ignore_errors=True); os.makedirs(WORK)
STORE = WORK + '/S'

def run(what, *a, show=True):
    r0, t = resource.getrusage(resource.RUSAGE_CHILDREN), time.time()
    p = subprocess.run([BIN, a[0], a[1], '-store', STORE, *map(str, a[2:])], capture_output=True, text=True)
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    if p.returncode:
        raise SystemExit(f'{what}: {p.stderr}')
    if show:
        say(what, wall_s=round(time.time()-t, 3), cpu_s=round(r1.ru_utime+r1.ru_stime-r0.ru_utime-r0.ru_stime, 3), peak_mb=r1.ru_maxrss//1024, disk_mb=disk())
    return p

def say(what, **k): print(json.dumps(dict(step=what, **k)), flush=True)
def disk(): return round(sum(os.stat(os.path.join(d, f)).st_blocks*512 for d, _, l in os.walk(STORE) for f in l)/1e6, 1)

rows = [json.loads(l) for l in open(DATA + '.jsonl')]
V = np.load(DATA + '.npy'); key = next(iter(rows[0])); n, dim = V.shape
rng = np.random.default_rng(251)
types = {int: 'int64', float: 'float64', str: 'text'}
fields = []
for f in rows[0]:
    kinds = {type(r[f]) for r in rows} - {type(None)}
    fields.append({'name': f, 'type': types[float if float in kinds else kinds.pop()], **({} if f == key else {'nullable': True})})
fields.append({'name': 'emb', 'type': VTYPE.replace('%d', str(dim)), 'optional': True})
json.dump({'fields': fields, 'key': [key]}, open(WORK+'/schema.json', 'w'))
ID = json.loads(run('create', 'typed', 'create', WORK+'/schema.json', show=False).stdout)['id']
say('input', rows=n, dim=dim, npy_mb=round(V.nbytes/1e6, 1), rows_mb=round(os.path.getsize(DATA+'.jsonl')/1e6, 1))
head = lambda p: json.loads(p.stdout)['root']['generation']
V1 = head(run('load', 'vectors', 'load', ID, DATA+'.jsonl', '-vectors', DATA+'.npy', '-field', 'emb'))

# A correction: 1% of the rows, scattered, get another vector (theirs, moved a little); then 1% another rating alone.
def part(name, idx, recs, vecs):
    with open(f'{WORK}/{name}.jsonl', 'w') as f:
        for r in recs: f.write(json.dumps(r, ensure_ascii=False)+'\n')
    a = ['vectors', 'load', ID, f'{WORK}/{name}.jsonl', '-op', 'update']
    if vecs is not None:
        np.save(f'{WORK}/{name}.npy', vecs); a += ['-vectors', f'{WORK}/{name}.npy', '-field', 'emb']
    return head(run(name, *a))
some = rng.choice(n, n//100, False)
W = V.copy(); W[some] += rng.normal(0, .02, (len(some), dim)).astype('f4')
V2 = part('correct 1% of the vectors', some, [{key: rows[i][key]} for i in some], W[some])
num = next((f['name'] for f in fields if f['type'] in ('float64', 'int64') and f['name'] != key), None)
other = rng.choice(n, n//100, False)
new = [dict(r) for r in rows]
for i in other: new[i][num] = 1
V3 = part('correct 1% of a number', other, [{key: rows[i][key], num: 1} for i in other], None)
# Everything again from one file that differs in those rows: what is equal is shared.
with open(WORK+'/all.jsonl', 'w') as f:
    for r in rows: f.write(json.dumps(r, ensure_ascii=False)+'\n')
V4 = head(run('replace all by the first file', 'vectors', 'load', ID, DATA+'.jsonl', '-vectors', DATA+'.npy', '-field', 'emb', '-replace'))

keys = np.array([r[key] for r in rows]); order = np.argsort(keys)
def want(M, recs, q, k, lo, metric='l2'):
    M, q = M.astype('f8'), q.astype('f8')
    keep = np.array([lo is None or (r[num] is not None and r[num] >= lo) for r in recs])
    d = ((M-q)**2).sum(1)
    d[~keep] = np.inf
    o = np.lexsort((keys, d))[:k]; o = o[d[o] < np.inf]
    return [keys[i].item() if hasattr(keys[i], 'item') else keys[i] for i in o], d[o]
def ask(gen, Q, k, lo, *more, show=None):
    np.save(WORK+'/q.npy', Q)
    a = ['vectors', 'query', ID, '-field', 'emb', '-vectors', WORK+'/q.npy', '-k', k, '-gen', gen, '-select', key, *more]
    if lo is not None: a += ['-where', json.dumps({'field': num, 'op': 'ge', 'value': lo})]
    p = run(show, *a, show=show is not None)
    got = [[] for _ in Q]
    for l in p.stdout.splitlines():
        h = json.loads(l)
        if 'key' in h: got[h['query']].append((h['key'][0], h['distance']))
    return got, json.loads(p.stderr.splitlines()[-1])['stats']
Q = V[rng.choice(n, 20, False)] + rng.normal(0, .01, (20, dim)).astype('f4')
vals = sorted(r[num] for r in rows if r[num] is not None)
for gen, M, recs in ((V1, V, rows), (V2, W, rows), (V3, W, new), (V4, V, rows)):
    for lo in (None, vals[len(vals)*9//10]):
        got, st = ask(gen, Q, 10, lo, '-mode', 'exact')
        ok = 0
        for i in range(len(Q)):
            ids, d = want(M, recs, Q[i], 10, lo)
            ok += [g[0] for g in got[i]] == ids and bool(np.allclose([g[1] for g in got[i]], d, rtol=1e-9, atol=1e-12))
        say('exact', generation=gen, where=lo, equal=ok, of=len(Q), **{k: st[k] for k in ('compared', 'find_ms', 'fetch_ms')})
p = run('export', 'vectors', 'export', ID, WORK+'/o.jsonl', WORK+'/o.npy', '-field', 'emb', '-gen', V2, *(['-dim', dim] if VTYPE == 'binary' else []))
say('export equal', vectors=bool((np.load(WORK+'/o.npy') == W[order]).all()), rows=[json.loads(l) for l in open(WORK+'/o.jsonl')] == [rows[i] for i in order])
json.dump({'id': ID, 'gens': [V1, V2, V3, V4]}, open(WORK+'/ids.json', 'w'))
