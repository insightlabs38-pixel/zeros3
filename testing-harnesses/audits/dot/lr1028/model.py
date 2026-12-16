#!/usr/bin/env python3
from pathlib import Path
from runpy import run_path
import json

root=Path(__file__).resolve().parent.parent
price=run_path(str(root/"lr1012/trace.py"))["price"]

def frames(body, tails):
    prefix=body-max(tails)
    b=sorted({0,*range(prefix%65536,prefix,65536),*(body-t for t in tails),body})
    return list(zip(b,b[1:]))

def profile_types():
    for client,stage in (("duckdb1.4.2","lr1012"),("duckdb2.0.1","lr1018")):
        for l in (root/stage/"observations.jsonl").read_text().splitlines():
            row=json.loads(l)
            if row["query"]=="metadata" and row["profile"] in ("default","prefetch-off"):
                spans=row["source"]
                yield client+":"+row["profile"],row["fixture"],max(a+n for a,n in spans),row["parquet_footer"],spans
    for l in (root/"lr1024/observations.jsonl").read_text().splitlines():
        row=json.loads(l)
        if row["action"]=="metadata" and not row["pre_buffer"] and row["footer"]>65536:
            yield "arrow26",row["fixture"],row["object_size"],row["footer"]-8,row["extents_open"]

print("trace fixture End64_bytes/frames Tail16_bytes/frames Joint_bytes/frames unionB_all")
count=0
for c,f,total,body,spans in sorted(profile_types()):
    sizes=[price(spans,total,body,frames(body,t)) for t in ((65536,), (16384-8,), (65536-8,16384-8))]
    assert all(x["union_bytes"]==body for x in sizes)
    print(c,f,*(f'{x["cold_bytes"]}/{x["cold_frames"]}' for x in sizes),body)
    count+=1
assert count==10
