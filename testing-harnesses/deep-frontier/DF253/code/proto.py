#!/usr/bin/env python3
"""DF253: which compact code routes best, before the engine was written. Needs numpy, faiss. proto.py PREFIX l2|cos|ip [THREADS]
PREFIX.base / .query as DF249's data.py writes them: rows to train and code, and other rows as questions. Every code ranks ALL rows (no cells missed), so the
figures are of the codes alone; `cells` is what probing loses. share@R: of the true 10 nearest, those among the R best estimates."""
import sys, numpy as np, faiss, time
p, metric = sys.argv[1], sys.argv[2]; faiss.omp_set_num_threads(int(sys.argv[3]) if len(sys.argv) > 3 else 2)
def rd(p):
    b = open(p, 'rb').read(); n, d = np.frombuffer(b, '<u4', 2); return np.frombuffer(b, '<f4', offset=8).reshape(n, d).copy()
x, q = rd(p + '.base'), rd(p + '.query')[:200]; name = p.split('/')[-1]
if metric == 'cos': faiss.normalize_L2(x); faiss.normalize_L2(q)
n, d = x.shape; kind = faiss.METRIC_INNER_PRODUCT if metric == 'ip' else faiss.METRIC_L2
def exact(a, k=10):
    f = faiss.IndexFlat(d, kind); f.add(a); return f.search(q, k)
T = exact(x)[1]; RS = (10, 20, 50, 100, 200); rng = np.random.default_rng(7)
def show(what, bytes_, est, extra=''):  # est: smaller is nearer, queries x rows
    top = np.argpartition(est, RS[-1], axis=1)[:, :RS[-1]]; top = np.take_along_axis(top, np.argsort(np.take_along_axis(est, top, 1), axis=1), 1)
    print(f"{name:8} {what:34} {bytes_:7.1f} B", ' '.join('%.3f' % np.mean([len(set(a[:r]) & set(b)) / 10 for a, b in zip(top, T)]) for r in RS), extra, flush=True)
def kmeans(a, k, seed=7):
    c = faiss.Kmeans(d, k, niter=10, seed=seed, max_points_per_centroid=128); c.train(a); return c.centroids
def assign(a, c): f = faiss.IndexFlatL2(d); f.add(c); return f.search(a, 1)[1][:, 0]
P = np.linalg.qr(rng.normal(size=(d, d)))[0].astype('f4')
def asks(c): return ((q[:, None] - c[None]) ** 2).sum(-1) if len(c) * d < 4e6 else np.stack([((c - y) ** 2).sum(1) for y in q])
qx = (x @ q.T).T; true = -qx if metric == 'ip' else (q ** 2).sum(1)[:, None] + (x ** 2).sum(1)[None] - 2 * qx
def rabitq(c, a, bits, what):
    """residual of the cell's centre, rotated; levels -(2^b-1)..(2^b-1) odd; the estimate of <r,q-c> is <code,q-c><r,r>/<code,r>"""
    r = (x - c[a]) @ P; l = np.linalg.norm(r, axis=1); m = 2 ** bits
    if bits == 1: code = np.where(r >= 0, 1, -1).astype('f4')
    else:                          # the step that gives the best cosine, of a few
        best = np.full(n, -1.); code = np.zeros_like(r); top = np.abs(r).max(1) + 1e-30
        for s in np.linspace(.3, 1, 12):
            k = np.clip(np.floor(r / (s * top)[:, None] * (m / 2)), -m / 2, m / 2 - 1) * 2 + 1
            z = (k * r).sum(1) / np.linalg.norm(k, axis=1); w = z > best; best[w] = z[w]; code[w] = k[w]
    cr = (code * r).sum(1); f = np.where(cr > 0, l * l / np.maximum(cr, 1e-30), 0).astype('f4')
    cosv = np.where(l > 0, cr / np.maximum(l * np.linalg.norm(code, axis=1), 1e-30), 1)
    Q, Cc = q @ P, c @ P; CQ = code @ Q.T; cc = (code * Cc[a]).sum(1)
    ip = f * (CQ.T - cc)           # <r, q-c>
    qc = np.stack([((c - y) ** 2).sum(1) for y in q])[:, a]
    est = qc + (l * l)[None] - 2 * ip if metric != 'ip' else -((c @ q.T).T[:, a] + f * CQ.T)
    err = np.abs(est - true); slack = np.sqrt(np.maximum(1 - cosv ** 2, 0)) / np.maximum(cosv, 1e-9) * l
    lq = np.sqrt(qc) if metric != 'ip' else np.linalg.norm(q, axis=1)[:, None]; k = 2 if metric != 'ip' else 1
    out = {e: (err > k * slack[None] * lq * e / np.sqrt(d - 1)).mean() for e in (1.9, 3)}
    near = np.take_along_axis(err, T, 1) / np.maximum(np.take_along_axis(np.abs(true), T, 1), 1e-9)
    show(what, d * bits / 8 + 8, est, 'cos %.3f; off by more than 1.9, 3 deviations: %.1e %.1e; of true ones, relative error p50 %.3f p99 %.3f' % (cosv.mean(), out[1.9], out[3], np.median(near), np.quantile(near, .99)))
