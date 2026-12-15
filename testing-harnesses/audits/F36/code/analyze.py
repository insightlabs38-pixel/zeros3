#!/usr/bin/env python3
"""Score the F36 runs against FROZEN.md (H1-H6 and the A/A rule).

Usage: analyze.py scored.jsonl [aa.jsonl]   (F36_TAIL: tail weeks, default 26)
Cells are (workload, scenario); runs are summed over seeds per cell.
'Matched' cb arm: cb:<scenario>. R2std and R2IA have no cb arm of their own
(FROZEN.md lists six cb arms), so H3 is scored on the six scenarios that do,
and R2 cells are reported with the cb arm whose parameters are closest
(cb:S3std-region for R2std, cb:S3IA-region for R2IA) as an unscored check.
"""
import sys, os, json, collections
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import cost

TAIL = int(os.environ.get('F36_TAIL', '26'))
SC = list(cost.PRICES)
NEAR = {'R2std': 'cb:S3std-region', 'R2IA': 'cb:S3IA-region'}

def cells(runs, split):
    by = collections.defaultdict(lambda: collections.defaultdict(list))
    for (tag, wl, seed, arm), st in runs.items():
        if tag.startswith(split + ':'):
            by[tag.split(':', 1)[1]][arm].append(st)
    out = {}
    for w, arms in by.items():
        tot = {a: {n: sum(cost.price(s, cost.PRICES[n], tail=TAIL)['total'] for s in sts) for n in SC} for a, sts in arms.items()}
        best = {n: min(tot[a][n] for a in tot) for n in SC}
        out[w] = {a: {n: tot[a][n] / best[n] for n in SC} for a in tot}
        out[w]['_best'] = {n: min(tot, key=lambda a: tot[a][n]) for n in SC}
        out[w]['_tot'] = tot
    return out, by

def table(c, title):
    print(f"\n### {title} (cost / cheapest arm, tail {TAIL} weeks)\n")
    for w in sorted(c):
        print(f"\n{w}\n")
        print('| arm | ' + ' | '.join(SC) + ' |')
        print('|---|' + '---|' * len(SC))
        for a in sorted(k for k in c[w] if not k.startswith('_')):
            print(f'| {a} | ' + ' | '.join(f"{c[w][a][n]:.3f}" for n in SC) + ' |')

def main():
    runs, _ = cost.load([sys.argv[1]])
    dev, devby = cells(runs, 'dev')
    held, heldby = cells(runs, 'held')
    table(dev, 'Dev')
    table(held, 'Held-out')
    res = {}
    # H1
    h1 = {}
    for w in ('edit', 'churn'):
        for st in devby[w]['never']:
            h1[f'dev:{w}:seed{st[0]["Seed"]}'] = st[-1]['RemoteLiveBytes'] / max(1, st[-1]['RemoteBytes'])
    for st in heldby['fanout']['never']:
        h1[f'held:fanout:seed{st[0]["Seed"]}'] = st[-1]['RemoteLiveBytes'] / max(1, st[-1]['RemoteBytes'])
    # every DELETE in never removes a wholly dead object: an object deleted
    # between two steps must have had L == 0 at the earlier step
    bad = 0; dels = 0
    for (tag, wl, seed, arm), st in runs.items():
        if arm != 'never':
            continue
        for a, b in zip(st, st[1:]):
            now = {(o['K'], o['S']) for o in b.get('Objs') or []}
            for o in a.get('Objs') or []:
                if (o['K'], o['S']) not in now:
                    dels += 1
                    if o['L'] > 0:
                        bad += 1
    res['H1'] = dict(live_fraction=h1, deleted_objects=dels, deleted_with_live_bytes=bad,
                     pass_=all(v < 0.6 for v in h1.values()) and bad == 0)
    # H2
    zero = ('S3std-region', 'R2std', 'B2')
    n_zero = sum(1 for w in dev if all(dev[w]['pin'][n] <= 1.10 for n in zero))
    n_gir = sum(1 for w in dev if dev[w]['pin']['S3GIR-region'] >= 1.30)
    res['H2'] = dict(workloads=len(dev), within_1_10_zero_fee=n_zero, at_least_1_30_GIR=n_gir,
                     pin_zero=[(w, [round(dev[w]['pin'][n], 3) for n in zero]) for w in sorted(dev)],
                     pin_gir={w: round(dev[w]['pin']['S3GIR-region'], 3) for w in sorted(dev)},
                     pass_=n_zero >= 4 and n_gir >= 4)
    # H3, H4
    scored = [n for n in SC if 'cb:' + n in next(iter(held.values()))]
    matched = [(w, n, held[w]['cb:' + n][n]) for w in held for n in scored]
    within = sum(1 for _, _, r in matched if r <= 1.10)
    mean_cb = sum(r for *_, r in matched) / len(matched)
    fixed = sorted({a for w in held for a in held[w] if not a.startswith('_') and not a.startswith('cb:')})
    mean_fixed = {a: sum(held[w][a][n] for w in held for n in scored) / len(matched) for a in fixed}
    near = [(w, n, round(held[w][NEAR[n]][n], 3)) for w in held for n in NEAR]
    res['H3'] = dict(cells=len(matched), within_1_10=within, share=within / len(matched), mean_matched_cb=mean_cb,
                     mean_fixed=mean_fixed, misses=[(w, n, round(r, 3)) for w, n, r in matched if r > 1.10],
                     r2_nearest_cb_unscored=near,
                     pass_=within / len(matched) >= 0.9 and all(mean_cb < v for v in mean_fixed.values()))
    univ = [(w, a) for w in held for a in fixed if all(held[w][a][n] <= 1.10 for n in SC)]
    res['H4'] = dict(universal_fixed_arms=univ, pass_=not univ)
    # H5
    h5 = {}
    for (tag, wl, seed, arm), st in runs.items():
        if arm == 'never':
            g = sum(d['GetBytes'] for d in st); p = sum(d['PutBytes'] for d in st)
            h5[f'{tag}:seed{seed}'] = g / max(1, p)
    res['H5'] = dict(get_over_put=h5, pass_=all(v >= 0.95 for v in h5.values()))
    # H6
    h6 = {}
    for (tag, wl, seed, arm), st in runs.items():
        if wl == 'small':
            o = st[-1].get('Objs') or []
            h6[f'{tag}:{arm}:seed{seed}'] = sum(1 for x in o if x['M'] > 1) / max(1, len(o))
    res['H6'] = dict(max_multi_pack_share=max(h6.values()), pass_=max(h6.values()) <= 0.05)
    # A/A
    if len(sys.argv) > 2:
        aa, _ = cost.load([sys.argv[2]])
        diffs = {}
        for arm in ('never', 'pin'):
            a = [v for k, v in aa.items() if k[0] == 'aaa:edit' and k[3] == arm][0]
            b = [v for k, v in aa.items() if k[0] == 'aab:edit' and k[3] == arm][0]
            diffs[arm] = {n: abs(cost.price(a, cost.PRICES[n], tail=TAIL)['total'] / cost.price(b, cost.PRICES[n], tail=TAIL)['total'] - 1) for n in SC}
        mx = max(v for d in diffs.values() for v in d.values())
        res['AA'] = dict(max_rel_diff=mx, per_arm={a: max(d.values()) for a, d in diffs.items()}, pass_=mx <= 0.01)
    print('\n### Hypotheses\n')
    print(json.dumps(res, indent=1, default=lambda x: round(x, 4) if isinstance(x, float) else str(x)))

main()
