#!/usr/bin/env python3
# genversions.py OUT FILES VERSIONS BIG: synthetic version directories OUT/v0..v{VERSIONS-1} for an authority
# store (DF87 lab tree:OUT). FILES text-like files of 8 KiB-1 MiB (word salad, compressible); BIG files of
# 40 MiB (above authWindowMin, windowed bodies). Each version edits a third of the files: a few insertions,
# deletions and overwrites. Deterministic (seed 88).
import os, random, sys
out, nfiles, nver, nbig = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])
r = random.Random(88)
words = [bytes(r.choice(b"abcdefghijklmnopqrstuvwxyz") for _ in range(r.randint(2, 9))) for _ in range(5000)]
def text(n):
    parts, size = [], 0
    while size < n:
        w = r.choice(words); parts.append(w); size += len(w) + 1
    return b" ".join(parts)[:n]
def edit(b):
    b = bytearray(b)
    for _ in range(r.randint(1, 6)):
        op, at = r.randrange(3), r.randrange(max(1, len(b)))
        if op == 0: b[at:at] = text(r.randint(10, 4000))
        elif op == 1: del b[at:at + r.randint(10, 4000)]
        else: b[at:at + 500] = text(500)
    return bytes(b)
files = {f"d{i % 16:02d}/f{i:04d}.txt": text(r.randint(8 << 10, 1 << 20)) for i in range(nfiles)}
for i in range(nbig):
    files[f"big/b{i}.bin"] = text(40 << 20)
for v in range(nver):
    if v:
        for k in r.sample(sorted(files), max(1, len(files) // 3)):
            files[k] = edit(files[k])
    for k, b in files.items():
        p = os.path.join(out, f"v{v}", k); os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "wb").write(b)
