#!/usr/bin/env python3
"""Score E1 (deferred-compression admission) rows by the frozen prices/profiles. usage: score_e1.py ROWS.jsonl"""
import json, sys, statistics as st
CPU = 0.04/3600; GBM = 0.08; GiB = 2**30
PROF = {'storage': (100, 365, 0), 'balanced': (1e5, 90, 0), 'latency': (1e7, 30, 1.5)}
rows = [json.loads(l) for l in open(sys.argv[1])]
reps = sorted({r['rep'] for r in rows}); plans = []
for r in rows:
    if r['plan'] not in plans: plans.append(r['plan'])
def cost(r, p):
    ops, days, _ = PROF[p]
    n = ops * r['logical_bytes'] / GiB * days
    return CPU * (r['maint_cpu_s'] + r['range_cpu_us_per_op'] * 1e-6 * n) + GBM * r['alloc_after'] / GiB * days / 30
out = {}
for p in PROF:
    reg = {pl: [] for pl in plans}; feas = {pl: 0 for pl in plans}; best = {}
    for rep in reps:
        R = {r['plan']: r for r in rows if r['rep'] == rep}
        lim = PROF[p][2] * R['off']['range_p99_us'] if PROF[p][2] else float('inf')
        ok = {pl: R[pl]['range_p99_us'] <= lim for pl in plans}
        c = {pl: cost(R[pl], p) for pl in plans}
        m = min(c[pl] for pl in plans if ok[pl])
        b = min((pl for pl in plans if ok[pl]), key=lambda pl: c[pl]); best[b] = best.get(b, 0) + 1
        for pl in plans:
            feas[pl] += ok[pl]
            reg[pl].append(c[pl] / m - 1 if ok[pl] else float('nan'))
    out[p] = {pl: (st.median([x for x in reg[pl] if x == x]) if any(x == x for x in reg[pl]) else None, feas[pl]) for pl in plans}
    print(f"\n[{p}] best per rep: {best}")
    for pl in plans:
        v = [x for x in reg[pl] if x == x]
        print(f"  {pl:14} feasible {feas[pl]}/{len(reps)}  median regret {st.median(v)*100 if v else float('nan'):7.2f}%  max {max(v)*100 if v else float('nan'):7.2f}%")
print('\nper-plan medians over reps:')
for pl in plans:
    R = [r for r in rows if r['plan'] == pl]
    f = lambda k: st.median(r[k] for r in R)
    print(f"  {pl:14} alloc {f('alloc_after')/2**20:6.1f} MiB  maint cpu {f('maint_cpu_s'):5.2f}s  range p50 {f('range_p50_us'):6.0f} p99 {f('range_p99_us'):6.0f} us  cpu/op {f('range_cpu_us_per_op'):6.0f} us  whole p50 {f('whole_p50_us'):6.0f}  declined {f('raw_declined'):4.0f}")
A = {r['rep']: r for r in rows if r['plan'] == 'def'}; B = {r['rep']: r for r in rows if r['plan'] == '0.25'}
if A and B:
    for k in ['alloc_after', 'maint_cpu_s', 'range_p50_us', 'range_p99_us', 'range_cpu_us_per_op']:
        d = [abs(A[i][k] - B[i][k]) / max(1e-9, (A[i][k] + B[i][k]) / 2) for i in A if i in B]
        print(f"A/A def vs 0.25 {k:22} median |diff| {st.median(d)*100:5.1f}%  max {max(d)*100:5.1f}%")
