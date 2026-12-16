"""Footprint-independent record/body price thresholds on the captured loader traces."""
from pathlib import Path
import json,sys
from fractions import Fraction
def fmt(x): return str(x) if isinstance(x,str) else str(x.numerator)+"/"+str(x.denominator)
def choose(saving,extra):
    if saving==0 and extra==0: return "tied"
    if saving>=0 and extra<=0: return "candidate-dominates"
    if saving<=0 and extra>=0: return "unsplit-dominates"
    x=fmt(Fraction(saving,extra))
    return ("candidate-if-unit-frame-price-below-"+x if extra>0 else "candidate-if-unit-frame-price-above-"+x)
rows=[json.loads(x) for x in Path(sys.argv[1]).read_text().splitlines()]
assert len(rows)==36
for r in rows:
    if r['query'] not in ('metadata','one-last','wide-all','selective'):continue
    for name in ('body-inline8','end16384','end65536'):
        a,b=r['layouts']['unsplit'],r['layouts'][name]
        for locality in ('cold','union'):
            bytes_delta=a[locality+'_bytes']-b[locality+'_bytes']
            frame_delta=b[locality+'_frames']-a[locality+'_frames']
            print(r['columns'],r['profile'],r['query'],name,locality,bytes_delta,frame_delta,choose(bytes_delta,frame_delta))
