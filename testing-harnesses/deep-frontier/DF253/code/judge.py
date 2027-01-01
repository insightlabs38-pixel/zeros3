#!/usr/bin/env python3
"""judge.py ZEROS3 PREFIX l2sq|cosine WORK: the released command alone on real vectors (PREFIX.base, .query of DF249's data.py), and Faiss as the judge:
distances and order of every answer, recall of what is not complete, and Faiss' own IVF indexes with as many cells looked into. Needs numpy, faiss."""
import sys, json, subprocess, os, shutil, time, numpy as np, faiss
z, p, metric, w = sys.argv[1:5]; shutil.rmtree(w, ignore_errors=True); os.makedirs(w)
def rd(p):
    b = open(p, 'rb').read(); n, d = np.frombuffer(b, '<u4', 2); return np.frombuffer(b, '<f4', offset=8).reshape(n, d).copy()
x, q = rd(p + '.base'), rd(p + '.query')[:200]; n, d = x.shape; name = p.split('/')[-1]; faiss.omp_set_num_threads(4)
np.save(w + '/x.npy', x); np.save(w + '/q.npy', q)
open(w + '/r.csv', 'w').write('id,g\n' + ''.join(f'{i},{i * 7919 % 100}\n' for i in range(n)))
json.dump({"key": ["id"], "fields": [{"name": "id", "type": "int64"}, {"name": "g", "type": "int64"}, {"name": "v", "type": f"vector(float32,{d})"}]}, open(w + '/s.json', 'w'))
def run(*a):
    t = time.time(); r = subprocess.run([z, *a[:2], '-store', w + '/S', *a[2:]], capture_output=True, text=True)
    if r.returncode: sys.exit(r.stderr)
    return r.stdout, r.stderr, time.time() - t
id = json.loads(run('typed', 'create', w + '/s.json')[0])['id']; run('vectors', 'load', id, w + '/r.csv', '-vectors', w + '/x.npy', '-field', 'v')
o, _, t = run('vectors', 'index-build', id, '-field', 'v', '-kind', 'quant', '-metric', metric); ix = json.loads(o); cells = ix['quant']['state']['cells']
print(f"{name}: {n} x {d} {metric}; index-build with its measurement {t:.1f} s, {ix['bytes'] / 1e6:.1f} MB, {cells} cells; measured:", ', '.join(f"{r['effort']}: {r['recall']:.3f}" for r in ix['recall']))
a, b = (x, q) if metric == 'l2sq' else (x / np.linalg.norm(x, axis=1, keepdims=True), q / np.linalg.norm(q, axis=1, keepdims=True))
X, Y = x.astype('f8'), q.astype('f8')
def dist(i, rows):
    v = X[rows]; return ((v - Y[i]) ** 2).sum(1) if metric == 'l2sq' else 1 - v @ Y[i] / np.linalg.norm(v, axis=1) / np.linalg.norm(Y[i])
def judge(label, *opt, keep=None):
    o, e, t = run('vectors', 'query', id, '-field', 'v', '-vectors', w + '/q.npy', '-metric', metric, '-k', '10', '-select', 'g', *opt); got = [[] for _ in q]; off = 0
    for l in o.splitlines():
        r = json.loads(l); got[r['query']].append((r['distance'], r['key'][0])); off = max(off, 0)
    rows = np.arange(n) if keep is None else np.flatnonzero(keep); f = faiss.IndexFlatL2(d); f.add(a[rows]); T = rows[f.search(b, 20)[1]]; hit = 0
    for i, g in enumerate(got):
        r = np.array([k for _, k in g]); D = np.array([v for v, _ in g]); off = max(off, np.abs(dist(i, r) - D).max() / max(1e-9, D.max())); assert len(set(r)) == 10 and (np.diff(D) >= 0).all() and (keep is None or keep[r].all())
        hit += (D <= np.sort(dist(i, T[i]))[9] * (1 + 1e-9)).sum()
    st = json.loads(e.strip().splitlines()[-1]); st = st.get('stats', st)
    print(f"  {label:26} recall@10 {hit / 10 / len(q):.4f}, mode {st['mode']}, complete {st['complete']}, effort {st.get('effort', '-')}, find {st['find_ms'] / len(q):.2f} ms a question, 4 cores; distances off by at most {off:.0e} of their size")
    assert not st['complete'] or hit == 10 * len(q)
judge('exact', '-mode', 'exact'); judge('approx, recall 0.95', '-mode', 'approx', '-recall', '0.95'); judge('auto')
for c in (16, 64): judge(f'approx, {c} cells', '-mode', 'approx', '-effort', str(c))
g = np.arange(n) * 7919 % 100
for m in (50, 10, 1): judge(f'approx, {m}% selected', '-mode', 'approx', '-effort', '64', '-where', json.dumps({"field": "g", "op": "lt", "value": m}), keep=g < m)
I = faiss.IndexFlatL2(d); I.add(a); T = I.search(b, 10)[1]
for s in (f'IVF{cells},Flat', f'IVF{cells},RaBitQ', f'RR{d},IVF{cells},RaBitQ', f'IVF{cells},PQ{next(m for m in range(max(1, d // 8), d + 1) if d % m == 0)}np'):
    f = faiss.index_factory(d, s); f.train(a); f.add(a); v = faiss.extract_index_ivf(f); out = []
    for c in (16, 64):
        v.nprobe = c; J = f.search(b, 100)[1]; out.append(f"{c} cells: {np.mean([len(set(u[:10]) & set(t)) / 10 for u, t in zip(J, T)]):.4f}, among its best 100 {np.mean([len(set(u) & set(t)) / 10 for u, t in zip(J, T)]):.4f}")
    print(f"  faiss {s:22}", '; '.join(out))
shutil.rmtree(w)
