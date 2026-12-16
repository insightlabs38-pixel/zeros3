# nest.py DIR: for consecutive versions in DIR, rewrite only nested (list/struct-with-list) columns with snappy and with
# no compression (same writer, same row groups), then measure CDC novelty (gear 4 KiB chunks) of v[i] against v[i-1].
import sys, os, glob, hashlib, io
import pyarrow as pa, pyarrow.parquet as pq
def nested(t):
    return pa.types.is_list(t) or pa.types.is_large_list(t) or pa.types.is_map(t) or (pa.types.is_struct(t) and any(nested(f.type) for f in t))
import random
random.seed(7); G=[random.getrandbits(64) for _ in range(256)]
M=(1<<64)-1; MASK=(1<<12)-1
def chunks(b):
    h=0; s=0; out=[]
    for i,x in enumerate(b):
        h=((h<<1)+G[x])&M
        if (i-s>=1024 and (h>>52)&MASK==0) or i-s>=65536:
            out.append(b[s:i+1]); s=i+1; h=0
    if s<len(b): out.append(b[s:])
    return out
def novel(prev, cur):
    seen={hashlib.sha1(c).digest() for c in chunks(prev)}
    return sum(len(c) for c in chunks(cur) if hashlib.sha1(c).digest() not in seen)
fs=sorted(glob.glob(os.path.join(sys.argv[1],'*')))[:3]
prev={}
for f in fs:
    t=pq.read_table(f)
    cols=[n for n in t.column_names if nested(t.schema.field(n).type)]
    sub=t.select(cols)
    for comp in ('snappy','none'):
        bio=io.BytesIO(); pq.write_table(sub,bio,compression=comp); b=bio.getvalue()
        if comp in prev: print(os.path.basename(f), comp, 'size',len(b),'novel',novel(prev[comp],b), flush=True)
        else: print(os.path.basename(f), comp, 'size', len(b), 'cols', cols, flush=True)
        prev[comp]=b
