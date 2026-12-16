"""Summarize exact extended model-window native receipts."""
from pathlib import Path
import re

D=Path(__file__).resolve().parent
types={"olmo":"F32", "pythia":"F32", "olmo-instruct":"BF16"}
widths=(16384,32768,65536,131072,262144)
work=("edges","scatter","dense","wide")
for phase in ("focus","race"):
    fields={}; layout={}
    log=(D/"raw"/f"{phase}.log").read_text()
    assert log.count("MA4098 exact:")==3
    for l in log.splitlines():
        if "MA4098 ranges " in l:
            val=dict(re.findall(r"(\w+)=([a-zA-Z0-9_-]+)",l))
            k=(val["family"],int(val["window"]),val["workload"])
            assert k not in fields
            fields[k]=(int(val["requested"]),int(val["stored"]),int(val["chunks"]))
        elif "MA4098 width " in l:
            val=dict(re.findall(r"(\w+)=([a-zA-Z0-9_-]+)",l))
            k=(val["family"],int(val["mode"].split("-")[1]))
            assert k not in layout
            layout[k]=(int(val["regular"]),int(val["alloc"]),int(val["files"]))
    assert set(fields)=={(f,w,k) for f in types for w in widths for k in work}
    assert set(layout)=={(f,w) for f in types for w in widths}
    print(f"{phase} family dtype window apparent allocated files edge_bytes edge_ratio scatter_bytes scatter_ratio dense_bytes dense_ratio wide_bytes wide_ratio")
    for f in types:
        for w in widths:
            scaled=[]
            for k in work:
                req,a,ra=fields[f,w,k];ref,b,rb=fields[f,262144,k]
                assert req==ref and req>0 and a>0 and b>0 and ra>0 and rb>0
                scaled.extend((a,f"{a/b:.3f}"))
            print(phase,f,types[f],w,*layout[f,w],*scaled)
