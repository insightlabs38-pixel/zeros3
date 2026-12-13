#!/usr/bin/env python3
"""Reversible byte accounting of native pack index alternatives; never writes a pack."""
import argparse
from collections import Counter, defaultdict
import hashlib
import json
from pathlib import Path
import struct
import zlib

def crc32c_table():
    table=[]
    for i in range(256):
        c=i
        for _ in range(8):
            c=(c>>1)^((c&1)*0x82f63b78)
        table.append(c)
    return table
table=crc32c_table()

def crc(data):
    c=0xffffffff
    for b in data:
        c=(c>>8)^table[(c^b)&255]
    return c^0xffffffff

def p24(v): return v.to_bytes(3,'little')
def u(data): return int.from_bytes(data,'little')

def one(p):
    f=p.read_bytes()
    ft=f[-64:]
    version=u(f[4:6])
    assert version in (1,2) and f[:4]==b'ZSPK' and ft[:4]==b'ZSPF'
    assert not any(f[6:16]) and u(ft[4:6])==version and not any(ft[6:8])
    n,at=struct.unpack_from('<QQ',ft,8)
    body=f[:-64]
    body_hash=hashlib.sha256(body).digest()
    assert body_hash==ft[24:56] and body_hash.hex()==p.stem
    ix=body[at:]
    assert len(ix)==52*n and crc(ix)==u(ft[56:60]) and crc(ft[:60])==u(ft[60:64])
    assert at>=16
    rows=[]
    rh=16 if version==2 else 44
    expected=16
    for digest,off,stored,logical,codec,reserved in struct.iter_unpack('<32sQIIB3s',ix):
        assert reserved==bytes(3) and expected+rh==off and 0<stored<=1<<18 and 0<logical<=1<<18
        if version==2:
            h=digest[:8]+p24(logical)+p24(stored)+bytes([codec,0])
        else:
            h=digest+struct.pack('<IIB3x',logical,stored,codec)
        assert f[expected:off]==h
        rows.append((digest,off,stored,logical,codec))
        expected=off+stored
    assert expected==at

    offsets=4 if at<1<<32 else 8
    fixed=bytearray()
    for sha,off,ss,ll,co in rows:
        fixed+=sha+off.to_bytes(offsets,'little')+p24(ss)+p24(ll)+bytes([co])
    def canon(sha,off,ss,ll,co):
        return struct.pack('<32sQIIB3x',sha,off,ss,ll,co)
    recon=bytearray()
    stride=39+offsets
    for q in range(0,len(fixed),stride):
        r=fixed[q:q+stride];i=32+offsets
        recon+=canon(r[:32],u(r[32:i]),u(r[i:i+3]),u(r[i+3:i+6]),r[i+6])
    assert recon==ix

    anchor_cost=8 # global encoding/geometry marker charge
    frames_cost=8
    zlib_cost=8
    recon=bytearray()
    for lo in range(0,n,32):
        group=rows[lo:lo+32]
        starts=group[0][1].to_bytes(8,'little')
        lengths=b''.join(p24(v[2]) for v in group)
        values=b''.join(v[0]+p24(v[3])+bytes([v[4]]) for v in group)
        anchor_cost+=len(starts)+len(lengths)+len(values)
        anchor=u(starts)
        for k in range(len(group)):
            v=values[k*36:(k+1)*36]
            ss=u(lengths[k*3:k*3+3])
            recon+=canon(v[:32],anchor,ss,u(v[32:35]),v[35])
            anchor+=ss+rh

        old=ix[lo*52:(lo+len(group))*52]
        z=zlib.compress(old,6)
        if len(z)<len(old):
            assert zlib.decompress(z)==old
            size=len(z)
        else:
            size=len(old)
        # Per-frame directory offset/check and raw-vs-coded flag.
        frames_cost+=size+9
    assert recon==ix
    # Whole-index compression is a lower-overhead sequential control,
    # not a random-access alternative.
    z=zlib.compress(ix,6)
    assert zlib.decompress(z)==ix
    zlib_cost+=min(len(z),len(ix))
    return dict(path=p.name,sha256=hashlib.sha256(f).hexdigest(),version=version,rows=n,
                codecs=dict(Counter(r[4] for r in rows)),total=len(f),
                stock=len(ix),fixed=len(fixed)+8,anchored=anchor_cost,frames=frames_cost,whole_zlib=zlib_cost)

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('group')
p.add_argument('files',type=Path,nargs='+')
a=p.parse_args()
cases=[one(f) for f in sorted(a.files)]
total={k:sum(x[k] for x in cases) for k in ('rows','total','stock','fixed','anchored','frames','whole_zlib')}
total['packs']=len(cases)
total['saved_pct_of_pack']={k:100*(total['stock']-total[k])/total['total'] for k in ('fixed','anchored','frames','whole_zlib')}
print(json.dumps(dict(group=a.group,summary=total,cases=cases),indent=2))
