"""Fixed-trace cache screen. Events are put sizes, get keys, and touch keys."""
from collections import Counter
from dataclasses import dataclass
from fractions import Fraction
import argparse
import json
from pathlib import Path

RANK={"S":6,"P":5,"R":4,"L":3,"F":2,"D":1,"E":1,"N":1}

@dataclass
class Item:
    size: int
    time: int

def physical(payload):
    return (payload+4095)&~4095

def replay(batches,budget,policy):
    cache={}
    seq=0
    hit=Counter()
    miss=Counter()
    writes=Counter()
    evicted=Counter()
    skipped=Counter()
    used_bytes=0
    known={}
    high=0
    for b in batches:
        for event in b["events"]:
            _,kind,key,*charge=event
            if charge:
                old=known.setdefault((kind,key),physical(charge[0]))
                if old!=physical(charge[0]):
                    raise ValueError(f"same immutable key changed size: {kind}:{key}")
    for b in batches:
        start=seq
        used=set()
        observed_hits=set()
        skipped_now=0
        delayed={(kind,key) for op,kind,key,*_ in b["events"] if op=="put"}
        for event in b["events"]:
            seq+=1
            op,kind,k,*charge=event
            key=(kind,k)
            if op=="get":
                if key in cache:
                    hit[kind]+=1
                    cache[key].time=seq
                    used.add(key)
                    observed_hits.add(key)
                    continue
                miss[kind]+=1
                if key in delayed:
                    continue # use the observed delayed write event
            elif op=="touch":
                if key in cache:
                    cache[key].time=seq
                    used.add(key)
                continue
            elif op!="put":
                raise ValueError(event)
            elif key in observed_hits:
                continue
            # If a warmed native trace elided the materialization, infer only
            # entities whose exact compressed charge was captured elsewhere.
            if key not in known:
                continue
            if key in cache:
                continue
            size=known[key]
            rank=RANK.get(kind,0)
            value=Fraction(rank,size)
            victim_pool=[]
            for other,item in cache.items():
                if other in used or item.time>start:
                    continue
                r=RANK.get(other[0],0)
                v=Fraction(r,item.size)
                if policy=="ordinal" and r<rank:
                    victim_pool.append((item.time,other))
                elif policy=="density" and v<value:
                    victim_pool.append((v,item.time,other))
            victims=[]
            total=used_bytes
            for *_,other in sorted(victim_pool):
                if total+size<=budget:
                    break
                victims.append(other)
                total-=cache[other].size
            if total+size>budget:
                skipped[kind]+=size
                skipped_now+=size
                continue
            for other in victims:
                evicted[other[0]]+=cache[other].size
                del cache[other]
            cache[key]=Item(size,seq)
            writes[kind]+=size
            used_bytes=total+size
            high=max(high,used_bytes)
            used.add(key)
        target=0 if b.get("complete") else max(0,budget-skipped_now)
        for key in sorted(cache,key=lambda key:(cache[key].time,key)):
            if used_bytes<=target:
                break
            it=cache[key]
            if key in used or it.time>start:
                continue
            used_bytes-=it.size
            evicted[key[0]]+=it.size
            del cache[key]
        assert sum(x.size for x in cache.values())==used_bytes<=budget
    return dict(hits=hit,misses=miss,block_bytes_written=writes,block_bytes_evicted=evicted,
                block_bytes_refused=skipped,peak_bytes=high,known_sizes=len(known))

def self_test():
    a=[{"events":[["get","R","big"],["put","R","big",8193],["get","E","x"],["put","E","x",80]]},
       {"events":[["get","P","y"],["put","P","y",7000]]},
       {"events":[["get","R","big"],["get","E","x"]]}]
    x=replay(a,16384,"ordinal");y=replay(a,16384,"density")
    assert x["peak_bytes"]<=16384 and y["peak_bytes"]<=16384
    assert x["block_bytes_evicted"]["R"]>0 and y["block_bytes_evicted"]["R"]>0
    assert replay([{"events":[["get","S","a"],["put","S","a",4],["get","S","a"]]}],4096,"ordinal")["hits"]["S"]==1
    assert physical(1)==physical(4096)==4096 and physical(4097)==8192

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("trace",nargs="?",type=Path)
    p.add_argument("--budgets",nargs="+",type=int,default=[32768,65536,131072])
    a=p.parse_args()
    self_test()
    if a.trace is not None:
        batches=json.loads(a.trace.read_text())
        print(json.dumps({n:{policy:replay(batches,n,policy) for policy in ("ordinal","density")}
                          for n in a.budgets},indent=2))
