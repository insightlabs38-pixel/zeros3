"""Produce deterministic, complete small-result equality-query traces from healthy TSDB V2 fixtures.
No service requests; query byte intervals and posting intersection are derived from actual index records.
"""
import sys, json, hashlib, struct, collections
from pathlib import Path
sys.path.insert(0,str(Path(sys.argv[1]).parent))
from reference import parse, getuv, section
src=Path(sys.argv[2]); b=src.read_bytes()
ser,li,po,lo,symbols,rows,post,offsets=parse(b)
by_ref={row[0]:row for row in rows}
by_label={(n,v):off for off,n,v in offsets}
def labeltext(k): return [x.decode("utf-8","replace") for x in k]
def record(ref):
    off=16*ref
    size,p=getuv(b,off)
    return [off,p+size+4-off]
def postings(k):
    off=by_label[k]; payload,end=section(b,off)
    refs=struct.unpack(">"+str((len(payload)-4)//4)+"I",payload[4:])
    assert list(refs)==post[k] and len(refs)==struct.unpack(">I",payload[:4])[0]
    return [off,end-off]
# Deterministic actual queries with bounded complete result sets, not random offsets
metrics=sorted((k for k in by_label if k[0]==b"__name__"), key=lambda k:(len(post[k]),k))
others=sorted((k for k in by_label if k[0] not in (b"",b"__name__")),key=lambda k:(len(post[k]),k))
small=[k for k in metrics if 1<=len(post[k])<=128]
if not small: small=[k for k in others if 1<=len(post[k])<=128]
query=[]
seen=set()
def add(keys, profile):
    ks=tuple(keys)
    if ks in seen:return False
    ids=sorted(set.intersection(*(set(post[k]) for k in keys)))
    if not 1<=len(ids)<=128:return False
    seen.add(ks)
    query.append({"profile":profile,"labels":[labeltext(k) for k in keys],"result_count":len(ids),"postings":[postings(k) for k in keys],"series":[record(ref) for ref in ids]})
    return True
# Spread small direct match queries across actual cardinality order.
for i in range(min(12,len(small))):
    add([small[i*len(small)//min(12,len(small))]],"direct")
# Each actual existing series contributes candidate two-label intersections; total
# posting sizes are capped for this local experiment, not a service limit.
step=max(1,len(rows)//512)
for ref,labels,_ in rows[::step]:
    keys=[(symbols[n],symbols[v]) for n,v in labels]
    for m in keys:
        if m[0]!=b"__name__" or len(post[m])>4096:continue
        for k in keys:
            if k[0] in (b"__name__",b"") or len(post[k])>4096:continue
            if add([m,k],"intersection"):break
        if len([q for q in query if q["profile"]=="intersection"])>=12:break
    if len([q for q in query if q["profile"]=="intersection"])>=12:break
assert query, "no small complete query traces"
sy,_,_,_,_,pt=struct.unpack(">6Q",b[-52:-4])
_,sy_end=section(b,sy);_,pt_end=section(b,pt)
data={"source_sha256":hashlib.sha256(b).hexdigest(),"source_bytes":len(b),"bootstrap":[[len(b)-52,52],[sy,sy_end-sy],[pt,pt_end-pt]],"queries":query}
Path(sys.argv[3]).write_text(json.dumps(data,separators=(",",":"))+"\n")
print(src,len(query),collections.Counter(x["profile"] for x in query),[(x["result_count"],sum(r[1] for r in x["postings"])) for x in query])
