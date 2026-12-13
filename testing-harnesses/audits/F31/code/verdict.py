#!/usr/bin/env python3
"""Apply the frozen F31 decision rules (FROZEN.md) to cell medians from cells.py. Usage: verdict.py [results.jsonl] [mix]"""
import json, sys, subprocess, os, statistics as st
here = os.path.dirname(os.path.abspath(__file__))
args = sys.argv[1:] or [os.path.join(here, '..', 'raw', 'results.jsonl')]
rows = [json.loads(l) for l in subprocess.run([sys.executable, os.path.join(here, 'cells.py'), *args], capture_output=True, text=True, check=True).stdout.splitlines()]
C = {(r['bg'], r['reg'], r['arm']): r for r in rows}
def g(bg, reg, arm, k): return (C.get((bg, reg, arm)) or {}).get(k)
out = []
# A/A spread on INC maint R3-600 (training only)
a, b = C.get(('maint', 'R3-600', 'INC')), C.get(('maint', 'R3-600', 'INC_aa'))
aa = None
if a and b:
    aa = abs(a['rp99'] - b['rp99']) / min(a['rp99'], b['rp99'])
    out.append('A/A read-p99 spread (INC maint R3-600, medians of 3 vs 3): %.0f%% (%s vs %s ms)%s' % (100 * aa, a['rp99'], b['rp99'], ' -> > 25%: ratios inside it are no difference' if aa > .25 else ''))
def gov(arm='GOV', bgs=('maint', 'opt', 'verifydeep'), regs=('R3-600', 'Q15-150')):
    ok = 0; worst = 0; progok = True; lines = []
    for bg in bgs:
        for reg in regs:
            r, p = g(bg, reg, arm, 'r_rp99'), g(bg, reg, arm, 'r_prog')
            if r is None: lines.append('  %s %s: missing' % (bg, reg)); continue
            ok += r <= .85; worst = max(worst, r)
            if p is not None and p < .6: progok = False
            lines.append('  %s %s: read-p99 ratio %.2f, progress ratio %s, live ratio %s, cpu ratio %s' % (bg, reg, r, p, g(bg, reg, arm, 'r_live'), g(bg, reg, arm, 'r_cpu')))
    passed = ok >= 4 and worst <= 1.10 and progok
    return passed, ['%s: %d of 6 cells <= 0.85, worst %.2f, progress >= 0.6 everywhere: %s -> %s' % (arm, ok, worst, progok, 'ADOPTION CANDIDATE' if passed else 'NOT a candidate')] + lines
def mem(arm):
    l, r, s = g('opt', 'MT-300', arm, 'r_live'), g('opt', 'MT-300', arm, 'r_rp99'), g('opt', 'MT-300', arm, 'r_prog')
    r3 = g('opt', 'R3-300', arm, 'r_rp99')
    slice_ratio = (1 / s) if s else None  # r_prog for opt is INC time / arm time
    conds = [l is not None and l <= .80, r is not None and r <= 1.10, slice_ratio is not None and slice_ratio <= 1.25, r3 is not None and r3 <= 1.10]
    passed = all(conds)
    lines = ['%s: MT-300 opt live %.2f (<=0.80), read-p99 %.2f (<=1.10), slice-time %.2f (<=1.25); R3-300 opt read-p99 %.2f (<=1.10) -> %s' % (arm, l or -1, r or -1, slice_ratio or -1, r3 or -1, 'ADOPTION CANDIDATE' if passed else 'NOT a candidate')]
    for bg, reg in (('maint', 'MT-300'), ('verifydeep', 'MT-300'), ('opt', 'R3-300')):
        lines.append('  %s %s: read-p99 ratio %s, live ratio %s, rss %s vs INC %s MiB' % (bg, reg, g(bg, reg, arm, 'r_rp99'), g(bg, reg, arm, 'r_live'), g(bg, reg, arm, 'rss'), g(bg, reg, 'INC', 'rss')))
    return passed, lines
for f in (gov('GOV'), mem('MEM2')):
    out += f[1]
for arm in ('KW1', 'KAD', 'KDU', 'COUP', 'MEM3'):
    cells = [(k[0], k[1], v) for k, v in C.items() if k[2] == arm and 'r_rp99' in v]
    if cells:
        out.append('%s: ' % arm + '; '.join('%s %s rp99 %.2f prog %s live %s' % (bg, reg, v['r_rp99'], v.get('r_prog'), v.get('r_live')) for bg, reg, v in sorted(cells)))
print('\n'.join(out))
