"""Physical comparison, not a native magazine format or crash qualification."""
from pathlib import Path
import itertools
import os
import sys
import tempfile

s=Path(sys.argv[1]).read_text()
tail="\nfor family in sorted(Path(sys.argv[1]).iterdir()):"
assert s.count(tail)==1
ns={}
exec(compile(s.split(tail)[0],sys.argv[1],"exec"),ns)
make=ns["make"];packkey=ns["I"];header=ns["H"];magic=ns["VERSION"]
sha256=ns["sha256"];checked=ns["checked"];fswrite=ns["fswrite"]

def makebits(index,alive):
    n=len(alive); b=bytearray((n+7)//8)
    for i,x in enumerate(alive):
        if x:b[i//8]|=1<<(i%8)
    payload=header.pack(magic,n,len(b),sha256(index).digest())+b
    return payload+sha256(payload).digest()

def replace(p,data):
    tmp=p.with_name(p.name+".tmp")
    fswrite(tmp,data)
    os.replace(tmp,p)
    return len(data)

def measured(job):
    fam,cap,kind=job
    want=set((fam/"retained.txt").read_text().splitlines())
    src,groups,ix,vis,need=make(fam/"before",cap,kind,want)
    native=sum(x.stat().st_blocks*512 for x in (fam/"before").iterdir() if x.name in want)
    records=[]
    for i,(k,v,fname) in enumerate(src):
        ordinal=i*packkey.size
        records.append((packkey.unpack_from(ix,ordinal),v,fname,ix[ordinal:ordinal+packkey.size]))
    for mode in ("global","segment"):
        with tempfile.TemporaryDirectory() as name:
            root=Path(name)
            if mode=="global":
                buckets={0:records}
            else:
                buckets={}
                for row in records:
                    buckets.setdefault(row[0][1],[]).append(row)
            for part,data in enumerate(groups):
                fswrite(root/f"{part}.pack",data[1])
            for k,indexed in buckets.items():
                idx=b"".join(x[3] for x in indexed)
                fswrite(root/f"{k}.idx",idx)
                fswrite(root/f"{k}.live",makebits(idx,[True]*len(indexed)))
            b0=sum(x.stat().st_blocks*512 for x in root.iterdir())
            changed,writes,deadpack=0,0,0
            for part in range(len(groups)):
                if part not in need:
                    (root/f"{part}.pack").unlink()
                    deadpack+=1
            for k,indexed in buckets.items():
                flags=[x[2] in want for x in indexed]
                if not any(flags) and mode=="segment":
                    (root/f"{k}.idx").unlink();(root/f"{k}.live").unlink()
                    continue
                if not all(flags):
                    idx=(root/f"{k}.idx").read_bytes()
                    writes+=replace(root/f"{k}.live",makebits(idx,flags))
                    changed+=1
            actual=set()
            for k,indexed in buckets.items():
                ixf=root/f"{k}.idx"
                if not ixf.exists():
                    assert all(x[2] not in want for x in indexed)
                    continue
                idx=ixf.read_bytes()
                mask=checked((root/f"{k}.live").read_bytes(),idx)
                for i,(r,encoded,fname,oldidx) in enumerate(indexed):
                    if not mask[i//8]&(1<<(i%8)):continue
                    key,id,off,n=packkey.unpack_from(idx,i*packkey.size)
                    if (key,id,off,n)!=r or fname not in want:raise ValueError("unexpected visible key")
                    with (root/f"{id}.pack").open("rb") as file:
                        file.seek(off)
                        if file.read(n)!=encoded:raise ValueError("bad live payload")
                    actual.add(fname)
            if actual!=want:raise ValueError("lost retained identity")
            after=sum(x.stat().st_blocks*512 for x in root.iterdir())
            print(f"family={fam.name} cap={cap} kind={kind} mode={mode} all={len(src)} survivors={len(want)} native={native} initial={b0} after={after} mask_updates={changed} bytes_written={writes} segments_dropped={deadpack} exact=true")
for f in sorted(Path(sys.argv[2]).iterdir()):
    if f.is_dir():
        for cap,kind in itertools.product((32768,131072,524288),(False,True)):
            measured((f,cap,kind))
