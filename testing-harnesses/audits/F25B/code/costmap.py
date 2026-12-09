#!/usr/bin/env python3
"""costmap.py RECEIPT [ANA]: one cost-map line per store from a TestF25Lab receipt (+ ana25b controls).
Physical = pack file allocation + every non-pack store file's allocation except plan-cache (reported apart)."""
import sys
def kv(l): return dict(x.split("=", 1) for x in l.rstrip("\n").split("\t")[1:] if "=" in x)
def one(p, ana=None):
    roles, files, st, chk, tot = {}, {}, {}, "", {}
    for l in open(p):
        if l.startswith("F25ROW") and "stored=" in l:
            d = kv(l); roles[d["role"]] = int(d["stored"])
        elif l.startswith("F25ROW") and "role=packframe" in l: tot["packalloc"] = int(kv(l)["alloc"]); tot["packfile"] = int(kv(l)["file"])
        elif l.startswith("F25ROW") and "role=file:" in l: d = kv(l); files[d["role"][5:]] = int(d["alloc"])
        elif l.startswith("F25STAGE"): d = l.split("\t"); st[d[1]] = kv(l)
        elif l.startswith("F25CHECK"): chk = "ok" if "verify_deep=ok" in l else "BAD"
    ctl = {}
    if ana:
        for l in open(ana):
            if l.startswith("F25BCTL"): f = l.split("\t"); ctl[f[1]] = int(f[2])
    other = sum(v for k, v in files.items() if k != "plan-cache")
    phys = tot.get("packalloc", 0) + other
    logical = int(st["put"]["logical"])
    roots = roles.get("pin", 0) + roles.get("cdc", 0)
    out = dict(store=p.split("/")[-1].rsplit(".txt", 1)[0], logical=logical, phys=phys, packalloc=tot.get("packalloc", 0),
        roots=roots, delta=roles.get("delta", 0), rep=roles.get("rep", 0), manifest=roles.get("manifest", 0), other=roles.get("other", 0),
        bodies=files.get("bodies", 0), journal=files.get("journal", 0), plancache=files.get("plan-cache", 0),
        opt_cpu=st.get("optimize", {}).get("cpu"), cold_cpu=st.get("cold", {}).get("cpu"), check=chk)
    if ctl:
        out.update(solid=ctl.get("solid_xz9e"), perkey=ctl.get("perkey_solid_xz9e"), indep=ctl.get("indep_xz9e"),
                   roots_indep=ctl.get("roots_indep_xz9e"), roots_solid=ctl.get("roots_solid_xz9e"), roots_logical=ctl.get("roots_logical"))
        if ctl.get("solid_xz9e"): out["phys_over_solid"] = round(phys / ctl["solid_xz9e"], 2)
    print("F25BMAP\t" + "\t".join(f"{k}={v}" for k, v in out.items()))
args = sys.argv[1:]
one(args[0], args[1] if len(args) > 1 else None)
