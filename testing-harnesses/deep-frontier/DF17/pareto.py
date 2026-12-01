#!/usr/bin/env python3
"""DF17-B/C: objective sweep analysis from summarize.py frontier output.

For each family (joint placement) the distinct plans the joint search
chose over the (read weight, survivor weight) grid, each with predicted
visible allocation, survivor closure and modeled sparse read; a plan is
dominated when another is no worse on all three and better on one.
Also: regret of the independent planner and of the search without its
exhaustive pass against the exact oracle, and the weight at which the
plan first changes.

usage: pareto.py frontier.tsv
"""
import csv, collections, statistics, sys


def main():
    rows = list(csv.DictReader(open(sys.argv[1]), delimiter='\t'))
    for r in rows:
        for k in ('weight', 'read_weight', 'visible_pred', 'survivor_pred', 'sparse_us', 'regret', 'solve_ms', 'objective'):
            r[k] = float(r[k]) if r.get(k) not in (None, '') else None
    fams = list(dict.fromkeys(r['family'] for r in rows))
    print('== plans of the joint search (joint placement) and dominance')
    for fam in fams:
        g = [r for r in rows if r['family'] == fam and r['joint'] == 'True' and r['alg'] == 'global']
        plans = collections.OrderedDict()
        for r in g:
            key = (r['visible_pred'], r['survivor_pred'], round(r['sparse_us'], 1))
            plans.setdefault(key, []).append((r['read_weight'], r['weight']))
        keys = list(plans)
        for k in keys:
            dom = any(o != k and all(a <= b for a, b in zip(o, k)) for o in keys)
            ws = plans[k]
            print(f'{fam:12s} visible {k[0]:>10.0f} survivor {k[1]:>10.0f} sparse {k[2]:>8.1f}us '
                  f'{"dominated" if dom else "frontier "}  (read,survivor) weights {ws[0]}..{ws[-1]} [{len(ws)}]')
    print('\n== regret against the exact oracle (objective, all grid points with an oracle)')
    by = collections.defaultdict(list)
    for r in rows:
        if r['regret'] is not None:
            by[(r['alg'], r['joint'])].append((r['regret'], r['family'], r['read_weight'], r['weight']))
    for (alg, joint), v in sorted(by.items()):
        rs = [x[0] for x in v]
        worst = max(v)
        print(f'{alg:9s} joint={joint:5s} n={len(v):3d} zero={sum(x < 1e-9 for x in rs):3d} '
              f'median {statistics.median(rs):.4f} mean {statistics.mean(rs):.4f} max {worst[0]:.4f} ({worst[1]} rw={worst[2]:g} sw={worst[3]:g})')
    print('\n== survivor weight at which the default-read-weight plan changes (joint placement)')
    for fam in fams:
        g = sorted((r for r in rows if r['family'] == fam and r['joint'] == 'True' and r['alg'] == 'global' and r['read_weight'] == 2),
                   key=lambda r: r['weight'])
        if not g:
            continue
        b = g[0]
        ch = next((r for r in g if (r['visible_pred'], r['survivor_pred']) != (b['visible_pred'], b['survivor_pred'])), None)
        if ch is None:
            print(f'{fam:12s} unchanged up to {g[-1]["weight"]:g}: visible {b["visible_pred"]:.0f} survivor {b["survivor_pred"]:.0f}')
        else:
            print(f'{fam:12s} changes at {ch["weight"]:g}: visible {b["visible_pred"]:.0f} -> {ch["visible_pred"]:.0f} '
                  f'({(ch["visible_pred"] / b["visible_pred"] - 1):+.1%}), survivor {b["survivor_pred"]:.0f} -> {ch["survivor_pred"]:.0f} '
                  f'({(ch["survivor_pred"] / b["survivor_pred"] - 1):+.1%})')
    print('\n== solve time (ms): median / max per algorithm')
    for alg in ('global', 'heuristic', 'local', 'oracle'):
        t = [r['solve_ms'] for r in rows if r['alg'] == alg]
        if t:
            print(f'{alg:9s} median {statistics.median(t):.2f} max {max(t):.0f}')


if __name__ == '__main__':
    main()
