#!/usr/bin/env python3
"""Per workload and scenario: cost of each arm relative to the best arm."""
import sys, collections
sys.path.insert(0, '/home/user/lab/code')
import cost, os
TAIL = int(os.environ.get('F36_TAIL', '26'))
runs, _ = cost.load(sys.argv[1:])
by = collections.defaultdict(dict)  # (workload tag) -> arm -> [runs]
for k, st in runs.items():
    by[(k[0], k[1])].setdefault(k[3], []).append(st)
for wk in sorted(by):
    arms = by[wk]
    print(f"== {wk}")
    scen = list(cost.PRICES)
    tot = {a: {n: sum(cost.price(st, cost.PRICES[n], tail=TAIL)['total'] for st in sts) for n in scen} for a, sts in arms.items()}
    best = {n: min(tot[a][n] for a in tot) for n in scen}
    print(f"{'arm':22}" + ''.join(f"{n[:10]:>11}" for n in scen))
    for a in sorted(tot):
        print(f"{a:22}" + ''.join(f"{tot[a][n]/best[n]:11.3f}" for n in scen))
