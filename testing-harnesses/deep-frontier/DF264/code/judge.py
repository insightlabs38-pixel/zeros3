"""judge.py EDGES OUT: SciPy and NetworkX on a whole graph (lines "from to weight") against what TestDF264Run wrote to OUT. Components and levels by digest of all rows, distances and ranks by their differences."""
import sys, time, numpy as np, scipy.sparse as sp, scipy.sparse.csgraph as cg
E = np.loadtxt(sys.argv[1], dtype=np.int64); O = sys.argv[2]
V, ix = np.unique(E[:, :2], return_inverse=True); ix = ix.reshape(-1, 2); n = len(V)
A = sp.csr_array((np.ones(len(E)), (ix[:, 0], ix[:, 1])), shape=(n, n))  # parallel edges add up
def least(c):
    m = np.full(c.max() + 1, n); np.minimum.at(m, c, np.arange(n)); return V[m[c]]
def got(name, typ=float):
    l = np.loadtxt(f'{O}/{name}', dtype=[('v', np.int64), ('x', np.float64)]); return l['v'], l['x']
def say(name, ok, more=''): print(f'{name:16s} {"equal" if ok else "DIFFERENT"} {more}')
for kind in ('weak', 'strong'):
    t = time.time(); k, c = cg.connected_components(A, directed=True, connection=kind); t = time.time() - t
    v, x = got(kind); say(kind, np.array_equal(v, V) and np.array_equal(x, least(c)), f'{k} components; SciPy {t*1000:.0f} ms')
s = int(np.searchsorted(V, 0))
d = cg.dijkstra(A, indices=s, unweighted=True); v, x = got('levels')
say('levels', np.array_equal(v, V[np.isfinite(d)]) and np.array_equal(x, d[np.isfinite(d)]), f'{np.isfinite(d).sum()} reached')
o = np.lexsort((E[:, 2], ix[:, 1], ix[:, 0])); i, w = ix[o], E[o, 2]
first = np.r_[True, (i[1:] != i[:-1]).any(axis=1)]  # the least of parallel ones
t = time.time(); d = cg.dijkstra(sp.csr_array((w[first].astype(float), (i[first, 0], i[first, 1])), shape=(n, n)), indices=s); t = time.time() - t
v, x = got('dist'); say('distances', np.array_equal(v, V[np.isfinite(d)]) and np.array_equal(x, d[np.isfinite(d)]), f'SciPy {t*1000:.0f} ms')
def rank(M, a=.85):
    out = np.asarray(M.sum(axis=1)).ravel(); inv = np.divide(1, out, out=np.zeros(n), where=out > 0); P = (sp.dia_array((inv[None, :], [0]), shape=(n, n)) @ M).T.tocsr()
    x = np.full(n, 1 / n); k = 0; t = time.time()
    while True:
        y = a * (P @ x + x[out == 0].sum() / n) + (1 - a) / n; e = np.abs(y - x).sum(); x = y; k += 1
        if e < 1e-14 or k > 400: return x, k, (time.time() - t) / k
W = sp.csr_array((E[:, 2].astype(float), (ix[:, 0], ix[:, 1])), shape=(n, n))
for name, M in (('rank', A), ('rank-w', W)):
    y, k, t = rank(M); v, x = got(name); say(name, np.array_equal(v, V) and np.abs(x - y).sum() <= 1e-6, f'{np.abs(x - y).sum():.3g} apart; sum 1{x.sum()-1:+.1g}; SciPy {t*1000:.0f} ms a step, one thread')
