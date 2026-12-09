#!/usr/bin/env python3
"""zmf3tab.py: ZMF2 (rgy, dy) vs ZMF3 (rgz, dz) manifest and physical bytes per family -> zmf3.tsv (run in runs/)."""
import re, os
F = "d-jquery d-lodash d-coll d-pyreq d-gomod d-cratesrc d-wheelbin d-caniuse d-esbuild v-alpine v-pako v-flask v-xterm v-serdejson v-pillowbin".split()
def rd(f, t):
    d = {"man": 0}; pa = oth = 0
    for l in open(f"{f}.{t}.txt"):
        if l.startswith("F25ROW\trole=manifest"): d["man"] = int(re.search(r"stored=(\d+)", l).group(1))
        if l.startswith("F25ROW\trole=packframe"): pa = int(re.search(r"alloc=(\d+)", l).group(1))
        m = re.match(r"F25ROW\trole=file:(\S+)\tsize=(\d+)\talloc=(\d+)", l)
        if m and m.group(1) != "plan-cache": oth += int(m.group(3))
        if l.startswith("F25CHECK"): d["chk"] = "verify_deep=ok" in l and "/".join(re.search(r"reads=(\d+)\texact=(\d+)", l).groups())
    d["phys"] = pa + oth; return d
out = ["fam\tregime\tman_zmf2\tman_zmf3\tman_d%\tphys_zmf2\tphys_zmf3\tphys_d%\treads_exact_verify"]
for f in F:
    for a, b, rg in (("rgy", "rgz", "recgroups"), ("dy", "dz", "deep")):
        x, y = rd(f, a), rd(f, b)
        out.append(f"{f}\t{rg}\t{x['man']}\t{y['man']}\t{(y['man']/x['man']-1)*100:.1f}\t{x['phys']}\t{y['phys']}\t{(y['phys']/x['phys']-1)*100:.2f}\t{y.get('chk')}")
open("zmf3.tsv", "w").write("\n".join(out) + "\n"); print("\n".join(out))
