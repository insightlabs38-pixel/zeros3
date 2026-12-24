#!/usr/bin/env python3
"""score.py REC.jsonl: the frozen recovery bars (FROZEN.md 1-5, 8) over recover.py rows; medians over passes."""
import json, sys, statistics as stt, collections
rows = [json.loads(l) for l in open(sys.argv[1])]
def helper(r):
    rep = r.get('report', {}); rep = rep.get('restore', rep.get('repair', {})); return rep.get('helper_bytes_read')
bad = [(r['save'], r['arm'], r['scenario']) for r in rows if r['rc'] != 0 or (r['traced'] and (r['exact'].get('differ', 1) or r['exact'].get('issues', 1)))]
print(f"1 exact: {len(rows)} runs, {len(bad)} failed or inexact {bad[:4]}")
T = collections.defaultdict(list); W = collections.defaultdict(list)
for r in rows:
    h = r['save'].replace('save-', '').rsplit('-', 1)[0]
    (T if r['traced'] else W)[(h, r['arm'], r['scenario'])].append(r)
hs = sorted({k[0] for k in T})
med = lambda xs: stt.median(xs)
cold = lambda h, a, s: med([r['cold_read'] for r in T[(h, a, s)]])
for h in hs:
    print(f"== {h}")
    for s in ('restore-all', 'repair-all'):
        c, p = cold(h, 'cand', s), cold(h, 'pin', s)
        print(f"2 {s:12s} cold MB cand {c/1e6:.3f} pin {p/1e6:.3f}  bar cand<=0.1 MB and pin>=10x: {'met' if c <= 1e5 and p >= 10 * max(c, 1) else 'MISSED'}")
    for grp in (('restore-lose-0', 'restore-lose-1', 'restore-lose-2', 'restore-lose-3'), ('repair-lose-0', 'repair-lose-2')):
        c = sum(cold(h, 'cand', s) for s in grp); p = sum(cold(h, 'pin', s) for s in grp)
        print(f"3 {grp[0][:7]}-lose-1  cold MB cand {c/1e6:.2f} pin {p/1e6:.2f} ratio {c/p:.2f} bar <=0.7: {'met' if c <= 0.7 * p else 'MISSED'}")
    c, p = cold(h, 'cand', 'restore-lose-0,1'), cold(h, 'pin', 'restore-lose-0,1')
    print(f"4 restore-lose-0,1 cold MB cand {c/1e6:.2f} pin {p/1e6:.2f} bar cand<=pin: {'met' if c <= p else 'MISSED'}")
    eq = all(helper(a) == helper(b) for s in {k[2] for k in T if k[0] == h} for a in T[(h, 'cand0', s)] for b in T[(h, 'pin', s)])
    print(f"5 cand0 helper bytes equal to the pin's in every scenario: {'met' if eq else 'MISSED'}")
    worst = []
    for s in sorted({k[2] for k in W if k[0] == h}):
        pw, cw = med([r['wall'] for r in W[(h, 'pin', s)]]), med([r['wall'] for r in W[(h, 'cand', s)]])
        worst.append((cw / pw, s, pw, cw))
    worst.sort()
    print(f"8 wall cand/pin per scenario: min {worst[0][0]:.2f} ({worst[0][1]}), max {worst[-1][0]:.2f} ({worst[-1][1]} {worst[-1][2]:.2f}s vs {worst[-1][3]:.2f}s) bar <=1.25: {'met' if worst[-1][0] <= 1.25 else 'MISSED'}")
