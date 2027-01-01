#!/usr/bin/env python3
"""Inputs of the lab and the prototype: files of u32 n, u32 dim, rows of float32, little-endian; PREFIX.base and PREFIX.query.
  data.py hdf5 FILE.hdf5 PREFIX N Q [nonzero]   a fixed random sample of an ann-benchmarks.com file (nonzero: without rows of zeros)
  data.py npy FILE.tgz PREFIX N Q               vectors.npy of a Qdrant set (dbpedia_openai_100K): rows and questions from it
  data.py synthetic DIR                         islands, dups, low
  data.py faiss PREFIX l2|cos|dot               faiss HNSW (M 16, efConstruction 100) on the same rows: recall and distances computed"""
import sys, io, numpy as np
def w(p, a):
    a = np.ascontiguousarray(a, dtype='<f4'); open(p, 'wb').write(np.array(a.shape, dtype='<u4').tobytes() + a.tobytes())
def rd(p):
    b = open(p, 'rb').read(); n, d = np.frombuffer(b, '<u4', 2); return np.frombuffer(b, '<f4', offset=8).reshape(n, d).copy()
def hdf5(src, out, n, q, *nz):
    import h5py
    f = h5py.File(src, 'r'); r = np.random.default_rng(7); b = f['train']; m = b.shape[0]
    b = b[:][np.sort(r.choice(m, min(int(n), m), replace=False))]; t = f['test'][:]; t = t[np.sort(r.choice(len(t), min(int(q), len(t)), replace=False))]
    if nz: b, t = (x[np.linalg.norm(x, axis=1) > 0] for x in (b, t))
    w(out + '.base', b); w(out + '.query', t)
def npy(src, out, n, q):
    import tarfile
    a = np.load(io.BytesIO(tarfile.open(src).extractfile('vectors.npy').read()), allow_pickle=False); n, q = int(n), int(q)
    p = np.random.default_rng(7).permutation(len(a)); w(out + '.query', a[np.sort(p[:q])]); w(out + '.base', a[np.sort(p[q:q + n])])
def synthetic(o):
    r = np.random.default_rng(3)
    c = r.normal(size=(300, 64)) * 100; s = r.pareto(1.2, 300) + .05; s = np.maximum(1, s / s.sum() * 50000).astype(int)
    k = np.repeat(np.arange(300), s); w(o + '/islands.base', c[k] + r.normal(size=(len(k), 64))); q = r.integers(0, 300, 500); w(o + '/islands.query', c[q] + r.normal(size=(500, 64)))
    b = r.normal(size=(40000, 32)); b[::2] = b[1:20:2][r.integers(0, 10, 20000)]; w(o + '/dups.base', b); w(o + '/dups.query', r.normal(size=(500, 32)))
    w(o + '/low.base', r.random((50000, 3))); w(o + '/low.query', r.random((500, 3)))
def faiss(p, m):
    import faiss
    x, q = rd(p + '.base'), rd(p + '.query')
    if m == 'cos': faiss.normalize_L2(x); faiss.normalize_L2(q)
    faiss.omp_set_num_threads(2); k = faiss.METRIC_INNER_PRODUCT if m == 'dot' else faiss.METRIC_L2
    f = faiss.IndexFlat(x.shape[1], k); f.add(x); _, I = f.search(q, 10)
    h = faiss.IndexHNSWFlat(x.shape[1], 16, k); h.hnsw.efConstruction = 100; h.add(x)
    for ef in (40, 80, 160):
        h.hnsw.efSearch = ef; faiss.cvar.hnsw_stats.reset(); _, i = h.search(q, 10)
        print(p.split('/')[-1], 'faiss HNSW ef', ef, 'recall@10 %.4f' % np.mean([len(set(a) & set(b)) / 10 for a, b in zip(i, I)]), 'distances', round(faiss.cvar.hnsw_stats.ndis / len(q)))
globals()[sys.argv[1]](*sys.argv[2:])
