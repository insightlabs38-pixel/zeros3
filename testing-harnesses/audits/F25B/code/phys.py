#!/usr/bin/env python3
"""phys.py RECEIPT...: physical bytes per HOLDOUT.md addendum A (pack record bytes + bodies alloc + journal alloc), plus
plan-cache alloc, records chosen and the read check."""
import sys, json
for p in sys.argv[1:]:
    pack = 0; files = {}; chk = ""; pl = {}
    for l in open(p):
        if l.startswith("F25ROW") and "stored=" in l:
            d = dict(kv.split("=", 1) for kv in l.strip().split("\t")[1:]); pack += int(d["stored"])
        elif l.startswith("F25ROW") and "role=file:" in l:
            d = dict(kv.split("=", 1) for kv in l.strip().split("\t")[1:]); files[d["role"][5:]] = int(d["alloc"])
        elif l.startswith("F25OPTREP"):
            pl = json.loads(l.split("\t", 1)[1])["Planned"]
        elif l.startswith("F25CHECK"):
            chk = l.strip().split("\t")[1:4]
    phys = pack + files.get("bodies", 0) + files.get("journal", 0)
    print(f"F25PHYS\t{p.split('/')[-1]}\tphys={phys}\tpack={pack}\tbodies_alloc={files.get('bodies',0)}\tjournal_alloc={files.get('journal',0)}\tplan_cache_alloc={files.get('plan-cache',0)}\tdeltas={pl.get('deltas')}\tpins={pl.get('pins')}\t{' '.join(chk)}")
