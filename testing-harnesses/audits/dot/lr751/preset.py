from __future__ import annotations
import argparse, collections, hashlib, math, pathlib, tarfile, time, zlib
from dataclasses import dataclass

@dataclass
class Record:
    path: str
    part: int
    digest: str
    body: bytes
    kind: str
    ext: str
    parent: str

def records(path):
    out={}
    with tarfile.open(path,'r:gz') as archive:
        for m in archive:
            if not m.isfile() or not m.size:
                continue
            name=m.name.split('/',1)[-1]
            fields=name.split('/')
            ext=pathlib.PurePosixPath(name).suffix.lower()
            parent=fields[0].lower() if len(fields)>1 else '-'
            reader=archive.extractfile(m)
            for part, b in enumerate(iter(lambda:reader.read(64*1024),b'')):
                h=hashlib.sha256(b).hexdigest()
                if h in out:
                    continue
                first=b[:1024]
                kind=("elf" if first.startswith(b"\x7fELF") else "bin" if (b"\0" in first or sum(c<9 or 13<c<32 for c in first)>max(2,len(first)//20)) else "text")
                out[h]=Record(name,part,h,b,kind,ext,parent)
    return list(out.values())

def key(r,mode):
    if mode=="global":return ("*",)
    if mode=="kind":return (r.kind,)
    if mode=="ext":return (r.kind,r.ext)
    return (r.kind,r.parent)

def dictionaries(training,mode,width):
    groups=collections.defaultdict(list)
    for r in training:
        # Context samples are public release bytes, not target-release
        # bytes; high-entropy samples are excluded with a cheap pilot.
        p=r.body[:4096]
        if len(p)>=512 and len(zlib.compress(p,1)) < len(p)*0.94:
            groups[key(r,mode)].append(r)
    out={}
    for k, rs in groups.items():
        if len(rs)<8: continue
        # Deterministic sample across the source namespace order, not an
        # oracle. Four strips per record preserve some structure.
        rs.sort(key=lambda r:(r.path,r.part))
        n=min(16,len(rs)); span=width//n
        chunks=[]
        for i in range(n):
            b=rs[(i*len(rs))//n].body
            each=min(len(b),span)//4
            if each:
                for q in range(4):
                    off=(len(b)-each)*q//3
                    chunks.append(b[off:off+each])
        d=b"".join(chunks)[-width:]
        if len(d)>=512:out[k]=d
    return out

def encode(body,level,ctx=None):
    c=zlib.compressobj(level,zlib.DEFLATED,-15,8,zlib.Z_DEFAULT_STRATEGY,ctx) if ctx else zlib.compressobj(level,zlib.DEFLATED,-15,8)
    return c.compress(body)+c.flush()

def measure(training,tests,name,level,width,mode,baseline):
    def calibration(r):
        return hashlib.sha256(r.path.encode()).digest()[0] < 64
    models=dictionaries([r for r in training if not calibration(r)],mode,width)
    allowance=collections.defaultdict(int)
    for r in training:
        if not calibration(r):continue
        k=key(r,mode)
        d=models.get(k)
        if not d:continue
        before=min(len(r.body),len(encode(r.body,level)))
        priced=len(encode(r.body,level,d))+36
        allowance[k]+=max(0,before-priced)
    admitted={k for k,d in models.items() if allowance[k]*4 > (2*len(d)+128)*5}
    paid=collections.defaultdict(lambda:[0,0,0,0])
    largest=0
    for r in tests:
        k=key(r,mode)
        d=models.get(k)
        if not d:continue
        p=encode(r.body,level,d)
        check=zlib.decompressobj(-15,zdict=d)
        rebuilt=check.decompress(p)+check.flush()
        if not check.eof or check.unused_data or hashlib.sha256(rebuilt).hexdigest()!=r.digest:
            raise ValueError((name,r.path,r.part))
        # Lower-bound projected format charge; paired copy accounts for
        # observed pack policy. Header/read charges are not engine receipts.
        improvement=baseline[r.digest]-len(p)-36
        if improvement>0:
            row=paid[k]
            row[0]+=improvement
            row[1]+=1
            row[2]+=len(r.body)
            largest=max(largest,len(d))
    useful=[(k,v,2*len(models[k])+128) for k,v in paid.items() if v[0]>(2*len(models[k])+128)]
    before=sum(baseline.values()); offered=sum(v[0] for v in paid.values())
    delta=sum(v[0]-cost for _,v,cost in useful)
    heldout_delta=sum(paid[k][0]-2*len(models[k])-128 for k in admitted)
    heldout_hits=sum(paid[k][1] for k in admitted)
    hits=sum(v[1] for _,v,_ in useful)
    ctx_bytes=sum(len(models[k]) for k,_,_ in useful)
    print(f"cohort={name} lv={level} maxdict={width} mode={mode} train={len(training)} eval={len(tests)} stock={before} built={len(models)} used={len(useful)} offers={offered} net={delta} hit={hits} preadmitted={len(admitted)} prior_net={heldout_delta} prior_hits={heldout_hits} cold_context_upper={ctx_bytes} max_context={largest}",flush=True)

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("cohort")
    ap.add_argument("train")
    ap.add_argument("test")
    args=ap.parse_args()
    train=records(args.train)
    hit={r.digest for r in train}
    all_tests=records(args.test)
    tests=[r for r in all_tests if r.digest not in hit]
    assert tests and train
    print(f"cohort={args.cohort} total_target_records={len(all_tests)} duplicate_target_records_skipped={len(all_tests)-len(tests)}",flush=True)
    for level in (1,6):
        baseline={r.digest:min(len(r.body),len(encode(r.body,level))) for r in tests}
        for width in (8192,32768):
            for mode in ("global","kind","ext","parent"):
                measure(train,tests,args.cohort,level,width,mode,baseline)
if __name__=="__main__":main()
