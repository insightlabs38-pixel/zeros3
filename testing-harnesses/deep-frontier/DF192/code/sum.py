#!/usr/bin/env python3
"""sum.py FILE...: one line per Broad run: store MB after load, mean over arrivals, end, after quiet days, after a forced whole-store slice; CPU of arrivals"""
import json, sys
print(f"{'run':28}{'load':>8}{'mean':>8}{'end':>8}{'quiet':>8}{'sweep':>8}{'cache':>7}{'arrCPU':>8}{'fam':>7}{'pass':>7}{'whole':>7}{'wrote':>8}{'chg':>6}")
for f in sys.argv[1:]:
    r = [json.loads(l) for l in open(f)]; a = [x for x in r if x["step"].startswith("arrive")]
    if not a: continue
    g = lambda n: next((x["store"] / 1e6 for x in r if x["step"] == n), 0)
    t = lambda k: sum(x[k] for x in a)
    print(f"{f.split('/')[-1][:-6]:28}{g('load'):8.2f}{sum(x['store'] for x in a)/len(a)/1e6:8.2f}{a[-1]['store']/1e6:8.2f}{g('quiet'):8.2f}{g('sweep'):8.2f}{a[-1]['cache']/1e6:7.1f}{t('cpu'):8.1f}{t('fam_cpu'):7.1f}{t('pass_cpu'):7.1f}{t('whole_cpu'):7.1f}{t('wrote')/1e6:8.1f}{t('changes'):6}")
