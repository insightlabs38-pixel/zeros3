#!/usr/bin/env python3
"""Counterfactual, weighted by measured warm parse CPU. Not a request or RSS benchmark."""
from collections import Counter, OrderedDict
import re
import sys

def roots(path):
    out={}
    for l in open(path):
        if ' root=' not in l:
            continue
        m=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()))
        out[int(m['root'])]=(int(m['charge']), max(0,int(m['parse_cpu_ns'])))
    assert sorted(out)==list(range(len(out))) and out
    return out

def traces(n):
    d={}
    d['one-pass']=list(range(n))
    d['skewed']=[0 if step%7 else step%n for step in range(96)]
    d['two-wide']=[step%2 if step%6 else step%n for step in range(96)]
    d['mixed']=[step%n for step in range(96)]
    d['shifting']=[0 if step<40 else 1 if step<80 else step%n for step in range(96)]
    d['scan-and-return']=[0,1]*12+list(range(n))*2+[0,1]*12
    return d

def simulate(trace, data, cap, rule):
    used=peak=hit=saved=admits=evict=0
    entries=OrderedDict()
    counts=Counter()
    for step,key in enumerate(trace,1):
        if step%32==0 and rule=='weighted':
            counts=Counter({k:max(0,v//2) for k,v in counts.items()})
        counts[key]+=1
        charge,cost=data[key]
        if key in entries:
            entries.move_to_end(key)
            hit+=1;saved+=cost
            continue
        if charge>cap or (rule in ('after-two','weighted') and counts[key]<2):
            continue
        remaining=used
        losers=[]
        for other in entries:
            if remaining+charge<=cap:
                break
            remaining-=data[other][0]
            losers.append(other)
        if rule=='weighted' and losers:
            incoming=counts[key]*cost
            outgoing=sum(counts[x]*data[x][1] for x in losers)
            if incoming<=outgoing:
                continue
        for k in losers:
            del entries[k]
            evict+=1
        entries[key]=1
        used=remaining+charge
        peak=max(peak,used)
        admits+=1
        assert used<=cap
    return hit,saved,peak,admits,evict

def oracle(trace,data,cap):
    f=Counter(trace)
    best=(0,0,0)
    for mask in range(1<<len(data)):
        keys=[i for i in data if mask>>i&1]
        charge=sum(data[k][0] for k in keys)
        if charge>cap:
            continue
        hs=sum(max(0,f[k]-1) for k in keys)
        cost=sum(max(0,f[k]-1)*data[k][1] for k in keys)
        best=max(best,(cost,hs,-charge))
    return best[1],best[0],-best[2]

if __name__=='__main__':
    d={0:(4,7),1:(3,19),2:(3,5)}
    assert simulate([0,1,0,1],d,4,'lru')==(0,0,4,4,3)
    assert oracle([0,1,0,1],d,4)==(1,19,3)
    r=roots(sys.argv[1])
    print('shape budget policy hits avoided_parse_ns capacity_charge admissions evictions')
    for shape,t in traces(len(r)).items():
        for cap in (1<<18,2<<20,8<<20):
            for rule in ('lru','after-two','weighted'):
                print(shape,cap,rule,*simulate(t,r,cap,rule))
            print(shape,cap,'static-hindsight',*oracle(t,r,cap),'-','-')
