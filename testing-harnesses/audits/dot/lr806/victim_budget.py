#!/usr/bin/env python3
"""Exact, bounded frontier reference for pack selection under integer copy caps."""
from pathlib import Path
from collections import defaultdict
from itertools import combinations
import csv
import random
import sys
sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"lr802"))
from placement import experiment,read_history,scenarios,MIB


def greedy(seq, cap):
    ids=set()
    for live,size,i in seq:
        if live<=cap:
            cap-=live
            ids.add(i)
    return ids


def exact(seq, cap, max_states=4096):
    free={i for live,n,i in seq if live==0}
    states={0:(0,())}
    max_seen=1
    for live,size,i in sorted(seq,key=lambda x:x[2]):
        if live<=0 or live>cap: continue
        added=states.copy()
        for w,(g,indices) in states.items():
            q=w+live
            if q>cap:continue
            cand=(g+size-live,indices+(i,))
            old=added.get(q)
            if old is None or cand[0]>old[0] or cand[0]==old[0] and cand[1]<old[1]:
                added[q]=cand
        states={}
        prev=-1
        for w,(g,indices) in sorted(added.items()):
            if g>prev:
                states[w]=(g,indices)
                prev=g
        max_seen=max(max_seen,len(states))
        if max_seen>max_states:
            return greedy(seq,cap),max_seen,True
    used=max(states) # every larger nondominated weight strictly increases gain
    return free|set(states[used][1]),max_seen,False


def score(seq, ids):
    vals=[(c,n) for c,n,i in seq if i in ids]
    return sum(n-c for c,n in vals),sum(c for c,n in vals)

def equivalence():
    g=random.Random(806)
    for _ in range(200):
        n=g.randrange(1,11);cap=g.randrange(35)
        seq=[]
        for i in range(n):
            c=g.randrange(12)
            seq.append((c,c+c+1+g.randrange(30),i))
        seq=tuple(sorted(seq,key=lambda x:(x[0]/x[1],-x[1],x[2])))
        expected=(0,0)
        for m in range(n+1):
            for ids in combinations(range(n),m):
                gain,used=score(seq,ids)
                if used<=cap:
                    expected=max(expected,(gain,-used))
        selected,_,fall=exact(seq,cap)
        a,b=score(seq,selected)
        assert not fall and (a,-b)==expected,(seq,cap,selected,expected)
    print("200 brute-force instances identical",file=sys.stderr)

def main():
    equivalence()
    fields=("trace","mode","life","target","copy_cap","placement","algo","initial","rewrite","reclaim","final","live","peak","head","pack_touches","packs","decisions","improved","max_gap","max_states","fallbacks")
    w=csv.writer(sys.stdout,lineterminator="\n");w.writerow(fields)
    for who in ("curl","libarchive"):
        for mode in ("true","tree"):
            files=[Path(f"lr803/tmp/{who}-{i}-{mode}-stored.refs") for i in range(6)]
            sizes,versions=read_history(files)
            for life,arrivals in scenarios(versions):
                for target in (MIB,4*MIB):
                    for cap in (target//8,target//4,target):
                        for placement,streams in (("fifo",1),("fixed",2)):
                            stat=defaultdict(int)
                            def choose(seq,limit):
                                if len(seq)==0:return set()
                                y,n,fall=exact(seq,limit)
                                stock=greedy(seq,limit)
                                a,c=score(seq,y);b,d=score(seq,stock)
                                assert c<=limit and a>=b
                                stat["decisions"]+=1
                                stat["improved"]+=a>b
                                stat["max_gap"]=max(stat["max_gap"],a-b)
                                stat["max_states"]=max(stat["max_states"],n)
                                stat["fallbacks"]+=fall
                                return y
                            base=experiment(sizes,arrivals,target,cap,target,placement,streams,80)
                            cand=experiment(sizes,arrivals,target,cap,target,placement,streams,80,choose=choose)
                            assert base[4]==cand[4] and base[6]<=target and cand[6]<=target
                            w.writerow((who,mode,life,target,cap,placement,"ratio",*base,0,0,0,0,0))
                            w.writerow((who,mode,life,target,cap,placement,"exact",*cand,*(stat[k] for k in fields[-5:])))

if __name__=="__main__":
    main()
