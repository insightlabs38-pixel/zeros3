"""Reduce the native ext4 kind-8 receipts without conflating file blocks and codec I/O."""
import argparse
from collections import defaultdict
from pathlib import Path
import re

HERE=Path(__file__).resolve().parent.parent
MOUNTS=("qwen","smol","olmo")
WIDTHS=(16384,65536,262144)
WORK=("edges","scatter","dense")

def scan(p,tag,kind,keys):
    if not p.exists():raise RuntimeError(f"missing completed receipt {p}")
    rows={}
    for ls in p.read_text().splitlines():
        if f"{tag} {kind} " not in ls:continue
        vals=dict(re.findall(r"([A-Za-z0-9_]+)=([A-Za-z0-9_-]+)",ls.split(f"{tag} {kind} ",1)[1]))
        slots=tuple(vals.pop(k) for k in keys)
        if slots in rows:raise RuntimeError(f"duplicate {tag} row {slots}")
        rows[slots]={k:int(v) for k,v in vals.items()}
    return rows

def div(a,b):
    if not b:return "—"
    return f"{a/b:.3f}×"

def baseline(phase):
    p=HERE/"ma4056"/"raw"/f"{phase}.log"
    rows=scan(p,"MA4056","baseline",("family","mode"))
    assert set(rows)=={(f,m) for f in MOUNTS for m in ("cdc","model")},rows
    for f in MOUNTS:
        c,m=(rows[f,k] for k in ("cdc","model"))
        assert c["input"]==m["input"] and c["range_requested"]==m["range_requested"]
        assert m["codec_source_bytes"]>0
        print(phase,f,c["regular"],m["regular"],c["alloc"],m["alloc"],div(m["alloc"],c["alloc"]),
            m["range_requested"],m["codec_source_bytes"],div(m["codec_source_bytes"],m["range_requested"]))

def windows(phase):
    p=HERE/"ma4058"/"raw"/f"{phase}.log"
    q=scan(p,"MA4058","ranges",("family","window","workload"))
    b=scan(p,"MA4058","width",("family","mode"))
    assert set(q)=={(f,str(w),k) for f in MOUNTS for w in WIDTHS for k in WORK},q
    assert set(b)=={(f,f"model-{w}") for f in MOUNTS for w in WIDTHS},b
    for f in MOUNTS:
        for w in WIDTHS:
            cur=b[f,f"model-{w}"]
            stock=b[f,f"model-{WIDTHS[-1]}"]
            vals=[]
            for k in WORK:
                c=q[f,str(w),k]
                s=q[f,str(WIDTHS[-1]),k]
                assert c["requested"]>0 and c["requested"]==s["requested"] and c["stored"]>0
                vals+= [str(c["stored"]),div(c["stored"],s["stored"])]
            print(phase,f,w,cur["regular"],cur["alloc"],div(cur["alloc"],stock["alloc"]),*vals)

def main():
    flags=argparse.ArgumentParser()
    flags.add_argument("--baseline-only",action="store_true")
    flags.add_argument("--windows-only",action="store_true")
    a=flags.parse_args()
    if not a.windows_only:
        print("phase family regular_CDC regular_model alloc_CDC alloc_model alloc_vs_CDC range_requested source_read amplification")
        for p in ("focus","race"):baseline(p)
    if not a.baseline_only:
        print("phase family window regular alloc alloc_vs_default edges edges_vs_default scatter scatter_vs_default dense dense_vs_default")
        for p in ("focus","race"):windows(p)

if __name__=="__main__":
    main()
