#!/usr/bin/env python3
"""DF253: sparse vectors, before deciding whether the engine needs more for them. Needs numpy, scipy. sparse.py docword.X.txt.gz [ROWS]
Word counts (UCI bag of words) by cosine; questions are other documents, held out. What blocks as 16zz10 has them cost (gaps as varints, counts as bytes), what Elias-Fano lists cost, the same after
deflate; an inverted index with weights of 8 bits rounded up, which bound every product surely: how many rows a question adds up, and how many it has to measure to miss nothing."""
import sys, gzip, zlib, numpy as np, scipy.sparse as sp, time, io
name = sys.argv[1].split('/')[-1]; most = int(sys.argv[2]) if len(sys.argv) > 2 else 10**9
f = gzip.open(sys.argv[1]); D, W, Z = (int(f.readline()) for _ in range(3)); part = []; have = 0
while True:
    b = f.read(64 << 20) 
    if not b: break
    b += f.readline(); a = np.array(b.split(), dtype=np.int64).reshape(-1, 3); part.append(a)
    if a[-1, 0] > most + 200: break
a = np.concatenate(part); a = a[a[:, 0] <= most + 200]
ids, r = np.unique(a[:, 0], return_inverse=True); X = sp.csr_matrix((a[:, 2].astype('f4'), (r, a[:, 1] - 1)), shape=(len(ids), W)); X.sort_indices()
Q, X = X[-200:], X[:-200]; n = X.shape[0]; nnz = X.nnz
def varints(x): return int((1 + (x >= 128) + (x >= 1 << 14) + (x >= 1 << 21)).sum())
def vbytes(x):
    out = np.zeros((len(x), 4), 'u1'); k = 1 + (x >= 128) + (x >= 1 << 14) + (x >= 1 << 21)
    for i in range(4): out[:, i] = (x >> (7 * i)) & 127 | ((k > i + 1) * 128)
    return out[np.arange(4)[None] < k[:, None]].tobytes()
def ef(l, u): # bits of an Elias-Fano list of l numbers below u
    return 0 if l == 0 else l * max(0, int(np.log2(u / l)) if u > l else 0) + l + (u >> (max(0, int(np.log2(u / l)) if u > l else 0))) + 1
def efbytes(x, u):
    l = len(x); low = max(0, int(np.log2(u / l))) if u > l else 0; hi = np.zeros(l + (u >> low) + 1, 'u1'); hi[(x >> low) + np.arange(l)] = 1
    lo = ((x[:, None] >> np.arange(low)) & 1).astype('u1').ravel(); return np.packbits(lo).tobytes() + np.packbits(hi).tobytes()
gaps = np.diff(X.indices, prepend=0); start = X.indptr[:-1]; full = np.diff(X.indptr) > 0; gaps[start[full]] = X.indices[start[full]] + 1; gaps = np.maximum(gaps - 1, 0)
raw = vbytes(gaps); cnt = np.minimum(X.data, 255).astype('u1').tobytes()
s = range(0, n, max(1, n // 2000)); e = b''.join(efbytes(X.indices[X.indptr[i]:X.indptr[i + 1]], W) for i in s if X.indptr[i + 1] > X.indptr[i]); sub = sum(X.indptr[i + 1] - X.indptr[i] for i in s)
z = lambda b: len(zlib.compress(b, 6))
print(f"{name}: {n} rows, {nnz / n:.0f} elements each of {W}; bytes an element: u32+f32 8.00; gaps as varints {len(raw) / nnz:.2f}, deflated {z(raw) / nnz:.2f}; Elias-Fano {len(e) / sub:.2f}, deflated {z(e) / sub:.2f}; counts {z(cnt) / nnz:.2f} deflated")
L = np.sqrt(np.asarray(X.multiply(X).sum(1)).ravel()); N = sp.diags(1 / np.maximum(L, 1e-30)) @ X; C = N.tocsc(); lq = np.sqrt(np.asarray(Q.multiply(Q).sum(1)).ravel()); Qn = (sp.diags(1 / np.maximum(lq, 1e-30)) @ Q).tocsr()
g = np.diff(C.indices, prepend=0); st = C.indptr[:-1]; fl = np.diff(C.indptr) > 0; g[st[fl]] = C.indices[st[fl]] + 1; post = vbytes(np.maximum(g - 1, 0))
mx = np.zeros(W); mx[fl] = np.maximum.reduceat(C.data, st[fl]); mxn = np.repeat(mx, np.diff(C.indptr)); step = mxn / 255; up = np.ceil(C.data / np.maximum(step, 1e-30) - 1e-6) * step
U = sp.csc_matrix((up.astype('f8'), C.indices, C.indptr), shape=C.shape); add = meas = 0; cut = 0; t = time.time()
for i in range(200):
    q = Qn[i]; j, w = q.indices, q.data
    if not len(j): continue
    true = C[:, j] @ w; bound = U[:, j] @ w; k = np.partition(-true, 9)[9]; add += int(np.diff(C.indptr)[j].sum()); meas += int((bound >= -k).sum())
    o = np.argsort(mx[j] * w); rest = np.cumsum((mx[j] * w)[o]); cut += int(np.diff(C.indptr)[j[o][rest >= -k]].sum())
print(f"  inverted: {(len(post) + nnz) / nnz:.2f} bytes an element more, {(z(post)) / nnz + 1:.2f} deflated; a question of {Q.nnz / 200:.0f} words adds {add / 200 / nnz:.1%} of all elements ({cut / 200 / nnz:.1%} if words that cannot matter wait, as MaxScore), and measures {meas / 200:.0f} rows of {n} to miss nothing")
