"""Price a strictly aligned terminal frame on saved real query traces."""
import json,sys
from pathlib import Path
from runpy import run_path
price=run_path(str(Path(__file__).resolve().parent/"trace.py"))["price"]
rows=[json.loads(x) for x in Path(sys.argv[1]).read_text().splitlines()]
assert len(rows)==36
for r in rows:
    if r["query"]!="metadata":continue
    body=r["parquet_footer"]
    total=max(o+n for o,n in r["source"])
    tail=(16<<10)-8
    prefix=body-tail
    # Reading the last 16 KiB of the file includes the inline trailer.
    for width in (16384,65536):
        cuts=sorted(set([0,*range(prefix%width,prefix,width),prefix,body]))
        spans=list(zip(cuts,cuts[1:]))
        p=price(r["source"],total,body,spans)
        o=r["layouts"]["end"+str(width)]
        assert p["demand"]==o["demand"]
        print(r["columns"],r["profile"],width,
              "uniform",o["cold_bytes"],o["cold_frames"],
              "client",p["cold_bytes"],p["cold_frames"],
              "union",p["union_bytes"],p["union_frames"],"pieces",len(spans))
