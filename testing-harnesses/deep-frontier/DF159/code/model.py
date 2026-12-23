#!/usr/bin/env python3
"""model.py SIZES_KiB...: what sets cost and survive for small packs, one device, parity beside the store (DF159). A model, not a measurement.
apart: a set per pack (DF141). copy: a second file of each pack. cohort: one set over the concatenation of the packs, which stay files of their own.
joined: one pack of all, one set. Damage: any 2 columns in every row of 16 KiB slices are repaired; a row with more loses the packs in it."""
import random, sys
PAGE, SL, COL, M, H = 4096, 16384, 512 << 10, 2, 32
up = lambda v, a=PAGE: (v + a - 1) // a * a
def alloc(size, k):
    L = up(-(-size // k)); cols = [max(0, min(L, size - j * L)) for j in range(k)] + [min(L, size)] * M
    n = sum(-(-c // SL) for c in cols); return up(2 * (64 + (k + M + n + 1) * H) + M * cols[0] + 12), L
def geom(size): return min((alloc(size, k) + (k,) for k in range(1, min(16, max(M, size // COL)) + 1)), key=lambda x: (x[0], x[2]))
def dead(size, runs):  # runs of damaged bytes in one protected string: is it lost?
    _, L, k = geom(size); rows = {}
    for lo, hi in runs:
        for s in range(lo // PAGE * PAGE // PAGE, -(-hi // PAGE)):
            off = s * PAGE; rows.setdefault(off % L // SL, set()).add(off // L)
    return any(len(c) > M for c in rows.values())
sizes = [int(x) << 10 for x in sys.argv[1:]]; tot = sum(sizes); r = random.Random(159)
def place():  # files one after another on the device, in some order
    order = list(range(len(sizes))); r.shuffle(order); at, pos = {}, 0
    for i in order: at[i] = pos; pos += up(sizes[i])
    return at, pos
start = [sum(up(x) for x in sizes[:i]) for i in range(len(sizes))]; whole = sum(map(up, sizes))
def lost(arm, dev, at):  # dev: damaged device runs
    if arm == 'joined': return dead(tot, [(a, min(b, tot)) for a, b in dev if a < tot])
    hit = {}
    for i, s in enumerate(sizes):
        for a, b in dev:
            lo, hi = max(a, at[i]) - at[i], min(b, at[i] + s) - at[i]
            if lo < hi: hit.setdefault(i, []).append((lo, hi))
    if arm == 'copy': return False if len(dev) < 2 else None
    if arm == 'apart': return any(dead(sizes[i], v) for i, v in hit.items())
    return dead(whole, [(start[i] + a, start[i] + b) for i, v in hit.items() for a, b in v])
cost = {'apart': sum(geom(s)[0] for s in sizes), 'copy': sum(map(up, sizes)), 'cohort': geom(whole)[0], 'joined': geom(tot)[0]}
def trial(kind):
    at, end = place(); run = 1008 << 10
    if kind == 'one run': a = r.randrange(0, max(1, end - run)) // PAGE * PAGE; return at, [(a, a + run)]
    if kind == 'two runs': return at, [(a, a + run) for a in (r.randrange(0, max(1, end - run)) // PAGE * PAGE for _ in '12')]
    if kind == 'one file < 1 MiB': i = r.choice([i for i, s in enumerate(sizes) if s < 1 << 20]); return at, [(at[i], at[i] + sizes[i])]
    n = [i for i, s in enumerate(sizes) if s < 1 << 20]; return at, [(at[i], at[i] + sizes[i]) for i in r.sample(n, min(3, len(n)))]
print(f"{len(sizes)} packs, {tot >> 10} KiB\narm      set KiB  share")
for a in cost: print(f"{a:8}{cost[a] >> 10:8}{cost[a] / tot:7.2f}")
print("share of 1500 trials repaired", *(['apart', 'cohort', 'joined']), sep='\t')
for kind in ('one run', 'two runs', 'one file < 1 MiB', 'three files < 1 MiB'):
    n = dict.fromkeys(('apart', 'cohort', 'joined'), 0)
    for _ in range(1500):
        at, dev = trial(kind)
        for a in n:
            if a == 'joined' and 'file' in kind: continue
            n[a] += not lost(a, dev, at)
    print(kind, *(f"{v / 1500:.3f}" if not ('file' in kind and a == 'joined') else 'no such file' for a, v in n.items()), sep='\t')
