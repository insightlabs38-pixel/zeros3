#!/usr/bin/env python3
"""E3 scoring (frozen rules, FROZEN.md): SLO GET p99 <= 3x the same rep's "none"; objective shortest maintenance wall
among feasible plans. A plan counts as feasible when it meets the SLO in every rep (strict) or most reps (majority).
usage: score_e3.py TRAIN.jsonl HOLD.jsonl"""
import json, sys, statistics as st
INC = {0.0: {'offline min(GOMAXPROCS,8)': 'w4d0', 'serve GOMAXPROCS/2': 'w2d0'},
       2.0: {'offline min(GOMAXPROCS,8)': 'w2d0', 'serve GOMAXPROCS/2': 'w1d0'},
       1.0: {'offline min(GOMAXPROCS,8)': 'w2d0', 'serve GOMAXPROCS/2': 'w1d0'}}  # GOMAXPROCS 4, 2, 2 (floor)
def score(path):
    R = [json.loads(l) for l in open(path)]
    for q in (0.0, 2.0, 1.0):
        rows = [r for r in R if abs(r['cpu_quota'] - q) < 1e-6]
        if not rows: continue
        S = {}
        for r in rows: S.setdefault(r['plan'], {})[r['rep']] = r
        reps = sorted(S['none'])
        print(f"\n[{path.split('/')[-1]} quota {q if q else 'none'}] none GET p99 per rep: " + ', '.join(f"{S['none'][i]['get_p99_us']:.0f}" for i in reps) + ' us')
        res = {}
        for p, v in sorted(S.items()):
            if p == 'none': continue
            ok = [v[i]['get_p99_us'] <= 3 * S['none'][i]['get_p99_us'] for i in reps if i in v]
            wall = st.median(v[i]['maint_wall_s'] for i in v); cpu = st.median(v[i]['maint_cpu_s'] for i in v)
            p99 = st.median(v[i]['get_p99_us'] for i in v); w = st.median(v[i]['workers'] for i in v)
            res[p] = (sum(ok), len(ok), wall, cpu, p99, w)
            print(f"  {p:6} workers {w:3.0f}  SLO ok {sum(ok)}/{len(ok)}  maint wall {wall:6.2f}s  cpu {cpu:5.2f}s  GET p99 {p99:7.0f}us  PUT p99 {st.median(v[i]['put_p99_us'] for i in v):7.0f}us")
        for mode, need in (('strict', lambda a, n: a == n), ('majority', lambda a, n: 2 * a > n)):
            feas = {p: x for p, x in res.items() if need(x[0], x[1])}
            if not feas:
                print(f"  {mode}: no plan feasible"); continue
            b = min(feas, key=lambda p: feas[p][2])
            line = f"  {mode}: best {b} ({feas[b][2]:.2f}s)"
            for n, p in list(INC[q].items()) + [('auto', 'auto')]:
                x = res.get(p)
                line += f"; {n} {p}: " + (f"+{(x[2]/feas[b][2]-1)*100:.0f}% wall" if p in feas else 'infeasible' if x else 'n/a')
            print(line)
for a in sys.argv[1:]: score(a)
