#!/usr/bin/env python3
# h48 rules (FROZEN.md). usage: h48_rules.py OUTDIR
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
work = ['chunks_deleted', 'manifests_deleted', 'packs_retired', 'packs_written', 'bytes_reclaimed', 'live_chunks']
r2 = True
for f in fams:
    for r in reps:
        a, b = rows.get((f, 'base', r)), rows.get((f, 'cand', r))
        if a is None or b is None:
            print('R1 FAIL missing', f, r); ok = False; continue
        for x, y in zip(a, b):
            for w in work:
                if x[w] != y[w]:
                    print('R2 FAIL', f, r, 'epoch', x['epoch'], w, x[w], y[w]); r2 = False
print('R1 exactness (all runs PASS, oracle/reads/deep verify in harness):', 'PASS' if ok else 'FAIL')
print('R2 identical work per epoch:', 'PASS' if r2 else 'FAIL')
def tot(f, arm, col, pred):
    vals = []
    for r in reps:
        rs = rows.get((f, arm, r))
        if rs: vals.append(sum(float(x[col]) for x in rs if pred(x)))
    return statistics.median(vals)
sched = lambda x: x['kind'] == 'scheduled' and x['epoch'] != '0'
expl = lambda x: x['kind'] == 'explicit'
quiet = lambda x: x['epoch'] in ('3', '7', '11')
def mx(f, arm, col):
    return statistics.median([max(float(x[col]) for x in rows[(f, arm, r)]) for r in reps if (f, arm, r) in rows])
res = {}
r3 = []; r4 = True; r5 = True; r6 = True; r7 = []
for f in fams:
    c = tot(f, 'cand', 'cpu_ms', sched) / tot(f, 'base', 'cpu_ms', sched); r3.append(c)
    a = tot(f, 'cand', 'alloc_mib', sched) / tot(f, 'base', 'alloc_mib', sched)
    eb, ec = tot(f, 'base', 'cpu_ms', expl), tot(f, 'cand', 'cpu_ms', expl)
    hb, hc = mx(f, 'base', 'heap_mib'), mx(f, 'cand', 'heap_mib')
    q = tot(f, 'cand', 'cpu_ms', quiet) / tot(f, 'base', 'cpu_ms', quiet); r7.append(q)
    print(f'{f}: sched cpu {tot(f,"base","cpu_ms",sched):.0f} -> {tot(f,"cand","cpu_ms",sched):.0f} ms ({c:.3f}); alloc {a:.3f}; '
          f'explicit {eb:.0f} -> {ec:.0f} ms; heap max {hb:.0f} -> {hc:.0f} MiB; quiet cpu {q:.3f}')
    if c > 0.95: print('R3 FAIL each', f, c)
    if a > 0.80: r4 = False
    if ec > eb * 1.10 and ec - eb > 50: r5 = False
    if hc > hb * 1.30 and hc - hb > 64: r6 = False
g = math.exp(sum(map(math.log, r3)) / len(r3)); gq = math.exp(sum(map(math.log, r7)) / len(r7))
print(f'R3 scheduled CPU geomean {g:.3f} (<=0.85, each <=0.95):', 'PASS' if g <= 0.85 and max(r3) <= 0.95 else 'FAIL')
print('R4 scheduled alloc each <= 0.80:', 'PASS' if r4 else 'FAIL')
print('R5 explicit CPU each <= 1.10 or +50 ms:', 'PASS' if r5 else 'FAIL')
print('R6 max live heap each <= 1.30 or +64 MiB:', 'PASS' if r6 else 'FAIL')
print(f'R7 quiet-epoch CPU geomean {gq:.3f} (<=0.85):', 'PASS' if gq <= 0.85 else 'FAIL')
