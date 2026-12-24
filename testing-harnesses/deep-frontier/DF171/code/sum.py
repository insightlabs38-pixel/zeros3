#!/usr/bin/env python3
"""sum.py FILE...: arrivals and restarts of each run in one line"""
import json, sys
for f in sys.argv[1:]:
    R = [json.loads(l) for l in open(f)]; a = [r for r in R if r["step"].startswith("arrive")]; q = [r for r in R if r["step"].startswith("restart")]; n = max(len(a), 1); m = lambda k: sum(r[k] for r in a) / n
    print(f"{f.split('/')[-1]:26} load {R[0]['cpu']:6.1f}s | {len(a)} arrivals: cpu {sum(r['cpu'] for r in a):6.1f}s (whole {sum(r['whole'] for r in a)}: {sum(r['whole_cpu'] for r in a):.1f}, families {sum(r['fam_cpu'] for r in a):.1f}, passes {sum(r['pass_cpu'] for r in a):.1f}) read {sum(r['rchar'] for r in a)/1e6:.0f} write {sum(r['wchar'] for r in a)/1e6:.0f} MB, mean store {m('store')/1e6:.2f} cache {m('cache')/1e6:.2f} MB | end {R[-1]['store']/1e6:.2f}+{R[-1]['cache']/1e6:.2f} | restart cpu {sum(r['cpu'] for r in q)/max(len(q),1):.2f}s")
