"""Signed baseline retention replay with only exact slot widths changed."""
from dataclasses import replace
from pathlib import Path
import csv
import sys
from cache_model import MIB, ingest, sim
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(["trace","layout","stock_misses","projected_misses","projected_build_charge","projected_avoided_cost_ns","peak_retained"])
for f in sys.argv[1:]:
    native=ingest(f)
    b={}
    with open(f) as src:
        for r in csv.DictReader(src,delimiter="\t"):
            if r['event']=='A':
                k=int(r['id'])
                b[k]=int(r['bytes'])
    stock=sim(native,48*MIB,"lru")
    for layout in ["interleaved","split"]:
        sizes={k:(b[k]+3*(c-b[k])//4+(2 if layout=="interleaved" else 0)) if b[k]<1<<24 else c for k,c in native.sizes.items()}
        new=sim(replace(native,sizes=sizes),48*MIB,"lru")
        w.writerow([Path(f).stem,layout,stock['misses'],new['misses'],new['bytes'],stock['cost']-new['cost'],new['peak']])
