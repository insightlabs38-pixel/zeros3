"""Decode-dictionary cache sensitivity for LR515. No cache hit estimates are measured network traffic."""
import argparse
from collections import OrderedDict
from pathlib import Path
import random
import sys
import zlib
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr514"))
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"LR514"))
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr515"))
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"LR515"))
from layout import FRAGMENT, load_tar, groups_plain
from dict_model import seed,enc

def layout(archive):
    bodies,names,parts,owners=load_tar(archive)
    base=[enc(b) for b in bodies]
    final=[len(x)+8 for x in base]
    dictionaries=[]; identity=[None]*len(bodies)
    order=sorted(range(len(bodies)),key=lambda j:(Path(names[owners[j]]).suffix,names[owners[j]],j))
    for group in groups_plain(order,262144,bodies):
        if len(group)<4:continue
        d=seed(group,bodies,16384)
        sd=enc(d)
        candidates=[(j,enc(bodies[j],d)) for j in group]
        c=[(j,s) for j,s in candidates if len(s)+2<len(base[j])]
        if sum(len(base[j])-len(y)-2 for j,y in c)<=len(sd)+8:continue
        idx=len(dictionaries);dictionaries.append((len(d),len(sd)+8))
        for j,y in c:
            q=zlib.decompressobj(zdict=d)
            assert q.decompress(y)+q.flush()==bodies[j] and q.eof
            final[j]=len(y)+10
            identity[j]=idx
    f=[p for p in parts if sum(len(bodies[j]) for j in p)>=4096]
    return bodies,[len(x)+8 for x in base],final,dictionaries,identity,f

def trace(bodies,f,shape):
    rng=random.Random(516)
    indices=list(range(len(f)))
    picks=[]
    for phase in range(2):
        rng.shuffle(indices)
        for _ in range(4096):
            if shape=="uniform":
                q=rng.choice(indices)
            else:
                # Log-uniform rank selection yields about Zipf exponent 1,
                # with a different hot ranking after the midpoint.
                q=indices[min(int(len(f)**rng.random())-1,len(f)-1)]
            p=f[q]
            n=(len(p)-1)*FRAGMENT+len(bodies[p[-1]])
            j=rng.randrange(n-4095)
            picks.append(tuple(sorted({p[j//FRAGMENT],p[(j+4095)//FRAGMENT]})))
    return picks

def replay(base,final,dicts,ids,requests,cap):
    cold=OrderedDict()
    used=hits=misses=0
    baseline=[];withdict=[]
    for p in requests:
        z=sum(final[j] for j in p)
        for k in sorted({ids[j] for j in p if ids[j] is not None}):
            if k in cold:
                hits+=1;cold.move_to_end(k)
            else:
                misses+=1
                retained,stored=dicts[k]
                z+=stored
                if retained>cap:continue
                while used>cap-retained:
                    _,x=cold.popitem(last=False);used-=x
                cold[k]=retained;used+=retained
                assert used<=cap
        baseline.append(sum(base[j] for j in p))
        withdict.append(z)
    p95=lambda val:sorted(val)[(len(val)-1)*95//100]
    return hits,misses,sum(withdict),sum(baseline),p95(withdict),p95(baseline)

def run(path):
    bodies,base,final,dicts,ids,f=layout(path)
    print(path.name,"dicts",len(dicts),"model_store",sum(final)+sum(x[1] for x in dicts),"base_store",sum(base),flush=True)
    print("shape cap_kib hits misses wire base_wire p95 base_p95",flush=True)
    for shape in ("uniform","shift-zipf"):
        requests=trace(bodies,f,shape)
        for cap in (0,64,256,1024,4096):
            print(shape,cap,*replay(base,final,dicts,ids,requests,cap<<10),flush=True)

if __name__=="__main__":
    a=argparse.ArgumentParser()
    a.add_argument("archives",type=Path,nargs="+")
    for p in a.parse_args().archives:run(p)
