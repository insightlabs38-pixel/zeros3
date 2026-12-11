"""Trace model: transfer physical pages, never less than a whole verification unit."""
import argparse
from collections import OrderedDict
from pathlib import Path
import random
import sys
import zlib
for folder in ("lr514","LR514"):
    sys.path.insert(0,str(Path(__file__).resolve().parents[1]/folder))
from layout import FRAGMENT,load_tar

def projected(bodies,raw):
    at=0; extents=[]
    for b in bodies:
        n=len(b)
        if raw:
            # Ideal aligned raw verification units: compressed unit
            # packing is evaluated independently, below.
            at=(at+FRAGMENT-1)//FRAGMENT*FRAGMENT
            n=FRAGMENT
        else:
            c=zlib.compress(b,3)
            if len(c)<n:
                assert zlib.decompress(c)==b
                n=len(c)
            at+=24  # model record framing, not a real pack geometry
        extents.append((at,at+n))
        at+=n
    return extents

def build_trace(parts,bodies,kind):
    active=[p for p in parts if sum(len(bodies[j]) for j in p)>=4096]
    r=random.Random(521)
    indices=list(range(len(active)));r.shuffle(indices)
    out=[]
    for k in range(2048):
        i=r.randrange(len(active))
        if kind=="cluster":
            i=indices[int(r.random()**3*len(active))]
        p=active[i]
        length=(len(p)-1)*FRAGMENT+len(bodies[p[-1]])
        length_req=4096 if k%8 else min(65536,length)
        off=r.randrange(length-length_req+1)
        out.append(p[off//FRAGMENT:(off+length_req-1)//FRAGMENT+1])
    return out

def simulate(extents,reqs,width,budget):
    wire=calls=hits=misses=0
    cache=OrderedDict()
    used=0;charge=width+64  # approximate accounting per cached page
    for target in reqs:
        pages=set()
        for j in target:
            a,b=extents[j]
            assert b>a
            pages.update(range(a//width,(b-1)//width+1))
        need=[]
        for k in sorted(pages):
            if k in cache:
                cache.move_to_end(k);hits+=1
            else:
                need.append(k);misses+=1
                if charge<=budget:
                    while used+charge>budget:
                        cache.popitem(last=False);used-=charge
                    cache[k]=1;used+=charge
        wire+=len(need)*width
        calls+=sum(i==0 or need[i-1]+1!=v for i,v in enumerate(need))
    return wire,calls,hits,misses,used

def main(p):
    bodies,_,parts,_=load_tar(p)
    print("fixture",p.name,"payloads",len(bodies),flush=True)
    print("encoding locality width_KiB cap_KiB source_bytes coalesced_runs hits misses charged",flush=True)
    for raw in (True,False):
        extents=projected(bodies,raw)
        for typ in ("uniform","cluster"):
            req=build_trace(parts,bodies,typ)
            for cap in (0,256<<10,2<<20):
                for width in (8192,16384,32768):
                    print("raw" if raw else "compressed",typ,width//1024,cap//1024,
                          *simulate(extents,req,width,cap),flush=True)

if __name__=="__main__":
    a=argparse.ArgumentParser()
    a.add_argument("archives",nargs="+",type=Path)
    for p in a.parse_args().archives:main(p)
