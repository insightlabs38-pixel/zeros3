#!/usr/bin/env python3
from pathlib import Path
import sys

def read(path):
    tables=[{},{}]
    for l in Path(path).read_text().splitlines():
        k="MA4238 cache " if "MA4238 cache " in l else "MA4238 load " if "MA4238 load " in l else None
        if not k:
            continue
        d=dict(s.split("=",1) for s in l.split(k,1)[1].split())
        i=int(k.endswith("load "))
        if i and d["zn7"]!="true":
            continue
        key=d["family"],int(d["index"]),int(d["width"]),d["mode"]
        assert key not in tables[i]
        fields=("packed","calls","loose","loose_calls") if i else ("raw_base","raw_calls","input","decode_calls","high_cache")
        tables[i][key]=tuple(int(d[f]) for f in fields)
    assert set(tables[0])==set(tables[1]) and len(tables[0])==80
    return tables

ordinary,race=map(read,sys.argv[1:])
assert ordinary==race
base,packed=ordinary
print("family version width alternative raw_bytes old:new raw_calls old:new packed_bytes old:new retained_bytes")
for fam,index,width,mode in sorted(base):
    if mode not in ("carry","carry16"):
        continue
    ctl="stock" if mode=="carry" else "fresh16"
    key=(fam,index,width,mode);ref=(fam,index,width,ctl)
    a,b=base[ref],base[key]
    assert 0<=b[-1]<=256<<10 and a[2:4]==b[2:4]
    assert packed[ref]==packed[key] and b[0]<=a[0]
    if mode=="carry" and width>131072:
        assert base[fam,index,width,"reuse"][:4]==b[:4]
    if width==524288:
        assert a[0]>b[0] and a[1]-b[1]==7
    x,y=packed[ref][0],packed[key][0]
    print(fam,"restored-signed" if index==3 else "archived-native",width,mode,f"{a[0]}:{b[0]}",f"{a[1]}:{b[1]}",f"{x}:{y}",b[-1])
