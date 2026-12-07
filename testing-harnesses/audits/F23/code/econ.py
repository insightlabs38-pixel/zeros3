#!/usr/bin/env python3
"""econ.py TRACE RESULTS LOGICAL_BYTES: TRANSFER_ECONOMICS.tsv.
Part 1 (MEASURED): per lifecycle lane and variant, rep 1 of each regime: requests by verb, bytes
up and down, serial dependency depth (rounds.py rule, whole command = one operation), wall, and
per-logical-byte ratios; est_ms = depth*RTT + up/BWup + down/BWdown (+ jitter/2 per round) and
measured/est, so the model's fit is visible next to it.
Part 2 (MODEL): the same depth and bytes (r80 rep 1) priced over an RTT x bandwidth grid. Model
rows are arithmetic, not measurements; they assume the link is the only cost (no server time,
no store-and-forward in the proxy, no slow start)."""
import csv, heapq, json, sys
from collections import Counter, defaultdict
trace, results, logical = sys.argv[1], sys.argv[2], int(sys.argv[3])
REG = {'r20': (20, 1000, 1000, 0), 'r80': (80, 100, 100, 0), 'rj': (40, 200, 200, 10)}
LANES = ['recall', 'restore', 'verifydeep', 'tiermove', 'scrub', 'offload', 'backup']
want = {f'{r}-r1-{v}-{l}' for r in REG for v in ('INC', 'CAND') for l in LANES}
reqs = defaultdict(list)
for line in open(trace):
    try:
        q = json.loads(line)
    except ValueError:
        continue
    if q.get('label') in want:
        reqs[q['label']].append(q)
walls = {r['tag']: r['wall'] for r in csv.DictReader(open(results), delimiter='\t')}

def depth(rs):
    rs = sorted(rs, key=lambda q: q['t0'])
    fin, best, top = [], 0, 0
    for q in rs:
        while fin and fin[0][0] <= q['t0']:
            best = max(best, heapq.heappop(fin)[1])
        r = best + 1; top = max(top, r)
        heapq.heappush(fin, (q['t0'] + q['tot_ms'], r))
    return top

def est(d, up, dn, rtt, bu, bd, jit):
    return d * (rtt + jit / 2) + up * 8 / (bu * 1e3) + dn * 8 / (bd * 1e3)

out = csv.writer(sys.stdout, delimiter='\t', lineterminator='\n')
out.writerow(['kind', 'regime', 'rtt_ms', 'up_mbit', 'down_mbit', 'lane', 'variant', 'requests', 'gets', 'puts',
              'heads', 'posts', 'up_bytes', 'down_bytes', 'depth', 'wall_s', 'down_per_logical', 'up_per_logical',
              'requests_per_gib_logical', 'est_s', 'measured_over_est'])
base = {}
for r, (rtt, bu, bd, jit) in REG.items():
    for l in LANES:
        for v in ('INC', 'CAND'):
            tag = f'{r}-r1-{v}-{l}'; rs = reqs.get(tag, [])
            if not rs:
                continue
            c = Counter(q['m'] for q in rs)
            up = sum(q.get('req_b', 0) for q in rs); dn = sum(q.get('resp_b', 0) for q in rs); d = depth(rs)
            e = est(d, up, dn, rtt, bu, bd, jit) / 1e3
            w = walls.get(tag); w = float(w) if w not in (None, '', 'None') else None
            if r == 'r80':
                base[(l, v)] = (len(rs), up, dn, d)
            out.writerow(['MEASURED', r, rtt, bu, bd, l, v, len(rs), c['GET'], c['PUT'], c['HEAD'], c['POST'], up, dn, d,
                          '' if w is None else f'{w:.3f}', f'{dn / logical:.4f}', f'{up / logical:.4f}',
                          f'{len(rs) / (logical / 2**30):.1f}', f'{e:.3f}', '' if w is None else f'{w / e:.2f}'])
for rtt in (1, 20, 80, 150):
    for bw in (100, 1000):
        for (l, v), (n, up, dn, d) in sorted(base.items()):
            e = est(d, up, dn, rtt, bw, bw, 0) / 1e3
            out.writerow(['MODEL', f'rtt{rtt}-bw{bw}', rtt, bw, bw, l, v, n, '', '', '', '', up, dn, d, '',
                          f'{dn / logical:.4f}', f'{up / logical:.4f}', f'{n / (logical / 2**30):.1f}', f'{e:.3f}', ''])
