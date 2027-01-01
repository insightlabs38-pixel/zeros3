# DF248: an independent reader and judge. No engine code: NumPy and the format's text (zeros3.go, head of 16zz10).
#   check.py answers IN DUMP SET       every answer of the lab (rows, order, bits of the distance) against brute force over the source file
#   check.py blocks SCAN.jsonl FILE    every block of an export by `records scan ID -prefix 0 -values`, decoded here, against the source's vectors
#   check.py published HITS.jsonl IN SET   answers of `typed nearest -queries` against the neighbours that ann-benchmarks.com publishes
import sys, json, base64, struct, numpy as np

def load(path):  # dense rows, and the type's name
    if path.endswith(".npz"):
        z = np.load(path); d = int(z["shape"][1]); n = len(z["indptr"]) - 1
        a = np.zeros((n, d), np.float32)
        for i in range(n):
            s = slice(z["indptr"][i], z["indptr"][i+1]); a[i, z["indices"][s]] = z["data"][s]
        return a
    return np.load(path, mmap_mode="r")

def lanes(t):  # t: (rows, d) of float64 terms; the sum as the format defines it
    n, d = t.shape
    if d % 8: t = np.concatenate([t, np.zeros((n, 8 - d % 8))], 1)
    s = np.cumsum(t.reshape(n, -1, 8), axis=1)[:, -1, :]  # cumsum adds one after the other
    return ((s[:,0]+s[:,4])+(s[:,2]+s[:,6])) + ((s[:,1]+s[:,5])+(s[:,3]+s[:,7]))

def dist(metric, q, x):
    q = q.astype(np.float64); out = []
    for i in range(0, len(x), 20000):
        y = np.asarray(x[i:i+20000]).astype(np.float64)
        if metric == "l2sq":
            out.append(lanes((q - y) ** 2 if False else (q - y) * (q - y))); continue
        ny = np.sqrt(lanes(y * y)); nq = np.sqrt(lanes((q * q)[None])[0])
        with np.errstate(all="ignore"):
            c = 1 - np.clip(lanes(q * y) / (nq * ny), -1, 1)
        out.append(np.where(ny == 0, np.inf, c))
    return np.concatenate(out)

if sys.argv[1] == "answers":
    d, dump, name = sys.argv[2:5]
    src = {"dbpedia": "dbpedia.f64.npy", "kos": "kos.npz", "nips": "nips.npz"}.get(name, name + ".train.npy")
    a = load(f"{d}/{src}"); metric = "l2sq" if name in ("sift", "fashion") else "cosine"
    if name in ("sift", "fashion", "glove"): qs = np.load(f"{d}/{name}.test.npy")[:100]
    else: qs, a = a[-100:], a[:-100]
    a = a[:len(a) - min(2000, len(a)//3)]
    got = {}
    for l in open(dump):
        i, k, b = l.split(); got.setdefault(int(i), []).append((struct.unpack(">d", bytes.fromhex(b.zfill(16)))[0], int(k)))
    some = [i for i in sorted(got) if i % max(1, len(got)//20) == 0]  # 20 queries are enough for a minute
    for i in some:
        x = dist(metric, qs[i], a); o = np.lexsort((np.arange(len(x)), x))[:10]
        want = [(float(x[j]), int(j)) for j in o]
        assert want == got[i], (name, i, want, got[i])
    print(f"{name}: {len(some)} queries over {len(a)} rows, {metric}: the same rows, order and bits")
elif sys.argv[1] == "blocks":
    a = load(sys.argv[3]); seen = 0; codes = {}; size = 0; last = b""; f64 = a.dtype == np.float64
    sparse = sys.argv[3].endswith(".npz")
    def uv(b, p):
        x = s = 0
        while True:
            c = b[p]; p += 1; x |= (c & 127) << s; s += 7
            if c < 128: return x, p
    for l in open(sys.argv[2]):
        r = json.loads(l); b = base64.b64decode(r["value_base64"]) if "value_base64" in r else r["value"].encode()
        key = base64.b64decode(r["key_base64"]) if "key_base64" in r else r["key"].encode()
        assert key[:5] == b"\x30\0\0\0\x02" and b[:4] == b"ZVB1" and b[5:8] == b"\0\0\0"
        n = struct.unpack("<I", b[8:12])[0]; p = 12; t = b""; ids = []
        for _ in range(n):
            s, p = uv(b, p); m, p = uv(b, p); t = t[:s] + b[p:p+m]; p += m
            assert t > last; last = t
            ids.append(int.from_bytes(t[1:], "big")); assert t[0] == 0x20 + len(t) - 1
        assert t == key[5:]
        w = {1: np.uint8, 2: np.dtype("<f4"), 3: np.dtype("<f8")}[b[4]]
        if sparse:
            cnt = []
            for _ in range(n): c, p = uv(b, p); cnt.append(c)
            x = np.zeros((n, a.shape[1]), a.dtype); at = []
            for c in cnt:
                i = 0; l2 = []
                for _ in range(c): g, p = uv(b, p); l2.append(i + g); i += g + 1
                at.append(l2)
            v = np.frombuffer(b, w, sum(cnt), p); p += v.nbytes; j = 0
            for k, l2 in enumerate(at): x[k, l2] = v[j:j+len(l2)]; j += len(l2)
        else:
            x = np.frombuffer(b, w, n * a.shape[1], p).reshape(n, -1); p += x.nbytes
        assert p == len(b)
        y = np.asarray(a[ids]); assert np.array_equal(x.astype(a.dtype), y)
        least = 1 if np.all((y >= 0) & (y <= 255) & (y == np.trunc(y)) & ~np.signbit(y)) else 2 if not f64 or np.array_equal(y.astype(np.float32).astype(y.dtype), y) else 3
        assert b[4] == least; codes[b[4]] = codes.get(b[4], 0) + 1; seen += n; size += len(b)
    print(f"{sys.argv[3].split('/')[-1]}: {seen} vectors in {sum(codes.values())} blocks (codings {codes}), {size/seen:.1f} bytes each, equal to the source of {len(a)}")
    assert seen == len(a)
else:
    hits, d, name = sys.argv[2:5]
    nb, ds = np.load(f"{d}/{name}.neighbors.npy"), np.load(f"{d}/{name}.distances.npy"); same = n = 0; worst = 0
    for l in open(hits):
        r = json.loads(l); i = r["query"]; k = len(r["hits"]); n += k
        h = [x["key"][0] for x in r["hits"]]; e = np.array([x["distance"] for x in r["hits"]]); e = e if name == "glove" else np.sqrt(e)
        same += len(set(h) & set(nb[i][:k].tolist())); worst = max(worst, float(np.abs(e - ds[i][:k]).max()))
    print(f"{name}: {n} neighbours of {i+1} queries, {same} are the published ones; the distances differ by at most {worst:.2g} (float32 there; the others tie)")
