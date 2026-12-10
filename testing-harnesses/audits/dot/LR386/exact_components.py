"""Re-create exact Git recipe table and native index bytes from strict packs."""
from pathlib import Path
import hashlib
import subprocess
import sys
import re

base=Path(__file__).resolve().parent.parent
headers=[b'\x78\x9c',b'\x78\x01',b'\x78\x5e',b'\x78\xda']
def uv(v):
    a=bytearray()
    while v>=128:
        a.append((v&127)|128);v>>=7
    a.append(v)
    return bytes(a)
def decode(p,git,hs):
    raw=p.read_bytes()
    w=hashlib.sha1 if hs==20 else hashlib.sha256
    assert raw[:4]==b'PACK' and w(raw[:-hs]).digest()==raw[-hs:]
    rows=[]
    for line in subprocess.check_output(git+['verify-pack','-v',str(p.with_suffix('.idx'))],text=True).splitlines():
        f=line.split()
        if len(f) in (5,7) and len(f[0])==2*hs and f[3].isdigit() and f[4].isdigit():
            rows.append((int(f[4]),int(f[3]),bytes.fromhex(f[0])))
    rows.sort()
    assert rows[0][0]==12 and len(rows)==int.from_bytes(raw[8:12],'big')
    n=len(rows)
    ords={off:i for i,(off,size,oid) in enumerate(rows)}
    meta=bytearray([0xa1,1 if hs==20 else 2]);meta+=uv(int.from_bytes(raw[4:8],'big'))+uv(n)
    parts=bytearray(uv(n));idx=[]
    for i,(o,total,oid) in enumerate(rows):
        stop=o+total
        assert stop==(rows[i+1][0] if i+1<n else len(raw)-hs)
        h=raw[o];kind=(h>>4)&7;length=h&15;shift=4;pos=o+1
        while h&128:
            h=raw[pos];pos+=1;length|=(h&127)<<shift;shift+=7
        basewire=b''
        if kind==6:
            x=raw[pos];pos+=1;d=x&127
            while x&128:
                x=raw[pos];pos+=1;d=((d+1)<<7)|(x&127)
            basewire=uv(i-ords[o-d])
        elif kind==7:
            basewire=raw[pos:pos+hs];pos+=hs
        else:
            assert 1<=kind<=4
        zhead=raw[pos:pos+2]
        code=headers.index(zhead) if zhead in headers else 7
        meta.append(kind|(code<<4))
        if code==7:meta+=zhead
        meta+=basewire+uv(length)+uv(1)
        comp=hashlib.sha256(raw[pos:stop]).digest()
        parts+=comp+uv(stop-pos)
        idx.append((oid,comp))
    assert len(set(o for o,c in idx))==n
    table=uv(len(meta))+meta+parts
    rawidx=b''.join(o+c for o,c in sorted(idx))
    return table,rawidx

expected={}
for group in ("hash-paired","release-paired"):
    cfg=[]
    if group=="hash-paired":
        for family in ("git","libarchive"):
            for kind in ("ofs","ref"):
                cfg.append((base/'ma820/source/testing-harnesses/z3/gitz3/testdata'/f'{family}-{kind}.pack',['git'],20))
                cfg.append((base/'ma842/fixtures'/f'{family}-h256-{kind}.pack',['git','-C',str(base/'ma842/tmp'/family)],32))
    else:
        for family in ("jq","nginx","curl"):
            for kind in ("ofs","ref"):
                cfg.append((base/'ma849/fixtures'/f'natural-{family}-{kind}.pack',['git','-C',str(base/'ma849/tmp'/family)],20))
    allmeta,allidx,uniqmeta,uniqidx=0,0,{},{}
    for p,git,hs in cfg:
        table,idx=decode(p,git,hs)
        td,xd=hashlib.sha256(table).hexdigest(),hashlib.sha256(idx).hexdigest()
        allmeta+=len(table);allidx+=len(idx)
        uniqmeta[td]=len(table);uniqidx[xd]=len(idx)
        expected[p.stem]=(td,xd)
        print(f"{p.stem} geometry_table={len(table)} unique_index_B={len(idx)} table={td} index={xd}")
    print(group,f"recipe {allmeta}->{sum(uniqmeta.values())} ({len(uniqmeta)}/{len(cfg)})",
          f"index {allidx}->{sum(uniqidx.values())} ({len(uniqidx)}/{len(cfg)})")
if len(sys.argv)>1:
    found={}
    for name,td,xd in re.findall(r'MA855 digest name=(\S+) table=([a-f0-9]+) index=([a-f0-9]+)',Path(sys.argv[1]).read_text()):
        found[name]=(td,xd)
    assert found==expected, (sorted(set(expected)-set(found)),[(k,expected[k],v) for k,v in found.items() if expected[k]!=v])
    print("native exact metadata/index SHA matches",len(found))
