"""Estimate observable logical range locality, never infer provider timing."""
import csv
import hashlib
import io
import json
from collections import Counter
from pathlib import Path
from fetch import HOLDOUT, SOURCES, SIZE

ROOT = Path(__file__).resolve().parent
WS = (1, 8, 20, 50, 100, 1000, 10000)
PAGE = 16384

def load(tag):
    scope=tag.removesuffix("_holdout")
    _, _, want = SOURCES[scope]
    if scope!=tag:
        _,want=HOLDOUT[scope]
    buf = (ROOT / "tmp" / f"{tag}.csv").read_bytes()
    assert len(buf)==SIZE and hashlib.sha256(buf).hexdigest()==want
    if not buf.endswith(b"\n"):
        buf = buf[:buf.rfind(b"\n")+1]
    if scope!=tag:
        buf = (ROOT / "tmp" / f"{scope}.csv").read_bytes().partition(b"\n")[0] + b"\n" + buf.partition(b"\n")[2]
    rows = []
    for row in csv.DictReader(io.StringIO(buf.decode('utf-8'))):
        ti, size, a, b, h = (int(row[k]) for k in
            ("timestamp","objectSize","rangeStart","rangeEnd","cache_hit"))
        assert row["cacheKey"] and h in [0,1] and ti > 10**12
        rows.append((ti,row["cacheKey"],size,a,b,h))
    return rows

def metrics(rows, origin_only, limit):
    selected = []
    c = Counter()
    for ti, key, size, start, end, hit in sorted(rows,key=lambda r:r[0]):
        if origin_only and hit:
            continue
        c["rows"]+=1
        if start == end == -1:
            c["whole"]+=1
            continue
        if not 0<=start<=end<size:
            c["invalid"]+=1
            continue
        c["valid_range"]+=1
        n=end+1-start
        for tag,lim in [("<=4K",4096),("<=16K",16384),("<=64K",65536)]:
            c[tag]+=n<=lim
        if limit and n > limit:
            continue
        selected.append((ti,(key,size),start,end))
    counts = {w: Counter() for w in WS}
    # Look backward at prior reads in the same key+length and time window,
    # not just the immediately preceding read. Avoid implicitly extrapolating
    # from disjoint keys or treating rounded overlap as an exact wire range.
    prior = {}
    for ti,k,a,b in selected:
        old = prior.get(k,[])
        old = [(p,x,y) for p,x,y in old if ti-p<=WS[-1]]
        for w in WS:
            refs = [(x,y) for p,x,y in old if ti-p<=w]
            d=counts[w]
            if refs:
                d["same_object"]+=1
                d["exact_span"]+=any((x,y)==(a,b) for x,y in refs)
                d["same_rounded_span"]+=any((x//PAGE,y//PAGE)==(a//PAGE,b//PAGE) for x,y in refs)
                d["page_overlap"]+=any(x//PAGE<=b//PAGE and a//PAGE<=y//PAGE for x,y in refs)
        old.append((ti,a,b)); prior[k]=old
    c["evaluated"]=len(selected)
    c["distinct_objects"]=len(prior)
    c["unique_spans"]=len({(k,a,b) for _,k,a,b in selected})
    return {"population":dict(c), "repeated_by_gap_ms": {w:{k:counts[w][k] for k in
      ("same_object","exact_span","same_rounded_span","page_overlap")} for w in WS}}

def analyse(tag):
    rows=load(tag)
    ts=[x[0] for x in rows]
    return {"trace":tag,"row_count":len(ts),"unique_ms":len(set(ts)),
      "duration_ms":max(ts)-min(ts),"inversions_in_source":sum(a>b for a,b in zip(ts,ts[1:])),
      "logical_request_shapes": {
        f"{scope}_{limit//1024}KiB" if limit else scope: metrics(rows,miss,limit)
        for scope,miss in [("all_ranges",False),("cdn_miss_ranges",True)]
        for limit in (0, 4096, 16384, 65536)}}

if __name__ == "__main__":
    for tag in (*SOURCES, *(f"{key}_holdout" for key in SOURCES)): print(json.dumps(analyse(tag),sort_keys=True))
