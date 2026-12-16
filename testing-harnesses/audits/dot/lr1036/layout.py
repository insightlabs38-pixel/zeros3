#!/usr/bin/env python3
"""Conditional suffix byte geometry for exact pinned tensor layouts."""
from pathlib import Path
import hashlib, json, sys
p=Path(sys.argv[1] if len(sys.argv)>1 else '.')
unit={'F64':8,'F32':4,'F16':2,'BF16':2,'I64':8,'I32':4,'I16':2,'I8':1,'U8':1,'BOOL':1}
def authenticated(path,info):
    b=path.read_bytes()
    assert len(b)==info['size'] and hashlib.sha256(b).hexdigest()==info['sha256']
    return b
def inspect(f,raw):
    h=8+int.from_bytes(raw[:8],'little')
    schema=json.loads(raw[8:h])
    spans=sorted((v['data_offsets'][0],v['data_offsets'][1],unit[v['dtype']])
                 for k,v in schema.items() if k!='__metadata__' and v['data_offsets'][0]!=v['data_offsets'][1])
    assert spans[0][0]==0 and spans[-1][1]==len(raw)-h
    assert all(a[1]==b[0] for a,b in zip(spans,spans[1:]))
    return f,len(raw),h,spans
layouts=[]
for f in json.loads((p/'ma4168/fixtures.json').read_text()):
    layouts.append(inspect(f['name'],authenticated(p/'ma4168/data'/f"{f['name']}.safetensors",f)))
rows=json.loads((p/'ma4196/manifest.json').read_text())
for family in ('pythia','olmo'):
    m=[x for x in rows if x['family']==family]
    step=sorted({x['step'] for x in m})[1]
    schema,spans,cursor={},[],0
    for x in m:
        if x['step']!=step:continue
        layout=dict(dtype=x['dtype'],shape=x['shape'],data_offsets=[cursor,cursor+x['count']])
        schema[x['role']]=layout
        spans.append((cursor,cursor+x['count'],unit[x['dtype']]))
        cursor+=x['count']
    h=8+len(json.dumps(schema,sort_keys=True,separators=(',',':')).encode())
    assert (family,cursor+h,h) in (('pythia',5943532,236),('olmo',6291692,236))
    layouts.append((family,cursor+h,h,spans))
piece=256<<10
def needs_suffix(at,spans,header,w,limit):
    pos=at-header
    for a,z,u in spans:
        span=w*u
        if a<pos<z and (pos-a)%span:
            remain=min(z,a+((pos-a)//span+1)*span)-pos
            return remain if remain<=limit else 0
    return 0
print('fixture bytes header tensors win_elems request aligned_pattern tested first_keeps first_bytes future_clones future_bytes final_clones final_B')
for f,size,h,spans in layouts:
    for w in (32768,65536,131072):
        for n in (128<<10,256<<10,384<<10,512<<10,1024<<10):
            if n>size:continue
            for name in ('drift','tensor_boundary'):
                if name=='drift':
                    starts=[(i*109881+h-3)%(size-n+1) for i in range(32)]
                else:
                    starts=[h+a for a,_,_ in spans if h+a+n<=size][:32]
                if not starts:continue
                kept=first=mid=mid_b=end_n=end_b=0
                for start in starts:
                    for offset in range(0,n,piece):
                        if n-offset < piece:continue
                        after=offset+piece
                        suffix=needs_suffix(start+after,spans,h,w,piece)
                        if offset==0 and after<n:
                            kept+=bool(suffix); first+=suffix
                        if after<n:
                            mid+=bool(suffix); mid_b+=suffix
                        else:
                            end_n+=bool(suffix); end_b+=suffix
                print(f,size,h,len(spans),w,n,name,len(starts),kept,first,mid,mid_b,end_n,end_b)
