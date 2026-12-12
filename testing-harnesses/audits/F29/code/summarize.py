#!/usr/bin/env python3
"""summarize.py RECEIPT REFS [RECEIPT REFS ...]: one F29SUM row per (store, phase) joining a TestF29Lab receipt with
refs.py output. Physical = every store file's allocation except plan-cache (reported apart).
Columns (bytes): phys, plan, solid (xz -9e solid), keyxz (per-key solid), indep (per-content xz), then the parts of
phys: roots (pin + cdc pack records), delta (delta pack records + loose chunks/ allocation), meta (manifest + unit
records, journal, bodies allocation, FORMAT/tiers/etc), dead (pack records nothing live names), slack (pack
allocation beyond records + loose allocation beyond file size)."""
import sys, re
def kv(fields): return {a: b for a, b in (x.split("=", 1) for x in fields if "=" in x)}
def one(rcpt, refs):
    rows, files, snap, stages, ref = {}, {}, {}, {}, {}
    for l in open(rcpt):
        f = l.rstrip("\n").split("\t")
        if f[0] == "F29ROW":
            d = kv(f[2:]); rows.setdefault(f[1], {})[d["role"]] = d
        elif f[0] == "F29FILE":
            files.setdefault(f[1], {})[f[2]] = kv(f[3:])
        elif f[0] == "F29SNAP":
            snap[f[1]] = kv(f[2:])
        elif f[0] == "F29STAGE":
            stages.setdefault(f[1], []).append(kv(f[2:]))
    for l in open(refs):
        f = l.rstrip("\n").split("\t")
        if f[0] == "F29REF":
            ref[f[1]] = {k: int(v) for k, v in kv(f[2:]).items()}
    name = rcpt.split("/")[-1].rsplit(".txt", 1)[0]
    for ph in sorted(snap):
        s, r, fs = snap[ph], rows.get(ph, {}), files.get(ph, {})
        g = lambda role, k="phys": int(r.get(role, {}).get(k, 0))
        phys = int(s["phys_noplan"]); plan = int(s["plan_alloc"])
        roots = g("pin") + g("cdc")
        loose = fs.get("chunks", {}); bodies = fs.get("bodies", {})
        delta = g("delta") + int(loose.get("size", 0))
        pf = r.get("packframe", {})
        packslack = int(pf.get("alloc", 0)) - int(pf.get("records", 0))
        meta = g("manifest") + g("unit") + int(bodies.get("size", 0))
        meta += sum(int(v["alloc"]) for k, v in fs.items() if k.startswith("journal") or k in ("FORMAT.json", "tiers", "manifests", "snapshots"))
        segs = sum(int(v["alloc"]) for k, v in fs.items() if k.startswith("segments"))
        dead = g("other")
        slack = packslack + int(loose.get("alloc", 0)) - int(loose.get("size", 0)) + int(bodies.get("alloc", 0)) - int(bodies.get("size", 0))
        rest = phys - roots - delta - meta - dead - slack - segs
        rf = ref.get(ph, {})
        out = dict(store=name, phase=ph, logical=rf.get("logical"), phys=phys, plan=plan, solid=rf.get("solid_xz"), keyxz=rf.get("key_xz"),
                   indep=rf.get("indep_xz"), roots=roots, roots_solid=rf.get("roots_solid_xz"), roots_indep=rf.get("roots_indep_xz"),
                   delta=delta, meta=meta, dead=dead, slack=slack, segs=segs, rest=rest, contents=rf.get("contents"))
        if rf.get("solid_xz"):
            out["x_solid"] = round(phys / rf["solid_xz"], 2); out["x_keyxz"] = round(phys / rf["key_xz"], 2)
        print("F29SUM\t" + "\t".join(f"{k}={v}" for k, v in out.items()))
    for st, lst in stages.items():
        for i, d in enumerate(lst):
            print(f"F29COST\tstore={name}\tstage={st}\ti={i}\tcpu={d.get('cpu')}\twall={d.get('wall')}\twrite_bytes={d.get('write_bytes')}\tpasses={d.get('passes','')}")
a = sys.argv[1:]
for i in range(0, len(a), 2):
    one(a[i], a[i + 1])
