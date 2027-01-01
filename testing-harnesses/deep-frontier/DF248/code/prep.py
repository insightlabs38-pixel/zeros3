# DF248: source files -> .npy (base, queries, published neighbours) and CSR (.npz) for the lab.
import sys, gzip, numpy as np, h5py, pyarrow.parquet as pq, hashlib, os
src, out = sys.argv[1], sys.argv[2]
os.makedirs(out, exist_ok=True)
for n, s in (("sift-128-euclidean","sift"),("glove-100-angular","glove"),("fashion-mnist-784-euclidean","fashion")):
    with h5py.File(f"{src}/{n}.hdf5") as f:
        for k in ("train","test","neighbors","distances"):
            a = f[k][:]
            np.save(f"{out}/{s}.{k}.npy", a); print(s, k, a.shape, a.dtype)
t = pq.read_table(f"{src}/dbpedia0.parquet")
print(t.schema)
e = np.stack(t["openai"].to_numpy(zero_copy_only=False)).astype(np.float64)
print("dbpedia", e.shape, "float32-exact share", float((e.astype(np.float32).astype(np.float64)==e).mean()))
np.save(f"{out}/dbpedia.f64.npy", e); np.save(f"{out}/dbpedia.f32.npy", e.astype(np.float32))
with open(f"{out}/dbpedia.meta.tsv","w") as w:
    for a,b in zip(t["_id"].to_pylist(), t["title"].to_pylist()): w.write(a.replace("\t"," ")+"\t"+b.replace("\t"," ").replace("\n"," ")+"\n")
for n in ("kos","nips"):
    with gzip.open(f"{src}/docword.{n}.txt.gz","rt") as f:
        d,w,z = (int(f.readline()) for _ in range(3))
        a = np.loadtxt(f, dtype=np.int64)
    assert len(a)==z
    o = np.lexsort((a[:,1],a[:,0])); a=a[o]
    ptr = np.zeros(d+1, np.int64); np.add.at(ptr, a[:,0], 1); ptr = np.cumsum(ptr)
    np.savez(f"{out}/{n}.npz", indptr=ptr, indices=(a[:,1]-1).astype(np.int32), data=a[:,2].astype(np.float32), shape=np.array([d,w]), format=np.array(b"csr"))
    print(n, d, w, z, "empty", int((np.diff(ptr)==0).sum()))
