#!/usr/bin/env python3
"""Read the original R payloads; characterize why numeric wins do or do not affect whole files."""
from pathlib import Path
from collections import Counter
import math
import struct

def u(b,p):
    v=0
    for k in range(10):
        x=b[p];p+=1
        v|=(x&127)<<(7*k)
        if x<128:return v,p
    raise ValueError("varint")

def rows(b):
    n,p=u(b,0)
    out=[]
    for _ in range(n):
        k=b[p:p+16];p+=16
        a,p=u(b,p);c,p=u(b,p);f,p=u(b,p)
        out.append((k,a,c,f))
    assert p==len(b)
    return out

def scaled(value,t):
    f=struct.unpack('<d',struct.pack('<Q',value))[0]
    if not math.isfinite(f):return False
    f*=t
    if not (-(1<<52)<=f<=1<<52):return False
    i=(math.floor(f+.5) if f>=0 else math.ceil(f-.5))
    return struct.unpack('<Q',struct.pack('<d',i/t))[0]==value

print('split\tfamily\trows\tstock_frame\t16B_per_key\tkey_prefix_raw_savings\tunique_cost_pairs\tmost_common_pair\tadjacent_equal\tpresent_whole\tsparse_scale_best\twhole_scale_best')
for f in sorted(Path('captures').glob('*/*.raw')):
    rr=rows(f.read_bytes());n=len(rr)
    pairs=[r[1:] for r in rr]
    keys=[bytes(16)]+[r[0] for r in rr]
    same=sum(a==b for a,b in zip(pairs,pairs[1:]))
    prefs=0
    for a,b in zip(keys,keys[1:]):
        for x,y in zip(a,b):
            if x!=y:break
            prefs+=1
    fit=[max(sum(scaled(r[col],k) for r in rr) for k in (1,10,100,1000,10**4,10**5,10**6)) for col in (1,2)]
    print(f.parent.name,f.stem,n,f.with_suffix('.rgpc').stat().st_size,16*n,prefs-n,len(set(pairs)),Counter(pairs).most_common(1)[0][1],same,sum(r[3] for r in rr),*fit,sep='\t')
