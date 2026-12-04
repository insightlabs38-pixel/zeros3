#!/usr/bin/env python3
"""Summarize raw/strand-screen.jsonl: per (family, mask, start) the store after re-optimize vs the survivors
optimized fresh, and the planned objective vs the engine's exact per-partition oracle on the same store.
usage: strand_summary.py strand-screen.jsonl [OUT.tsv]"""
import json, sys, collections
runs = collections.defaultdict(dict)
for l in open(sys.argv[1]):
    d = json.loads(l)
    k = (d["family"], d["delete"], d["pinfree"])
    runs[k][d["step"]] = d
obj = lambda x: (x or {}).get("objective")
rows = []
for (fam, mask, pf), st in sorted(runs.items()):
    if not {"reoptimized", "fresh-survivors", "deleted"} <= st.keys(): continue
    r, f = st["reoptimized"], st["fresh-survivors"]
    ro, rp, fo = obj(r.get("oracle")), obj(r.get("planned")), obj(f.get("planned"))
    exact = r.get("oracle_parts") == r.get("partitions")
    rows.append(dict(family=fam, mask=mask.split(":")[1], pinfree=pf, alloc=r["alloc"], fresh=f["alloc"], ratio=r["alloc"] / f["alloc"],
                     packs=r["by_dir"].get("packs", 0), fresh_packs=f["by_dir"].get("packs", 0),
                     pratio=r["by_dir"].get("packs", 0) / max(1, f["by_dir"].get("packs", 0)),
                     planned=rp, oracle=ro, fresh_planned=fo, obj_gap=(rp / ro - 1) if ro else None, exact=exact, cpu=r.get("cpu_s")))
fams = sorted({r["family"] for r in rows})
print("family start runs  alloc>=1.05xfresh  plan>exact_oracle+1%  mean_ratio  max_ratio  oracle_exact  packs>=1.05x  max_pack_ratio")
for fam in fams:
    for pf in (False, True):
        rs = [r for r in rows if r["family"] == fam and r["pinfree"] == pf]
        if not rs: continue
        n = len(rs)
        print(f"{fam:8s} {'pinfree' if pf else 'base   '} {n:4d} {sum(r['ratio'] >= 1.05 for r in rs):6d} {sum((r['obj_gap'] or 0) > 0.01 and r['exact'] for r in rs):12d}"
              f"   {sum(r['ratio'] for r in rs) / n:.4f}   {max(r['ratio'] for r in rs):.4f}   {sum(r['exact'] for r in rs)}/{n}"
              f"   {sum(r['pratio'] >= 1.05 for r in rs):6d}   {max(r['pratio'] for r in rs):.4f}")
# paired effect of the research start
pair = {(r["family"], r["mask"]): {} for r in rows}
for r in rows: pair[(r["family"], r["mask"])][r["pinfree"]] = r
print("family  pairs  start_better_alloc  start_worse_alloc  sum_alloc_base  sum_alloc_start  sum_fresh")
for fam in fams:
    ps = [v for (f, _), v in pair.items() if f == fam and len(v) == 2]
    if not ps: continue
    print(f"{fam:8s} {len(ps):5d} {sum(v[True]['alloc'] < v[False]['alloc'] for v in ps):8d} {sum(v[True]['alloc'] > v[False]['alloc'] for v in ps):8d}"
          f"  {sum(v[False]['alloc'] for v in ps):12,d} {sum(v[True]['alloc'] for v in ps):12,d} {sum(v[False]['fresh'] for v in ps):12,d}")
if len(sys.argv) > 2:
    with open(sys.argv[2], "w") as f:
        f.write("family\tmask\tpinfree\talloc\tfresh_alloc\tratio\tpacks\tfresh_packs\tplanned\toracle\tfresh_planned\toracle_exact\n")
        for r in rows:
            f.write(f"{r['family']}\t{r['mask']}\t{int(r['pinfree'])}\t{r['alloc']}\t{r['fresh']}\t{r['ratio']:.4f}\t{r['packs']}\t{r['fresh_packs']}\t{r['planned']}\t{r['oracle']}\t{r['fresh_planned']}\t{int(r['exact'])}\n")
