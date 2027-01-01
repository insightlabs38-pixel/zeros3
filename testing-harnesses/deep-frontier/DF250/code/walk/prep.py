# samples: NAME.f32 (n*d little-endian), NAME.tsv (key, category, unix day), NAME.q.f32, NAME.q.cat
import sys, json, gzip, numpy as np, os
which, out = sys.argv[1], sys.argv[2]
rng = np.random.default_rng(int(os.environ.get("SEED","250")))
if which == 'fm':
    d = sys.argv[3]
    im = lambda f: np.frombuffer(gzip.open(f'{d}/{f}').read(), np.uint8, offset=16).reshape(-1, 784)
    lb = lambda f: np.frombuffer(gzip.open(f'{d}/{f}').read(), np.uint8, offset=8)
    X, L, Q, QL = im('train-images-idx3-ubyte.gz'), lb('train-labels-idx1-ubyte.gz'), im('t10k-images-idx3-ubyte.gz'), lb('t10k-labels-idx1-ubyte.gz')
    X.astype('<f4').tofile(out + '.f32'); q = rng.choice(len(Q), 1000, replace=False); Q[q].astype('<f4').tofile(out + '.q.f32')
    ink = X.astype(np.uint32).sum(1) // 784  # mean ink, a property of the picture, in place of the day
    open(out + '.tsv', 'w').writelines(f'{i:05d}\tc{L[i]}\t{ink[i]}\n' for i in range(len(X)))
    open(out + '.q.cat', 'w').writelines(f'c{QL[i]}\n' for i in q)
else:
    d, n = sys.argv[3], int(sys.argv[4])
    V = np.load(f'{d}/vectors.npy', mmap_mode='r'); print(V.shape, V.dtype)
    pick = np.sort(rng.choice(len(V), n + 1000, replace=False)); isq = np.zeros(n + 1000, bool); isq[rng.choice(n + 1000, 1000, replace=False)] = True
    want = {int(p): k for k, p in enumerate(pick)}; meta = [None] * len(pick)
    from datetime import date
    with open(f'{d}/payloads.jsonl', 'rb') as f:
        for i, l in enumerate(f):
            k = want.get(i)
            if k is not None:
                j = json.loads(l); u = j.get('update_date') or '1970-01-01'
                day = u if isinstance(u, (int, float)) else (date.fromisoformat(u[:10]) - date(1970, 1, 1)).days
                meta[k] = (f'{i:07d}', j['categories'].split()[0], int(day))
    W = np.asarray(V[pick], '<f4'); W[~isq].tofile(out + '.f32'); W[isq].tofile(out + '.q.f32')
    open(out + '.tsv', 'w').writelines('%s\t%s\t%d\n' % m for m, q in zip(meta, isq) if not q)
    open(out + '.q.cat', 'w').writelines(m[1] + '\n' for m, q in zip(meta, isq) if q)
