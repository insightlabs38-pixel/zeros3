"""Measure inline manifest placement and publication bytes on owned scratch copies."""
from pathlib import Path
import os,sys,struct,itertools,tempfile

def defs(p,tail):
 text=Path(p).read_text()
 if text.count(tail)!=1:raise ValueError("not expected previous probe")
 d={}; exec(compile(text.split(tail)[0],p,"exec"),d);return d
p=defs(sys.argv[1],"\nfor family in sorted(Path(sys.argv[1]).iterdir()):")
B=struct.Struct("<4sII")
I=p["I"];H=p["H"];sha=p["sha256"];magic=p["VERSION"];make=p["make"];checked=p["checked"];fswrite=p["fswrite"]

def meta(idx,flags):
 n=len(flags); mask=bytearray((n+7)//8)
 for i,b in enumerate(flags):
    if b:mask[i//8]|=1<<(i%8)
 v=H.pack(magic,n,len(mask),sha(idx).digest())+mask
 return v+sha(v).digest()

def one(fam,cap,kind,mode):
 wanted=set((fam/"retained.txt").read_text().splitlines())
 src,groups,idx,_,_=make(fam/"before",cap,kind,wanted)
 by={}
 for i,(key,b,name) in enumerate(src):
    record=I.unpack_from(idx,i*I.size)
    by.setdefault(record[1],[]).append((record,b,name,idx[i*I.size:(i+1)*I.size]))
 with tempfile.TemporaryDirectory() as root0:
    root=Path(root0)
    for j,(_,data) in enumerate(groups):
        ix=b"".join(x[3] for x in by[j])
        vis=meta(ix,[True]*len(by[j]))
        contents=B.pack(b"PH46",len(ix),len(vis))+ix+vis+data
        fswrite(root/f"{j}.pack",contents)
    before=sum(f.stat().st_blocks*512 for f in root.iterdir())
    writes=0;dirty=0;removed=0
    for j,rows in by.items():
        pos=root/f"{j}.pack"
        flags=[row[2] in wanted for row in rows]
        if not any(flags):
            pos.unlink();removed+=1;continue
        if all(flags):continue
        data=pos.read_bytes()
        m,ni,nv=B.unpack_from(data)
        if m!=b"PH46":raise ValueError("header magic")
        ix=data[B.size:B.size+ni]
        vis=meta(ix,flags)
        if len(vis)!=nv:raise ValueError("not fixed length")
        p0=B.size+ni
        if mode=="replace":
            temp=pos.with_suffix(".tmp")
            new=data[:p0]+vis+data[p0+nv:]
            fswrite(temp,new);os.replace(temp,pos)
            writes+=len(new)
        else:
            with pos.open("r+b") as f:
                f.seek(p0);f.write(vis);f.flush();os.fsync(f.fileno())
            writes+=len(vis)
        dirty+=1
    actual=set()
    for j,rows in by.items():
        path=root/f"{j}.pack"
        if not path.exists():
            if any(x[2] in wanted for x in rows):raise ValueError("dropped live segment")
            continue
        raw=path.read_bytes()
        m,ni,nv=B.unpack_from(raw)
        pos=B.size+ni;data0=pos+nv
        if m!=b"PH46" or data0>len(raw):raise ValueError("bad layout")
        ix=raw[B.size:pos];vis=checked(raw[pos:data0],ix)
        for i,(record,frame,fname,_) in enumerate(rows):
            if not vis[i//8]&(1<<(i%8)):continue
            cmp=I.unpack_from(ix,i*I.size)
            if cmp!=record or fname not in wanted:raise ValueError("live index mismatch")
            _,part,off,n=cmp
            if part!=j or data0+off+n>len(raw) or raw[data0+off:data0+off+n]!=frame:
                raise ValueError("invalid packed extent")
            actual.add(fname)
    if actual!=wanted:raise ValueError("live identity exactness")
    after=sum(x.stat().st_blocks*512 for x in root.iterdir())
    print(f"family={fam.name} cap={cap} kind={kind} mode={mode} live={len(actual)} initial={before} after={after} rewritten={writes} updated={dirty} removed={removed} exact=true")

for fam in sorted(Path(sys.argv[2]).iterdir()):
    for cap,kind,mode in itertools.product((32768,131072,524288),(False,True),("replace","inplace")):
        one(fam,cap,kind,mode)
