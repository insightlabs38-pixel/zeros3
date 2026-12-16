"""Global typed frame reuse counter for LR998's inert samples (model, not ccache)."""
from collections import OrderedDict
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("lr998",here.parent/'lr998'/'experiment.py')
mod=importlib.util.module_from_spec(spec)
sys.modules[spec.name]=mod
spec.loader.exec_module(mod)

def inputset(fix,data):
    rows={}
    for e in json.loads(fix.read_text()):
        b=(data/(e['name']+'.safetensors')).read_bytes()
        assert len(b)==e['size'] and hashlib.sha256(b).hexdigest()==e['sha256']
        rows[e['name']]=(mod.parse(b),b)
    return rows

def frame_trace(rows,shape,width,style):
    sets={}
    for name,(spans,raw) in rows.items():
        coded=[]
        for off,n,w in mod.layout(spans,raw,shape,width):
            data=mod.payload(raw[off:off+n],w)
            key=hashlib.sha256(data+bytes([w])).digest()
            coded.append((off,n,key,len(data)))
        hs=spans[0]
        ss=[s for s in spans[1:] if s.size]
        if style=='small':
            ds=[s for s in ss if s.size<=65536]
        elif style=='spread':
            ds=ss[::max(1,len(ss)//10)]
        else:
            ds=ss
        requests=[]
        for s in [hs]+ds:
            n=s.size if style=='whole' else min(s.size,4096)
            requests.append([(d,m,k) for off,d,m,k in coded if max(off,s.off)<min(off+d,s.off+n)])
        sets[name]=requests
    return sets

def schedule(sets,order):
    names=sorted(sets)
    if order=='isolated':
        return [q for name in names for _ in range(3) for q in sets[name]]
    if order=='object-cycle':
        return [q for _ in range(3) for name in names for q in sets[name]]
    total=max(map(len,sets.values()))
    return [sets[name][i] for _ in range(3) for i in range(total) for name in names if i<len(sets[name])]

def cache(trace,cap,admit):
    kept=OrderedDict()
    seen={}
    retained=source=hits=loads=maximum=0
    for req in trace:
        for n,id,k in req:
            if id in kept:
                kept.move_to_end(id)
                hits+=1
                continue
            source+=k
            loads+=1
            previous=seen.get(id,False)
            seen[id]=True
            if n>cap or (admit=='second-use' and not previous):
                continue
            while retained+n>cap:
                _,c=kept.popitem(last=False)
                retained-=c
            kept[id]=n
            retained+=n
            maximum=max(maximum,retained)
    assert maximum<=cap
    return dict(source=source,loads=loads,hits=hits,peak_decoded=maximum)

def main():
    rows=inputset(Path(sys.argv[1]),Path(sys.argv[2]))
    res=[]
    for width in (16<<10,64<<10):
        for style in ('small','spread','whole'):
            for shape in ('contiguous','tensor-byteshuffle','tensor-hybrid'):
                qs=frame_trace(rows,shape,width,style)
                assert all(q for seq in qs.values() for q in seq)
                for order in ('isolated','object-cycle','round-robin'):
                    seq=schedule(qs,order)
                    for c in (0,16<<10,64<<10,256<<10,1024<<10):
                        for a in ('always','second-use') if c else ('always',):
                            res.append(dict(width=width,style=style,shape=shape,order=order,budget=c,admit=a,requests=len(seq),**cache(seq,c,a)))
    assert len(res)==486
    for row in res:
        print(json.dumps(row,separators=(',',':')))

if __name__=='__main__':
    main()
