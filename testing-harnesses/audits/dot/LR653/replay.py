#!/usr/bin/env python3
"""Anchor cache policy model; all options still insert in stock order."""
import bisect
from collections import Counter, OrderedDict, defaultdict
import re
import sys

def replay(seq,budget,policy):
    remain=Counter(k for k,_ in seq)
    resident=OrderedDict(); visits=Counter()
    hit=bytes_hit=used=0
    trace=defaultdict(list)
    for i,(k,_) in enumerate(seq):trace[k].append(i)
    def nextuse(k,i):
        jumps=trace[k]
        j=bisect.bisect_right(jumps,i)
        return jumps[j] if j<len(jumps) else float("inf")
    for i,(key,cost) in enumerate(seq):
        remain[key]-=1
        visits[key]+=1
        if key in resident:
            hit+=1
            bytes_hit+=cost
            resident.move_to_end(key)
            if policy=="oracle-next" and not remain[key]:
                used-=resident.pop(key)
            continue
        if cost>budget or (policy=="two-hit" and visits[key]==1):
            continue
        if policy=="oracle-next" and not remain[key]:
            continue
        victims=[]
        need=max(0,used+cost-budget)
        if need:
            ordered=list(resident)
            if policy=="oracle-next":
                ordered.sort(key=lambda k:nextuse(k,i),reverse=True)
            for k in ordered:
                if policy=="oracle-next" and nextuse(k,i)<nextuse(key,i):
                    break
                victims.append(k)
                need-=resident[k]
                if need<=0:break
        if need>0:
            continue
        for k in victims:
            used-=resident.pop(k)
        used+=cost
        resident[key]=cost
        assert used<=budget
    return hit,bytes_hit

small=[('A',4),('B',4),('A',4),('C',4),('A',4)]
assert replay(small,4,"lru")== (0,0)
assert replay(small,4,"oracle-next")== (2,8)
assert replay(small,4,"two-hit")== (1,4)
if sys.argv[1:]==["--self-test"]:
    print("cache policy controls passed")
    raise SystemExit
seen=defaultdict(list)
for line in open(sys.argv[1]):
    m=re.search(r'LR653 trace family=(\w+) pos=(\d+) stream=(\S+) charge=(\d+)',line)
    if m:
        fam,i,k,c=m.groups()
        assert int(i)==len(seen[fam])
        seen[fam].append((k,int(c)))
assert set(seen)=={"curl","nginx"}
print("family,budget_mib,policy,hits,member_visits,retained_stream_bytes_replayed")
for fam,seq in seen.items():
    for b in (4,8,16,24,32,48,64):
        for p in ("lru","two-hit","oracle-next"):
            h,n=replay(seq,b<<20,p)
            print(f"{fam},{b},{p},{h},{len(seq)},{n}")
