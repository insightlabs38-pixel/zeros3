#!/usr/bin/env python3
from pathlib import Path
from runpy import run_path
import json,sys
price=run_path(str(Path(__file__).resolve().parent.parent/"lr1012/trace.py"))["price"]
rows=[json.loads(l) for l in Path(sys.argv[1]).read_text().splitlines()]
assert len(rows)==48 and len({(r["fixture"],r["pre_buffer"],r["action"]) for r in rows})==48
assert all(r["result_exact"] for r in rows)
print("metadata fixture footer total_gets file_bytes body_repeat End64_source End16Tail_source difference")
for f in sorted({r["fixture"] for r in rows}):
    a=[r for r in rows if r["fixture"]==f]
    r=a[0]
    ext=r["extents_open"]
    assert all(q["extents_open"]==ext for q in a)
    total,footer=r["object_size"],r["footer"]
    assert ext[0]==[total-min(65536,total),min(65536,total)]
    if len(ext)>1:
        assert len(ext)==2 and ext[1]==[total-footer,footer-8]
    body=footer-8
    p=max(0,body-((16<<10)-8))
    end64=sorted({0,*range(body%65536,body,65536),body})
    terminal=sorted({0,*range(p%65536,p,65536),p,body})
    x=price(ext,total,body,list(zip(end64,end64[1:])))
    y=price(ext,total,body,list(zip(terminal,terminal[1:])))
    assert x["union_bytes"]==y["union_bytes"]==body
    print(f,footer,len(ext),r["open_bytes"], x["demand"]-footer,x["cold_bytes"],y["cold_bytes"],y["cold_bytes"]-x["cold_bytes"])
print("projection fixture action off_calls:on_calls off_bytes:on_bytes")
for f in sorted({r["fixture"] for r in rows}):
    for t in ("first","ends"):
        a,b=sorted((r for r in rows if (r["fixture"],r["action"])==(f,t)),key=lambda r:r["pre_buffer"])
        print(f,t,f'{len(a["extents_query"])}:{len(b["extents_query"])}',f'{a["query_bytes"]}:{b["query_bytes"]}')
