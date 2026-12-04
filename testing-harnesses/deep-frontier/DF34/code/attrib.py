#!/usr/bin/env python3
"""DF34 Phase A attribution: planned saving (model, DEFLATE-6 pack price) vs realized saving (authoritative allocation
after the maintained chain), hot and cold. usage: attrib.py RAW_DIR (needs cold.jsonl and optimize-reports.tar.gz)"""
import json, sys, tarfile, os
raw = sys.argv[1]
fin = {}
for l in open(os.path.join(raw, "cold.jsonl")):
    r = json.loads(l)
    if r.get("phase") == "verify":
        d = fin.setdefault(r["label"], [])
        d.append(r["alloc_auth"])
rep = {}
with tarfile.open(os.path.join(raw, "optimize-reports.tar.gz")) as t:
    for m in t.getmembers():
        if m.name.startswith("opt-cold."):
            lab = m.name[len("opt-cold."):-len(".optimize.json")].replace("_", ":")
            rep[lab] = json.load(t.extractfile(m))
print("lane\tplanned_saving\thot_realized\tcold_realized\thot_err\tcold_overstated\tfixed_overhead_hot")
for split in ("dev", "holdout"):
    cdc = fin[split + ":cdc"]
    for v in ("base", "n9"):
        lab = f"{split}:{v}"; r = rep[lab]
        ps = r["cdc_only"]["bytes"] - r["planned"]["bytes"]
        hot = cdc[0] - fin[lab][0]; cold = cdc[1] - fin[lab][1]
        print(f"{lab}\t{ps}\t{hot}\t{cold}\t{(ps-hot)/hot:+.2%}\t{(ps-cold)/cold:+.1%}\t{fin[lab][0]-r['planned']['bytes']}")
