#!/usr/bin/env python3
# h49 rules (FROZEN.md). usage: h49_rules.py OUTDIR
import sys, glob, os, statistics, math
out = sys.argv[1]
rows = {}
ok = True
for p in sorted(glob.glob(os.path.join(out, '*-r*.tsv'))):
    fam, arm, rep = os.path.basename(p)[:-4].rsplit('-', 2)
    txt = open(p).read().splitlines()
    if not txt or txt[-1] != 'PASS':
        print('R1 FAIL run', p, (txt or [''])[-1]); ok = False; continue
    hdr = None; recs = []
    for l in txt:
        f = l.split('\t')
        if f[0] == 'family': hdr = f; continue
        if hdr and len(f) == len(hdr): recs.append(dict(zip(hdr, f)))
    rows[(fam, arm, rep)] = recs
fams = sorted({k[0] for k in rows}); reps = sorted({k[2] for k in rows})
work = ['chunks_deleted', 'manifests_deleted', 'packs_retired', 'packs_written', 'live_chunks']
r2 = True
for f in fams:
    for r in reps:
        a, b = rows.get((f, 'base', r)), rows.get((f, 'cand', r))
        if a is None or b is None:
            print('R1 FAIL missing', f, r); ok = False; continue
        if len(a) != len(b):
            print('R2 FAIL row count', f, r); r2 = False
        for x, y in zip(a, b):
            for w in work:
                if x[w] != y[w]:
                    print('R2 FAIL', f, r, 'epoch', x['epoch'], w, x[w], y[w]); r2 = False
            # bytes_reclaimed varies run to run at identical decisions (the incumbent against itself, same seed:
            # 18 B at 48 MB in dev); exact decisions above, bytes within 0.001% or 4 KiB
            bx, by = int(x['bytes_reclaimed']), int(y['bytes_reclaimed'])
            if abs(bx - by) > max(4096, bx // 100000):
                print('R2 FAIL', f, r, 'epoch', x['epoch'], 'bytes_reclaimed', bx, by); r2 = False
print('R1 exactness (all runs PASS: full scan sound and graph == oracle after every pass, reads, reopen, verify -deep):', 'PASS' if ok else 'FAIL')
print('R2 identical work per epoch:', 'PASS' if r2 else 'FAIL')
low = lambda x: x['class'] == 'low'
sched = lambda x: x['kind'] == 'scheduled' and x['epoch'] != '0'
expl = lambda x: x['kind'] == 'explicit'
heavy = lambda x: x['class'] == 'heavy'
def tot(f, arm, col, pred):
    return statistics.median([sum(float(x[col]) for x in rows[(f, arm, r)] if pred(x)) for r in reps if (f, arm, r) in rows])
def mx(f, arm, col):
    return statistics.median([max(float(x[col]) for x in rows[(f, arm, r)]) for r in reps if (f, arm, r) in rows])
gm = lambda v: math.exp(sum(map(math.log, v)) / len(v))
r3 = []; r10 = True; r4 = True; r5 = True; r6 = True; r7 = True; r8 = True; r9 = True
for f in fams:
    c = tot(f, 'cand', 'cpu_ms', low) / tot(f, 'base', 'cpu_ms', low); r3.append(c)
    a = tot(f, 'cand', 'alloc_mib', low) / tot(f, 'base', 'alloc_mib', low)
    w = tot(f, 'cand', 'cpu_ms', sched) / tot(f, 'base', 'cpu_ms', sched)
    eb, ec = tot(f, 'base', 'cpu_ms', expl), tot(f, 'cand', 'cpu_ms', expl)
    h = tot(f, 'cand', 'cpu_ms', heavy) / tot(f, 'base', 'cpu_ms', heavy)
    hb, hc = mx(f, 'base', 'heap_mib'), mx(f, 'cand', 'heap_mib')
    lows = [x for r in reps if (f, 'cand', r) in rows for x in rows[(f, 'cand', r)] if low(x)]
    delta = sum(1 for x in lows if x['graph'] == 'delta') / max(1, len(lows))
    print(f'{f}: low cpu {tot(f,"base","cpu_ms",low):.0f} -> {tot(f,"cand","cpu_ms",low):.0f} ms ({c:.3f}); low alloc {a:.3f}; '
          f'all scheduled cpu {w:.3f}; explicit {eb:.0f} -> {ec:.0f} ms; heavy cpu {h:.3f}; heap max {hb:.0f} -> {hc:.0f} MiB; '
          f'delta marks {delta:.2f}')
    if c > 0.80: print('R3 FAIL each', f, c)
    if a > 0.70: r4 = False
    if w > 1.00: r5 = False
    if f == 'tiny' and c > 0.45: r10 = False
    if ec > eb * 1.10 and ec - eb > 50: r6 = False
    if h > 1.50: r7 = False
    if hc > hb * 1.30 and hc - hb > 64: r8 = False
    if delta < 0.90: r9 = False
g = gm(r3)
print(f'R3 low-change scheduled CPU geomean {g:.3f} (<=0.60, each <=0.80):', 'PASS' if g <= 0.60 and max(r3) <= 0.80 else 'FAIL')
print('R4 low-change scheduled alloc each <= 0.70:', 'PASS' if r4 else 'FAIL')
print('R5 all scheduled CPU (epochs 1-14, heavy included) each <= 1.00:', 'PASS' if r5 else 'FAIL')
print('R6 explicit CPU each <= 1.10 or +50 ms:', 'PASS' if r6 else 'FAIL')
print('R7 heavy epochs (restart, snapshot drop, bulk rewrite) CPU each <= 1.50:', 'PASS' if r7 else 'FAIL')
print('R8 max live heap each <= 1.30 or +64 MiB:', 'PASS' if r8 else 'FAIL')
print('R9 low-change candidate marks by delta >= 0.90 per family:', 'PASS' if r9 else 'FAIL')
print('R10 scale: tiny (150k objects) low-change scheduled CPU <= 0.45:', 'PASS' if r10 else 'FAIL')
