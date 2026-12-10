"""Measure exact zlib stream reuse and raw representation table overhead (not physical disk)."""
from pathlib import Path
import hashlib
import subprocess

base=Path(__file__).resolve().parent.parent
known={b'\x78\x9c',b'\x78\x01',b'\x78\x5e',b'\x78\xda'}
def soft_bytes(n):
    return max(1,(n.bit_length()+6)//7)

def parse_index(p,git,hs):
    raw=p.read_bytes()
    assert raw[:4]==b'PACK' and raw[-hs:]==(hashlib.sha1 if hs==20 else hashlib.sha256)(raw[:-hs]).digest()
    span=[]
    for row in subprocess.check_output(git+['verify-pack','-v',str(p.with_suffix('.idx'))],text=True).splitlines():
        a=row.split()
        if len(a) in (5,7) and len(a[0])==2*hs and a[3].isdigit() and a[4].isdigit():
            span.append((int(a[4]),int(a[3])))
    span.sort()
    n=len(span)
    assert n==int.from_bytes(raw[8:12],'big') and span[0][0]==12
    o={p:i for i,(p,s) in enumerate(span)}
    table=2+soft_bytes(int.from_bytes(raw[4:8],'big'))+soft_bytes(n)
    tail=len(raw)-hs
    spans=[]
    for i,(p,s) in enumerate(span):
        end=p+s
        assert end==(span[i+1][0] if i+1<n else tail)
        pos=p+1
        v=raw[p];kind=(v>>4)&7;size=v&15;shift=4
        while v&128:
            v=raw[pos];pos+=1;size|=(v&127)<<shift;shift+=7
        if kind==6:
            v=raw[pos];pos+=1;distance=v&127
            while v&128:
                v=raw[pos];pos+=1;distance=((distance+1)<<7)|(v&127)
            table+=soft_bytes(i-o[p-distance])
        elif kind==7:
            pos+=hs;table+=hs
        else:
            assert 1<=kind<=4
        table+=1+2*(raw[pos:pos+2] not in known)+soft_bytes(size)+1
        spans.append((pos,end))
    disk_table=soft_bytes(table)+table+soft_bytes(n)+sum(32+soft_bytes(b-a) for a,b in spans)
    return (len(raw),tail,disk_table+12*n+176,disk_table,
            sum(b-a for a,b in spans),spans,[b for a,b in spans])

def pairs(family):
    if family=="release-paired":
        return [(base/'ma849/fixtures'/f'natural-{k}-{b}.pack',['git','-C',str(base/'ma849/tmp'/k)],20,b)
                for k in ('jq','nginx','curl') for b in ('ofs','ref')]
    xs=[(base/'ma820/source/testing-harnesses/z3/gitz3/testdata'/f'{k}-{b}.pack',['git'],20,b)
        for k in ('git','libarchive') for b in ('ofs','ref')]
    xs.extend((base/'ma842/fixtures'/f'{k}-h256-{b}.pack',['git','-C',str(base/'ma842/tmp'/k)],32,b)
              for k in ('git','libarchive') for b in ('ofs','ref'))
    return xs
for family in ("hash-paired","release-paired"):
  for wire in ("all","ofs","ref"):
    parts={};raw_table=raw_idx=whole=stream_sum=0;total_parts=0
    for path,git,hs,kind in pairs(family):
      if wire!="all" and kind!=wire:continue
      full,tail,plan,table,stream,spans,_=parse_index(path,git,hs)
      raw=path.read_bytes()
      whole+=full;raw_table+=table;raw_idx+=len(spans)*(32+hs)
      stream_sum+=stream;total_parts+=len(spans)
      for lo,hi in spans:
        d=hashlib.sha256(raw[lo:hi]).digest()
        assert parts.get(d,hi-lo)==hi-lo
        parts[d]=hi-lo
    distinct=sum(parts.values())
    print(family,wire,f"whole={whole} serialized_streams={stream_sum} unique_streams={distinct}",
          f"pieces={total_parts}/{len(parts)} raw_recipe_tables={raw_table} raw_native_indexes={raw_idx}",
          f"serialized_without_CDC_or_metadata_compression={distinct+raw_table+raw_idx}")