def adc(index, what, b): # a faiss index over residuals or not
    D, I = index.search(q, n); e = np.empty((len(q), n), 'f4'); np.put_along_axis(e, I, D if metric != 'ip' else -D, 1); show(what, b, e)
nl = int(4 * np.sqrt(n)); C = kmeans(x, nl); A = assign(x, C); one = x.mean(0, keepdims=True); zero = np.zeros(n, int)
cq = np.stack([((C - y) ** 2).sum(1) for y in q]) if metric != 'ip' else -(C @ q.T).T; order = cq.argsort(1).argsort(1)
print(name, metric, x.shape, 'cells', nl, 'share of the true 10 in the nearest 1 2 4 8 16 32 64 128 cells:', ' '.join('%.3f' % (np.take_along_axis(order, A[T], 1) < k).mean() for k in (1, 2, 4, 8, 16, 32, 64, 128)), 'rows in the largest', np.bincount(A).max(), 'mean', n // nl)
rabitq(one, zero, 1, 'rabitq 1 bit, one centre')
for b in (1, 2, 4): rabitq(C, A, b, f'rabitq {b} bit, cells')
def pq(m, bits, res, train, what, opq=False):
    i = faiss.index_factory(d, (f'OPQ{m},' if opq else '') + (f'IVF{nl},' if res else '') + f'PQ{m}' + ('x4' if bits == 4 else '') + 'np', kind)
    if res: (faiss.extract_index_ivf(i)).nprobe = nl
    i.train(train); i.add(x); adc(i, what, m * bits / 8 + 0)
m = next(k for k in range(max(1, d // 8), d + 1) if d % k == 0); m4 = next(k for k in range(max(1, d // 4), d + 1) if d % k == 0)
pq(m, 8, False, x, f'pq {m}x8'); pq(m, 8, True, x, f'pq {m}x8, cells'); pq(m4, 4, True, x, f'pq {m4}x4, cells')
if d <= 800: pq(m, 8, True, x, f'opq {m}x8, cells', True)
if metric != 'l2':                 # ScaNN's loss: the error along the row weighs more; coded by coordinate descent with pq's codebooks
    k = faiss.ProductQuantizer(d, m, 8); k.train(x); cb = faiss.vector_to_array(k.centroids).reshape(m, 256, d // m); code = k.compute_codes(x).astype(int)
    u = x / np.maximum(np.linalg.norm(x, axis=1, keepdims=True), 1e-30); eta = (d - 1) * .04 / (1 - .04); ds = d // m
    X = x.reshape(n, m, ds); U = u.reshape(n, m, ds); e = np.stack([cb[j][code[:, j]] for j in range(m)], 1) - X; par = (e * U).sum((1, 2))
    for _ in range(2):
        for j in range(m):
            par -= (e[:, j] * U[:, j]).sum(1); dd = (X[:, j] ** 2).sum(1)[:, None] - 2 * X[:, j] @ cb[j].T + (cb[j] ** 2).sum(1)[None]
            pp = par[:, None] + U[:, j] @ cb[j].T - (U[:, j] * X[:, j]).sum(1)[:, None]; b = (dd + (eta - 1) * pp ** 2).argmin(1); e[:, j] = cb[j][b] - X[:, j]; par += (e[:, j] * U[:, j]).sum(1)
    y = (X + e).reshape(n, d); show(f'pq {m}x8, anisotropic (codes only)', m, -(y @ q.T).T)
for s, b in (('SQ4', d / 2), ('SQ8', d)):
    i = faiss.index_factory(d, s, kind); i.train(x); i.add(x); adc(i, s.lower(), b)
# trained elsewhere: on the half of the rows nearest to one of them
half = x[np.argsort(((x - x[0]) ** 2).sum(1))[:n // 2]]; C = kmeans(half, nl); A = assign(x, C)
rabitq(C, A, 1, 'SHIFT rabitq 1 bit, cells'); pq(m, 8, True, half, f'SHIFT pq {m}x8, cells')
