"""Synthetic immutable leaf accounting; not the production page encoder."""
import hashlib,hmac
from collections import defaultdict
from random import Random
from functools import lru_cache

TARGET=4096
HARD=16*TARGET
WIDTH=120
KEY=b'fixed research fixture no production secret'

@lru_cache(None)
def anchor(k):
    return hmac.digest(KEY,k.to_bytes(8,'big'),'sha256')[0]&15==0

def serialized(rows):
    return b''.join(k.to_bytes(8,'big')+bytes([e])*WIDTH for k,e in rows)

def leaves(rows,mode):
    emitted=[];curr=[]
    for k,v in rows:
        must_cut= len(curr)*(WIDTH+8)+WIDTH+8>HARD
        if mode in ('rank','rank-matched'):
            cutoff=TARGET if mode=='rank' else 47*(WIDTH+8)
            must_cut |=len(curr)*(WIDTH+8)>=cutoff
        if mode in ('fence','fence-matched'):
            key_range=64 if mode=='fence' else 94
            must_cut |=bool(curr and k//key_range!=curr[0][0]//key_range)
        if curr and must_cut:
            emitted.append(curr);curr=[]
        curr.append((k,v))
        if mode=='keyed' and len(curr)*(WIDTH+8)>=TARGET and anchor(k):
            emitted.append(curr);curr=[]
    if curr:emitted.append(curr)
    assert [r for p in emitted for r in p]==rows
    return emitted

def history(case,seed):
    rng=Random(seed)
    state={2*i:0 for i in range(4096)}
    yield dict(state)
    tail=max(state)+2
    for epoch in range(1,25):
        if case=='scatter-edit':
            for k in rng.sample(list(state),37): state[k]=epoch
        if case=='dense-prefix-edit':
            for i in range(240):
                k=2*(640+epoch*3+i)
                if k in state:state[k]=epoch
        if case=='early-insert':
            for i in range(1+(epoch-1)*9,1+epoch*9):state[2*i+1]=epoch
        if case=='tail-append':
            for _ in range(55):
                state[tail]=epoch;tail+=2
        if case=='front-delete':
            for k in sorted(state)[:29]:del state[k]
        if case=='dense-rekey':
            for k in sorted(state)[33:57]:del state[k]
            for _ in range(24):
                state[tail]=epoch;tail+=2
        yield dict(state)

def price(case,mode,seed):
    stored={};current=[]; new=0; loaded=0; maxpages=0; total=0
    maximum=0
    for i,g in enumerate(history(case,seed)):
        rows=sorted(g.items())
        ids=[]
        for page in leaves(rows,mode):
            data=serialized(page);assert 0<len(data)<=HARD
            id=hashlib.sha256(data).digest()
            if id in stored:assert stored[id]==data
            else:
                stored[id]=data
                if i!=0:new+=len(data)
            ids.append(id)
        roundtrip=[]
        for ident in ids:
            d=stored[ident]
            for off in range(0,len(d),WIDTH+8):
                roundtrip.append((int.from_bytes(d[off:off+8],'big'),d[off+8]))
        assert roundtrip==rows
        current=ids
        loaded+=len(ids)
        maxpages=max(maxpages,len(ids))
        maximum=max(maximum,max(len(stored[x]) for x in ids))
        total=len(rows)
    leaf_disk=sum((len(x)+4095)//4096*4096 for x in stored.values())
    return len(stored),new,leaf_disk,len(current),loaded,maxpages,maximum,total

def main():
    for case in ('scatter-edit','dense-prefix-edit','early-insert','tail-append','front-delete','dense-rekey'):
        for mode in ('rank','keyed','fence','rank-matched','fence-matched'):
            print(case,mode,*price(case,mode,949),len(leaves(sorted(next(history(case,949)).items()),mode)))

if __name__=='__main__':main()
