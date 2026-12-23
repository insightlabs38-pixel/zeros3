#!/usr/bin/env python3
"""Repairable share of random damage by geometry, for the pack sizes of real stores. The model is exact: a set repairs
damage iff no row of slices has more than m damaged columns; ZSPAR1 iff no 8 MiB stripe has two damaged 1 MiB blocks.
usage: geometry.py SEEDS STORE...   (STORE: a directory with *.pack files below it)
Damage as F47: secN = N random 4 KiB pages over all pack bytes; burstK = K KiB contiguous, page aligned, in one pack
picked by size (F47 picked only packs of at least four bursts, which hides small packs)."""
import os, random, sys
P = 4096
def up(v, a=P): return -(-v // a) * a
def rs(S, k, m, sl, align):
    L = -(-S // k)
    if align: L = up(L)
    return dict(k=k, m=m, L=L, sl=sl)
def cost(S, g):
    def ns(n): return -(-n // g['sl'])
    k, m, L = g['k'], g['m'], g['L']
    cols = [max(0, min(L, S - j * L)) for j in range(k)]
    meta = 96 + 32 * (k + m + sum(ns(c) for c in cols) + m * ns(min(L, S)))
    return up(2 * meta + 12 + m * min(L, S))
def adaptive(col, kmax, sl, m=2):
    def f(S):
        best = None
        for k in range(1, max(1, min(kmax, max(m, S // col))) + 1):
            g = rs(S, k, m, sl, True); c = cost(S, g)
            if best is None or c < best[0]: best = (c, g)
        return best[1], best[0]
    return f
def fixed(k, m, sl):
    def f(S):
        g = rs(S, k, m, sl, False); return g, cost(S, g)
    return f
def zspar(S):
    full, tail = divmod(S, 8 << 20)
    return 'z', up(80 + full * ((1 << 20) + 256) + -(-tail >> 20) * 32 + min(tail, 1 << 20))
SCHEMES = {'ZSPAR1': zspar, 'F47 8+1 s64': fixed(8, 1, 65536), 'F47 8+2 s64': fixed(8, 2, 65536), 'F47 4+2 s64': fixed(4, 2, 65536)}
for col in (256, 512):
    for kmax in (8, 16):
        for sl in ((16, 64) if kmax == 16 else (16,)):
            SCHEMES[f'c{col} k<={kmax} s{sl}'] = adaptive(col << 10, kmax, sl << 10)
SCHEMES['c512 k<=16 s16 m1'] = adaptive(512 << 10, 16, 16384, 1)
def ok(S, g, pages):
    bad = {}
    if g == 'z':
        seen = {}
        for p in pages:
            for b in {p >> 20, min(p + P, S) - 1 >> 20}:
                if seen.setdefault(b // 8, b) != b: return False
        return True
    for p in pages:
        for x in (p, min(p + P, S) - 1):
            j, o = divmod(x, g['L'])
            row = bad.setdefault(o // g['sl'], set()); row.add(j)
            if len(row) > g['m']: return False
    return True
def main():
    seeds = int(sys.argv[1])
    DAMAGE = ['sec8', 'sec32', 'sec128', 'burst64', 'burst256', 'burst1024', 'burst256x2']
    for store in sys.argv[2:]:
        sizes = sorted(os.path.getsize(os.path.join(d, f)) for d, _, fs in os.walk(store) for f in fs if f.endswith('.pack'))
        tot = sum(sizes)
        print(f'## {store.rstrip("/").split("/")[-1 if not store.rstrip("/").endswith("store") else -2]}: {len(sizes)} packs, {tot} bytes, median {sizes[len(sizes)//2]}')
        print('| geometry | allocated / pack bytes | ' + ' | '.join(DAMAGE) + ' |\n|' + '---|' * (2 + len(DAMAGE)))
        hits = {}
        for d in DAMAGE:
            rnd = random.Random(141)
            hits[d] = []
            for _ in range(seeds):
                h = {}
                if d.startswith('sec'):
                    for _ in range(int(d[3:])):
                        x = rnd.randrange(tot)
                        for i, s in enumerate(sizes):
                            if x < s: break
                            x -= s
                        h.setdefault(i, set()).add(x // P * P)
                else:
                    n, times = (d[5:].split('x') + ['1'])[:2]
                    n = int(n) << 10
                    i = rnd.choices(range(len(sizes)), sizes)[0]; s = sizes[i]
                    for _ in range(int(times)):
                        off = rnd.randrange(0, max(1, s - n)) // P * P
                        h.setdefault(i, set()).update(range(off, min(s, off + n), P))
                hits[d].append(h)
        for name, f in SCHEMES.items():
            gs = [f(s) for s in sizes]
            row = [sum(all(ok(sizes[i], gs[i][0], pg) for i, pg in h.items()) for h in hits[d]) / seeds for d in DAMAGE]
            print(f'| {name} | {sum(c for _, c in gs) / tot:.3f} | ' + ' | '.join(f'{x:.3f}' for x in row) + ' |')

if __name__ == '__main__': main()
