#!/usr/bin/env python3
"""SYNTHETIC adverse control for F48 (labelled synthetic everywhere): version directories of
high-entropy objects (log-normal sizes, median 256 KiB, cap 4 MiB) and many small text objects, with
per-version churn (modify 10%, delete 3%, add 5%). Seeded; usage: gen_syn.py OUT N SEED"""
import math, os, random, shutil, sys
out, n, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
r = random.Random(seed)
words = [''.join(r.choice('abcdefghijklmnopqrstuvwxyz') for _ in range(r.randint(3, 10))) for _ in range(2000)]
def big():
    sz = max(1, min(int(262144 * math.exp(1.2 * r.gauss(0, 1))), 4 << 20))
    return r.randbytes(sz)
def small():
    return (' '.join(r.choice(words) for _ in range(r.randint(20, 600)))).encode()
cur = {}
nid = 0
def add(kind):
    global nid
    k = ('big' if kind else 'sml') + '%06d' % nid
    nid += 1
    cur[k] = big() if kind else small()
for _ in range(240):
    add(True)
for _ in range(2400):
    add(False)
for v in range(n):
    if v:
        for k in sorted(cur):
            x = r.random()
            if x < 0.03:
                del cur[k]
            elif x < 0.13:
                b = bytearray(cur[k])
                w = min(len(b), r.randint(1, 1 << 16))
                at = r.randint(0, len(b) - w)
                b[at:at + w] = r.randbytes(w) if k.startswith('big') else small()[:w].ljust(w, b' ')
                cur[k] = bytes(b)
        for _ in range(12):
            add(True)
        for _ in range(120):
            add(False)
    d = os.path.join(out, '%02d' % v)
    os.makedirs(d, exist_ok=True)
    for k, b in cur.items():
        open(os.path.join(d, k), 'wb').write(b)
