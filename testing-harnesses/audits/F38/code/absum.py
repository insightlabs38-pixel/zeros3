#!/usr/bin/env python3
"""Summarize interleaved pin (P) vs candidate (C) runs: per class p50 median across runs, A/A spread, gate checks."""
import glob, os, re, statistics as st, sys
d = sys.argv[1]
runs = {}
for p in sorted(glob.glob(os.path.join(d, '*.txt'))):
    m = re.match(r'(.+)\.(\w+)\.(\d)([PC])\.txt$', os.path.basename(p))
    if not m: continue
    fam, pol, i, arm = m.groups(); t = open(p).read()
    reads = {k: int(v) for k, v in re.findall(r'^F38READ\t(\S+)\t.*?p50_us=(\d+)', t, re.M)}
    out = re.findall(r'^F38OUT\t(.*)$', t, re.M); phys = re.findall(r'phys_noplan=(\d+)', t)
    chk = re.findall(r'^F38CHECK\t.*', t, re.M)
    ok = bool(chk) and all('verify_deep=ok' in c and re.search(r'reads=(\d+)\texact=\1', c) for c in chk)
    runs.setdefault((fam, pol), []).append(dict(arm=arm, i=i, reads=reads, out=out[-1] if out else '', phys=int(phys[-1]) if phys else -1, ok=ok))
for (fam, pol), rs in runs.items():
    P = [r for r in rs if r['arm'] == 'P']; C = [r for r in rs if r['arm'] == 'C']
    dig = {r['out'].split('digest=')[-1] for r in rs}; phys = {r['phys'] for r in rs}
    print(f'F38AB\t{fam}\t{pol}\truns=P{len(P)}/C{len(C)}\tall_exact={all(r["ok"] for r in rs)}\tdigests={len(dig)}\tphys={sorted(phys)}')
    for k in (P[0]['reads'] if P else {}):
        pv = [r['reads'].get(k) for r in P if k in r['reads']]; cv = [r['reads'].get(k) for r in C if k in r['reads']]
        if not pv or not cv: continue
        pm, cm = st.median(pv), st.median(cv)
        aa = (max(pv) - min(pv)) / pm if pm else 0
        print(f'F38AB\t{fam}\t{pol}\t{k}\tpin_p50_us={pm:.0f}\tcand_p50_us={cm:.0f}\tratio={cm / pm if pm else 0:.3f}\tpin_AA_spread={aa:.3f}\tpin={pv}\tcand={cv}')
