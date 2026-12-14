#!/usr/bin/env python3
"""Distinguish repricing from changing the optimizer's published work."""
import json
import re
import sys
from pathlib import Path

r={}
for line in Path(sys.argv[1]).read_text().splitlines():
    if "MA3131_LANE" not in line:
        continue
    raw=dict(re.findall(r"(\w+)=(\w+)",line.partition("MA3131_LANE ")[2]))
    assert raw["family"] in ("curl","libarchive") and raw["corrected"] in ("true","false")
    k=raw.pop("family"), raw.pop("corrected")
    assert k not in r
    r[k]={n:int(v) if v.isdecimal() and not n.endswith("_sha") else v for n,v in raw.items()}
assert len(r)==4
out={}
for f in ("curl","libarchive"):
    old,new=r[f,"false"],r[f,"true"]
    out[f]={
        "stock":old,"corrected":new,
        "same_published_decisions":old["decisions_sha"]==new["decisions_sha"],
        "same_applied_record_pieces":old["stored_form_sha"]==new["stored_form_sha"],
        "stock_choice_reprice":old["same_corrected"]-old["same_stock"],
        "new_choice_reprice":new["same_corrected"]-new["same_stock"],
        "actual_rewrite_plus_compact_delta":new["rewrite"]+new["compact"]-old["rewrite"]-old["compact"],
        "actual_store_physical_delta":new["physical"]-old["physical"],
        "actual_packs_plus_loose_delta":new["packs"]+new["loose"]-old["packs"]-old["loose"],
    }
print(json.dumps(out,indent=2))
