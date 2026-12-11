"""Follow up LR514 with independently decodable fragments plus shared dictionaries."""
import argparse
from pathlib import Path
import random
import sys
import zlib

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr514"))
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"LR514"))
from layout import FRAGMENT, load_tar, groups_plain, flags, groups_features

def enc(b,d=b""):
    if not d:
        c=zlib.compress(b,3)
    else:
        f=zlib.compressobj(3,zdict=d)
        c=f.compress(b)+f.flush()
    return c if len(c)<len(b) else b

def seed(handles,bodies,cap):
    # Small suffixes from a bounded sample; strongest modeled candidates
    # can use a cohort, not other bytes of the target outside this group.
    k=min(16,len(handles))
    size=cap//k
    return b"".join(bodies[handles[(i*len(handles))//k]][-size:] for i in range(k))[-cap:]

def evaluate(pages,bodies,baseline,req,cap):
    news=[len(b)+8 for b in baseline]
    dicts={}; mapping=[None]*len(bodies)
    for page in pages:
        if len(page)<4:continue
        d=seed(page,bodies,cap)
        # The dictionary bytes get one independent encoded record.
        ds=enc(d)
        candidates=[]
        for j in page:
            c=enc(bodies[j],d)
            if len(c)+2< len(baseline[j]):
                candidates.append((j,c))
        saving=sum(len(baseline[j])-len(c)-2 for j,c in candidates)
        if saving<=len(ds)+8:
            continue
        g=len(dicts)
        assert (zlib.decompress(ds) if ds is not d else ds)==d
        dicts[g]=len(ds)+8
        for j,c in candidates:
            if c is bodies[j]:
                decoded=c
            else:
                de=zlib.decompressobj(zdict=d)
                decoded=de.decompress(c)+de.flush()
                assert de.eof and not de.unused_data
            assert decoded==bodies[j]
            news[j]=len(c)+8+2
            mapping[j]=g
    plain_sizes=[len(b)+8 for b in baseline]
    first=[]; warm=[]; base=[]
    for a,b in req:
        targets=set((a,b))
        dd={mapping[j] for j in targets if mapping[j] is not None}
        wb=sum(news[j] for j in targets)
        warm.append(wb);first.append(wb+sum(dicts[g] for g in dd))
        base.append(sum(plain_sizes[j] for j in targets))
    def q95(v):return sorted(v)[(len(v)-1)*95//100]
    total=sum(news)+sum(dicts.values())
    return len(dicts),sum(g is not None for g in mapping),total,sum(plain_sizes),sum(first),sum(warm),sum(base),q95(first),q95(warm),q95(base)

def main(p):
    bodies,names,parts,owners=load_tar(p)
    baseline=[enc(b) for b in bodies]
    marks=flags(bodies)
    order=sorted(range(len(bodies)),key=lambda j:(Path(names[owners[j]]).suffix,names[owners[j]],j))
    eligible=[a for a in parts if sum(len(bodies[j]) for j in a)>=4096]
    rng=random.Random(514)
    req=[]
    for _ in range(2048):
        a=rng.choice(eligible)
        n=(len(a)-1)*FRAGMENT+len(bodies[a[-1]])
        off=rng.randrange(n-4096+1)
        req.append((a[off//FRAGMENT],a[(off+4095)//FRAGMENT]))
    print(p.name,"dicts selected model_bytes base_bytes cold_fetch_bytes warm_fetch_bytes base_fetch_bytes p95_cold p95_warm p95_base",flush=True)
    for mode,go in (("source",lambda:groups_plain(range(len(bodies)),262144,bodies)),
                    ("suffix",lambda:groups_plain(order,262144,bodies)),
                    ("fingerprint",lambda:groups_features(bodies,marks,262144))):
        for cap in (4096,16384):
            print(mode,cap,*evaluate(go(),bodies,baseline,req,cap),flush=True)

if __name__=="__main__":
    ap=argparse.ArgumentParser()
    ap.add_argument("archives",type=Path,nargs="+")
    for p in ap.parse_args().archives:
        main(p)
