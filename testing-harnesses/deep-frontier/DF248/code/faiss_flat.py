# DF248: Faiss IndexFlat (float32, SIMD) on the lab's rows: the fastest exact scan there is to compare with. faiss_flat.py IN
import sys, time, numpy as np, faiss
d = sys.argv[1]
for name, cos in (("sift", False), ("fashion", False), ("glove", True), ("dbpedia", True)):
    if name == "dbpedia": a = np.load(f"{d}/dbpedia.f32.npy"); q, a = a[-100:], a[:-100]
    else: a, q = np.load(f"{d}/{name}.train.npy"), np.load(f"{d}/{name}.test.npy")[:100]
    a = np.ascontiguousarray(a[:len(a) - 2000], np.float32).copy(); q = np.ascontiguousarray(q).copy()
    if cos: faiss.normalize_L2(a); faiss.normalize_L2(q)
    x = faiss.IndexFlatIP(a.shape[1]) if cos else faiss.IndexFlatL2(a.shape[1]); x.add(a)
    out = []
    for th in (1, 4):
        faiss.omp_set_num_threads(th); x.search(q[:5], 10); t = []
        for i in range(100): t0 = time.perf_counter(); x.search(q[i:i+1], 10); t.append(time.perf_counter() - t0)
        t0 = time.perf_counter(); x.search(q, 10); b = time.perf_counter() - t0
        out.append(f"{th} threads: p50 {1e3*np.median(t):.1f} ms, 100 together {1e3*b:.0f} ms")
    print(f"{name} {len(a)} x {a.shape[1]}, {a.nbytes>>20} MiB in memory: " + "; ".join(out), flush=True)
