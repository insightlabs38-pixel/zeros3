#!/usr/bin/env python3
"""Show paired exact-result and logical ReaderAt metrics; evaluated against the stock counterpart."""
import json,sys
from pathlib import Path
from collections import defaultdict
root=Path(sys.argv[1] if len(sys.argv)>1 else "raw")
def rows(p,key):
    for ln in p.read_text().splitlines():
        if "{\""+key+"\"" in ln:
            yield json.loads(ln[ln.index("{"):])
r={v:{a["label"]:a for a in rows(root/f"panel-{v}.txt","decode_base_B")}
   for v in ("stock","bound","bound-left-neartie","lru")}
print("cell\tstock_input_B\tbound_input_B\tcombined_input_B\tlru_input_B\trecord_B\tall_same_record")
for k,stock in r["stock"].items():
    comp=[r[v][k] for v in r if v!="stock"]
    match=all(x["sha"]==stock["sha"] for x in comp)
    if not match:
        raise ValueError((k,stock,comp))
    print(k,stock["encode_B"],*[x["encode_B"] for x in comp],stock["record_B"],int(match),sep="\t")
print("variant\tcell\tno_alias_B\talias_B\trecord_B\tsame_SHA\truntime_alias_prep_ns\talias_intervals\talias_pages")
for v in ("alias","bound-left-neartie-alias","alias-cross"):
    by=defaultdict(dict)
    for a in rows(root/f"{v}.txt","alias"):
        by[a["cell"]][a["alias"]]=a
    for k,cell in by.items():
        a,b=cell[False],cell[True]
        if a["record_sha"]!=b["record_sha"]:
            raise ValueError((v,k,a,b))
        print(v,k,a["input_B"],b["input_B"],b["record_B"],1,b["prep_ns"],b["alias_rows"],b["alias_pages"],sep="\t")
