#!/usr/bin/env python3
"""rows.py FILE...: the lab's rows, one line each"""
import json, sys
for f in sys.argv[1:]:
    for l in open(f):
        r = json.loads(l); print(f"{r['arm']:6}{r['step']:20}{r['in']/1e6:6.1f}MB cpu {r['cpu']:6.2f} whole {r['whole']}:{r['whole_cpu']:.2f} fam {r['fam']}:{r['fam_cpu']:.2f} pass {r['pass']}:{r['pass_cpu']:.2f} packs {r['packs']} wrote {r['wrote']/1e6:.1f} store {r['store']/1e6:.1f}+{r['cache']/1e6:.1f} r {r['rchar']/1e6:.0f} w {r['wchar']/1e6:.0f} obj {r['objects']} changed {r.get('changes', 0)}")
