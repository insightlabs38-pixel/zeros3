#!/usr/bin/env python3
"""F15 headroom table: absolute charged bytes per family under each contract, from the committed receipts in raw/.
Usage: headroom.py <raw dir>  -> raw/headroom.tsv (stdout: the compact table used in README.md)."""
import json, sys, csv, os
R = sys.argv[1]
J = lambda f: [json.loads(l) for l in open(os.path.join(R, f))] if os.path.exists(os.path.join(R, f)) else []
T = lambda f: list(csv.DictReader(open(os.path.join(R, f)), delimiter="\t"))
rows = []
def add(fam, split, item, contract, b, access, src, note=""):
    rows.append(dict(family=fam, split=split, item=item, contract=contract, bytes=int(b), access=access, source=src, note=note))
dev = {r["store"]: r for r in T("patch_dev_bytes.tsv")}
hold = {r["store"]: r for r in T("patch_holdout_bytes.tsv")}
big = {r["store"]: r for r in T("big_bytes.tsv")}
for tab, split in ((dev, "dev"), (hold, "holdout")):
    for st, r in tab.items():
        fam, lane = st.split("-cdc")[0] if st.endswith("-cdc") else st.split("-def-archive")[0], "cdc" if st.endswith("-cdc") else "def-archive"
        add(fam, split, f"engine base cold pack ({lane})", "engine", r["base_cold_pack_bytes"], "block", tab is dev and "patch_dev_bytes.tsv" or "patch_holdout_bytes.tsv")
        add(fam, split, f"engine patch v3 cold pack ({lane})", "engine", r["patch_cold_pack_bytes"], "block", "same")
        if st in big:
            add(fam, split, f"engine prototype <=256 KiB dict ({lane})", "engine, format change", big[st]["big_cold_pack_bytes"], "block", "big_bytes.tsv")
modes = {"none": "LZRC 64 KiB blocks, no dictionary", "pack": "LZRC + engine's sampled 32 KiB dict", "cover:32768:1024:8": "LZRC + COVER 32 KiB dict",
         "obj": "LZRC whole object", "solid": "LZRC solid (all distinct chunks)", "group:1048576:cover": "LZRC solid 1 MiB groups + COVER 32 KiB"}
for f, split in (("prime.jsonl", "dev"), ("prime_holdout.jsonl", "holdout")):
    for r in J(f):
        if r["mode"] in modes:
            acc = "block" if r["mode"] in ("none", "pack", "cover:32768:1024:8") else ("object" if r["mode"] == "obj" else f"read_amp {r.get('read_amp', 0):.1f}" if r["mode"].startswith("group") else "whole family")
            add(r["family"], split, modes[r["mode"]], "research, 1 dict copy", r["total"], acc, f)
for f, split in (("clib.jsonl", "dev"), ("clib_holdout.jsonl", "holdout")):
    for r in J(f):
        if r.get("lane") == "clib" and r["train"] == "all" and r["code"] == "all" and r["lib_bytes"] in (1048576,):
            add(r["family"], split, "pack-scope 1 MiB COVER dict, 1 copy", "research CLIB, format change", r["total_records_lib"], "block", f)
            add(r["family"], split, "pack-scope 1 MiB COVER dict, 2 copies", "research CLIB, format change", r["total_records_lib"] + r["lib_stored"], "block", f)
ctl = J("controls.jsonl") or J("controls.partial.jsonl")
best = {}
for r in ctl:
    k = (r["family"], r["contract"])
    if k not in best or r["bytes"] < best[k]["bytes"]:
        best[k] = r
for (fam, c), r in best.items():
    add(fam, "dev", f"external best {c}: {r['codec']}" + (f" dict {r.get('dict')}" if c == "dict" else ""), "external control", r["bytes"],
        {"obj": "object", "blk64": "block", "dict": "block", "cond": "previous version", "solid": "whole family"}[c], "controls.jsonl")
for r in J("meta.jsonl"):
    fam = "npmA" if r["manifests"] == 2489 else "jsonA"
    add(fam, "dev", "manifests in hot pack (DEFLATE each)", "engine metadata", r["manifest_stored"], "record", "meta.jsonl")
    add(fam, "dev", "manifests LZRC + COVER 32 KiB", "research metadata", r["lzrc_each_cover32k"] + r["cover_dict_stored"], "record", "meta.jsonl")
for fam, j, x in (("npmA", 915073, 204816), ("jsonA", 222548, 51264)):
    add(fam, "dev", "journal visibility.log (raw JSON)", "engine metadata", j, "append log", "STATE.md 09:56Z")
    add(fam, "dev", "journal xz -9e (whole log)", "research metadata", x, "sealed log", "STATE.md 09:56Z")
with open(os.path.join(R, "headroom.tsv"), "w") as o:
    w = csv.DictWriter(o, fieldnames=list(rows[0]), delimiter="\t"); w.writeheader(); w.writerows(rows)
def get(fam, item):
    v = [r["bytes"] for r in rows if r["family"] == fam and r["item"] == item]
    return v[0] if v else None
print("| family | engine base | patch v3 | prototype <=256 KiB | 1 MiB pack dict (2 copies) | 1 MiB solid groups (read amp) | solid LZRC |")
print("|---|---:|---:|---:|---:|---:|---:|")
for fam in ["jsonA", "npmA", "binA", "ts-js", "esb-elf", "npmB", "jsonB", "binB", "can-json", "rollup-node"]:
    g = [r for r in rows if r["family"] == fam and r["item"].startswith("LZRC solid 1 MiB")]
    f = lambda v: f"{v:,}" if v is not None else "-"
    print(f"| {fam} | {f(get(fam, 'engine base cold pack (cdc)'))} | {f(get(fam, 'engine patch v3 cold pack (cdc)'))} | {f(get(fam, 'engine prototype <=256 KiB dict (cdc)'))} | "
          f"{f(get(fam, 'pack-scope 1 MiB COVER dict, 2 copies'))} | {f(g[0]['bytes']) + ' (' + g[0]['access'].split()[1] + 'x)' if g else '-'} | {f(get(fam, 'LZRC solid (all distinct chunks)'))} |")
