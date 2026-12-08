#!/usr/bin/env python3
from pathlib import Path
import sys

src=Path(sys.argv[1]).read_text()
marker="\nfor p in sorted(Path(sys.argv[1]).iterdir()):"
assert src.count(marker)==1
scope={}
# Load only the definitions from the prior audited owned scratch probe.
exec(compile(src.split(marker)[0],sys.argv[1],"exec"),scope)
alloc,materialize=scope["alloc"],scope["materialize"]
for label in sorted(Path(sys.argv[2]).iterdir()):
    retained=set((label/"retained.txt").read_text().splitlines())
    rows=[]
    wanted=set()
    for f in sorted((label/"before").iterdir()):
        k=f.name[0].encode()+bytes.fromhex(f.name[1:])
        if f.name in retained:wanted.add(k)
        payload=f.read_bytes()
        assert payload[4:37]==k
        rows.append((k,payload,alloc(f)))
    assert len(wanted)==len(retained)
    prior=sum(x[2] for x in rows)
    native=sum(p for k,_,p in rows if k in wanted)
    for c in (32768,131072,524288):
        for bykind in (False,True):
            starts,_,_,_=materialize(rows,c,bykind,True)
            dense=sum(footprint for keys,footprint in starts)
            pinned=sum(footprint for keys,footprint in starts if any(k in wanted for k in keys))
            after,n,copy,_=materialize([x for x in rows if x[0] in wanted],c,bykind,True)
            packed=sum(footprint for keys,footprint in after)
            print(f"family={label.name} cap={c} kind={bykind} entries={len(rows)} retained={len(wanted)} native_prior={prior} packed_prior={dense} native_retained={native} pinned={pinned} compacted={packed} rewrite={copy} exact=true")
