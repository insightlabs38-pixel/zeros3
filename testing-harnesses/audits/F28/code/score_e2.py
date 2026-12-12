#!/usr/bin/env python3
"""E2: joint representation x memory surface and the search-method comparison (frozen rules in FROZEN.md).
usage: score_e2.py TRAIN.jsonl HOLD.jsonl [seeds]"""
import json, sys, random, statistics as st, math
CPU = 0.04/3600; GBM = 0.08; GiB = 2**30
PROF = {'storage': (100, 365, 0), 'balanced': (1e5, 90, 0), 'latency': (1e7, 30, 1.5)}
AUTO = {'storage': '0.0625', 'balanced': '0.25', 'latency': 'off'}  # f28PlanRaw theta rounded up to the grid
TH = ['off', '0.0625', '0.25', '0.5']; CH = [0, 4, 8, 16, 24, 32]; MA = [0, 4, 8, 16]
CONF = [(t, c, m) for t in TH for c in CH for m in MA if c + m <= 32]
def load(p):
    rows = [json.loads(l) for l in open(p)]
    S = {}
    for r in rows:
        S.setdefault(r['plan'], {})[r['rep']] = r
    return S
def cost(r, p):
    ops, days, _ = PROF[p]
    n = ops * r['logical_bytes'] / GiB * days
    return CPU * (r['maint_cpu_s'] + r['cpu_us_per_op'] * 1e-6 * n) + GBM * r['alloc_after'] / GiB * days / 30
key = lambda c: f"{c[0]}:{c[1]}-{c[2]}"
def surface(S, p):
    """per config: mean cost, per-rep costs, feasible (mean p99 within factor of best mean p99)."""
    reps = sorted(next(iter(S.values())).keys())
    mp99 = {c: st.mean(S[key(c)][r]['p99_us'] for r in reps) for c in CONF}
    lim = PROF[p][2] * min(mp99.values()) if PROF[p][2] else math.inf
    out = {}
    for c in CONF:
        rc = [cost(S[key(c)][r], p) for r in reps]
        rok = [S[key(c)][r]['p99_us'] <= (PROF[p][2] * min(S[key(x)][r]['p99_us'] for x in CONF) if PROF[p][2] else math.inf) for r in reps]
        out[c] = {'mean': st.mean(rc), 'reps': rc, 'ok': mp99[c] <= lim, 'rok': rok}
    return out
def best(sf):
    return min((c for c in CONF if sf[c]['ok']), key=lambda c: sf[c]['mean'])
def regret(sf, c):
    b = sf[best(sf)]['mean']
    return (sf[c]['mean'] / b - 1) if sf[c]['ok'] else math.inf
class Eval:
    def __init__(self, sf, rng): self.sf, self.rng, self.n, self.obs = sf, rng, 0, {}
    def __call__(self, c):
        self.n += 1
        i = self.rng.randrange(len(self.sf[c]['reps']))
        v = self.sf[c]['reps'][i] if self.sf[c]['rok'][i] else math.inf
        self.obs.setdefault(c, []).append(v)
        return v
    def pick(self):
        return min(self.obs, key=lambda c: st.mean(self.obs[c]) if all(map(math.isfinite, self.obs[c])) else math.inf)
def m_random(ev, N, rng):
    for c in rng.sample(CONF, N): ev(c)
    return ev.pick()
def m_coord(ev, N, rng):
    cur = ('0.25', 16, 16); ev(cur)
    dims = [0, 1, 2]
    while ev.n < N:
        before = ev.n  # post-freeze fix: stop when a full pass finds no unevaluated neighbour (was an endless loop)
        for d in dims:
            vals = [TH, CH, MA][d]
            for v in vals:
                c = list(cur); c[d] = v; c = tuple(c)
                if c[1] + c[2] > 32 or c in ev.obs: continue
                if ev.n >= N: break
                ev(c)
            cur = ev.pick()
        if ev.n == before: break
    return ev.pick()
def m_halving(ev, N, rng):
    n0 = max(2, N // 2); cand = rng.sample(CONF, n0)
    while ev.n < N and len(cand) > 1:
        for c in cand:
            if ev.n >= N: break
            ev(c)
        cand = sorted(cand, key=lambda c: st.mean(ev.obs[c]) if c in ev.obs and all(map(math.isfinite, ev.obs[c])) else math.inf)[:max(1, len(cand) // 2)]
    return cand[0]
def m_model(p):
    return (AUTO[p], 32, 0)
def m_model_local(ev, N, rng, p):
    t = AUTO[p]
    for c in [(t, 32, 0), (t, 24, 8), (t, 16, 16), (t, 24, 0), (t, 16, 0), (t, 8, 0)][:N]: ev(c)
    return ev.pick()
def main():
    T, H = load(sys.argv[1]), load(sys.argv[2]); seeds = int(sys.argv[3]) if len(sys.argv) > 3 else 500
    for p in PROF:
        ts, hs = surface(T, p), surface(H, p)
        bt, bh = best(ts), best(hs)
        print(f"\n[{p}] train optimum {key(bt)}  hold optimum {key(bh)}")
        top = sorted((c for c in CONF if hs[c]['ok']), key=lambda c: hs[c]['mean'])[:5]
        print('  hold top5: ' + ', '.join(f"{key(c)} +{regret(hs, c)*100:.1f}%" for c in top))
        fixed = {'default-feasible 0.25:16-16': ('0.25', 16, 16), 'calibrated model (0 evals)': m_model(p), 'exhaustive train oracle (240 evals)': bt}
        for n, c in fixed.items():
            print(f"  {n:38} -> {key(c):14} train regret {regret(ts, c)*100:7.2f}%  hold regret {regret(hs, c)*100:7.2f}%")
        for N in (6, 12, 24):
            for name, f in [('random', m_random), ('coordinate', m_coord), ('halving', m_halving), ('model+local', None)]:
                rt, rh = [], []
                for sd in range(seeds):
                    rng = random.Random(sd); ev = Eval(ts, rng)
                    c = m_model_local(ev, N, rng, p) if f is None else f(ev, N, rng)
                    rt.append(regret(ts, c)); rh.append(regret(hs, c))
                fin = [x for x in rh if math.isfinite(x)]
                q = lambda v, k: sorted(v)[int(k * (len(v) - 1))] if v else float('nan')
                print(f"  {name:12} N={N:2}  hold regret median {q(rh,.5)*100:7.2f}%  p90 {q(rh,.9)*100:8.2f}%  infeasible {sum(1 for x in rh if not math.isfinite(x))/len(rh)*100:4.1f}%  (train median {q(rt,.5)*100:6.2f}%)")
    # A/A twin and default reference (hold and train).
    for nm, S in [('train', T), ('hold', H)]:
        a, b = S.get('def:16-0'), S.get('0.25:16-0')
        if a and b:
            for k in ['ops_per_s', 'cpu_us_per_op', 'p99_us', 'alloc_after', 'maint_cpu_s']:
                d = [abs(a[i][k] - b[i][k]) / ((a[i][k] + b[i][k]) / 2) for i in a]
                print(f"A/A {nm} def:16-0 vs 0.25:16-0 {k:14} median {st.median(d)*100:5.1f}%  max {max(d)*100:5.1f}%")
        if 'default' in S:
            for p in PROF:
                sf = surface(S, p); r = S['default']
                print(f"{nm} default (32/32, over budget) {p:9} cost vs feasible optimum: {st.mean(cost(r[i], p) for i in r)/sf[best(sf)]['mean']*100-100:+.1f}%")
main()
