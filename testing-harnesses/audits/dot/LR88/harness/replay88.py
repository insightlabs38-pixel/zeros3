#!/usr/bin/env python3
"""Bounded sorted-record read planner, no engine/production latency claims."""
from dataclasses import dataclass
import random

@dataclass(frozen=True)
class Record:
    pack:int
    off:int
    size:int

def fixtures(kind,seed):
    r=random.Random(seed)
    for pack in range(4):
        off=16
        for i in range(192):
            logical=r.choice((4096,16384,32768,65536,131072))
            width=(logical if kind!="dense-compressed" else logical//12)+44
            take=(kind in ("dense-raw","dense-compressed") or
                  kind=="stripe" and i%6<3 or
                  kind=="sparse" and r.random()<.13 or
                  kind=="two-bursts" and (17<=i<39 or 112<=i<140) or
                  kind=="few-small-gaps" and i%11!=0)
            if take:
                yield Record(pack,off,width)
            off+=width

def runs(items,byte_cap,gap_cap,num_cap=32,overfetch=None):
    groups=[]
    lo=start=last=payload=pack=n=0
    for i,x in enumerate(items):
        end=x.off+x.size
        if n and (x.pack!=pack or n==num_cap or x.off-last>gap_cap or end-start>byte_cap or
                  overfetch is not None and (end-start-payload-x.size)*overfetch>payload+x.size):
            groups.append((lo,i,pack,start,last))
            n=0
        if not n:
            lo,start,payload,pack=i,x.off,0,x.pack
        last=end
        payload+=x.size
        n+=1
    if n: groups.append((lo,len(items),pack,start,last))
    return groups

def oracle(items,byte_cap,read_penalty,overfetch=8,num_cap=32):
    n=len(items)
    cost=[0]*(n+1)
    end_choice=[0]*n
    for i in range(n-1,-1,-1):
        cost[i]=items[i].size+read_penalty+cost[i+1]
        end_choice[i]=i+1
        payload=items[i].size
        for j in range(i+1,min(n,i+num_cap)):
            if items[j].pack!=items[i].pack: break
            covered=items[j].off+items[j].size-items[i].off
            if covered>byte_cap:break
            payload+=items[j].size
            if (covered-payload)*overfetch>payload: continue
            c=covered+read_penalty+cost[j+1]
            if c<cost[i]:
                cost[i],end_choice[i]=c,j+1
    result=[]
    i=0
    while i<n:
        j=end_choice[i]
        result.append((i,j,items[i].pack,items[i].off,items[j-1].off+items[j-1].size))
        i=j
    return result

def check(items,groups,cap):
    next_item=0
    for i,j,pack,start,end in groups:
        assert i==next_item and i<j<=len(items)
        assert start==items[i].off and end==items[j-1].off+items[j-1].size
        assert all(a.pack==pack and start<=a.off and a.off+a.size<=end for a in items[i:j])
        assert end-start<=cap or j-i==1
        next_item=j
    assert next_item==len(items)
    return len(groups),sum(e-s for _,_,_,s,e in groups)

def selfcheck():
    for seed in range(90):
        r=random.Random(seed)
        off=0
        all_items=[]
        for i in range(7):
            off+=r.randrange(1,20)
            size=r.randrange(3,75)
            all_items.append(Record(int(i>=5 and seed%2==0),off,size))
            off+=size
        for cap in (64,128,256):
            for read_cost in (8,128):
                total_best=None
                n=len(all_items)
                for boundaries in range(1<<(n-1)):
                    cost=0
                    start=0
                    for i in range(n):
                        if i+1<n and not (boundaries>>i&1): continue
                        group=all_items[start:i+1]
                        read=group[-1].off+group[-1].size-group[0].off
                        use=sum(a.size for a in group)
                        if group[0].pack!=group[-1].pack or len(group)>1 and (read>cap or (read-use)*8>use):
                            cost=None
                            break
                        cost+=read+read_cost
                        start=i+1
                    if cost is not None and (total_best is None or cost<total_best): total_best=cost
                calls,read=check(all_items,oracle(all_items,cap,read_cost),cap)
                assert read+calls*read_cost==total_best,(seed,cap,read_cost,read+calls*read_cost,total_best)

def run():
    print("lane seed cap strategy records demanded_bytes read_calls read_bytes cost_4k cost_128k".replace(" ","\t"))
    for lane in ("dense-raw","dense-compressed","stripe","sparse","two-bursts","few-small-gaps"):
        for seed in (71,144,881,358,99313):
            needs=list(fixtures(lane,seed))
            n=len(needs)
            demand=sum(x.size for x in needs)
            for cap in (65536,262144,1048576):
                for name,r in (("single",runs(needs,cap,0,1)),
                               ("contiguous",runs(needs,cap,0)),
                               ("gap4k",runs(needs,cap,4096,overfetch=8)),
                               ("gap32k",runs(needs,cap,32768,overfetch=8)),
                               ("oracle4k",oracle(needs,cap,4096)),
                               ("oracle128k",oracle(needs,cap,131072))):
                    calls,read=check(needs,r,cap)
                    assert (read-demand)*8<=demand and calls<=n
                    print(lane,seed,cap,name,n,demand,calls,read,read+4096*calls,read+131072*calls,sep="\t")

if __name__=="__main__":
    selfcheck()
    run()
