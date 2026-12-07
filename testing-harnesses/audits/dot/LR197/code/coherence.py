"""Charge one encoded copy until a decoded resident renders it redundant."""
from collections import OrderedDict
from pathlib import Path
from hashlib import sha256
import json,random,sys
from lr196_control import factor,simulate

def dynamic(keys,uses,wire,encoded,cost,limit,policy,ndec=64):
    idx,decoded=OrderedDict(),OrderedDict()
    used=peak=read=iMiss=dMiss=0
    for p,use in zip(keys,uses):
        if p not in idx:
            iMiss+=1
            read+=wire
            carry=policy=="pressure" or p not in decoded
            idx[p]=carry
            used+=cost+encoded*carry
            while used>limit and len(idx)>1:
                reclaim=next((q for q in decoded if idx.get(q)),None) if policy=="pressure" else None
                if reclaim is not None:
                    idx[reclaim]=False
                    used-=encoded
                else:
                    _,raw=idx.popitem(last=False)
                    used-=cost+encoded*raw
        else:
            idx.move_to_end(p)
        peak=max(peak,used)
        if not use: continue
        if p not in decoded:
            dMiss+=1
            if not idx[p]:read+=encoded
            decoded[p]=None
            if len(decoded)>ndec:decoded.popitem(last=False)
        if policy=="immediate" and idx[p]:
            used-=encoded
            idx[p]=False
    return iMiss,dMiss,read,len(idx),used,peak

def main():
    p=Path(sys.argv[1]); meta=json.loads(p.read_bytes())
    with p.with_suffix(".pack").open("rb") as f:
        f.seek(16); z=f.read(meta["read_index_bytes"])
    assert sha256(z).hexdigest()==meta["read_index_sha256"]
    n,_,proofs,_,_=factor(z)
    encoded=sum(sz for _,sz,_ in proofs)
    assert encoded
    wire=len(z); eager=wire+8*n; compact=eager-encoded+56*len(proofs)
    cap=32<<20
    print("native cost",wire,encoded,eager,compact)
    print("keys shape use policy indexMiss dictMiss stubBytes finalIndexes finalCharged peakCharged")
    for count in (64,256,512,1024):
        for shape in ("uniform","skew","drift"):
            rng=random.Random(196713)
            keys=[rng.randrange(count) if shape=="uniform" else (int(count*rng.random()**5)+(i//4000)*17*(shape=="drift"))%count for i in range(30000)]
            flags=[rng.random() for _ in keys]
            for ratio in (.25,.75):
                use=[x<ratio for x in flags]
                print(count,shape,ratio,"eager",*simulate(keys,use,wire,encoded,cap//eager,False),"- - -")
                print(count,shape,ratio,"lazy",*simulate(keys,use,wire,encoded,cap//compact,True),"- - -")
                print(count,shape,ratio,"drop-on-decode",*dynamic(keys,use,wire,encoded,compact,cap,"immediate"))
                print(count,shape,ratio,"pressure-only",*dynamic(keys,use,wire,encoded,compact,cap,"pressure"))
if __name__=="__main__":main()
