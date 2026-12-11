"""Model cross-member prefetch on a single immutable remote bundle key."""
from collections import defaultdict
import random

PAGE=16<<10
GAP=256<<10
MEMBER=512<<10
TRAILER=6144
MEMBERS=24

def merge(seq,gap):
    out=[]
    for a,b in sorted(seq):
        if out and a<=out[-1][1]+gap:
            out[-1][1]=max(b,out[-1][1])
        else:out.append([a,b])
    return out

def pages(rs,upper):
    return {(k//PAGE) for a,b in rs for k in range(a//PAGE*PAGE,min(b,upper),PAGE)}

def reqs(blocks,limit):
    return sum((b-a+limit-1)//limit for a,b in merge(((k,k+1) for k in blocks),0))

def run(name):
    rand=random.Random(522)
    per=[]
    end=MEMBERS*(MEMBER+TRAILER)
    for i in range(MEMBERS):
        at=i*(MEMBER+TRAILER)
        rs=[]
        if name=="whole":
            rs=[(at,at+MEMBER)]
        elif name=="half":
            a=rand.randrange(0,MEMBER-237000)
            rs=[(at+a,at+a+237000)]
        else:
            for j in (0,3,7,10,13):
                a=rand.randrange(j*24000,j*24000+7000)
                rs.append((at+a,at+a+5000))
        per.append(rs)
    stock=[pages(merge(part,GAP),end) for part in per]
    original=set().union(*stock)
    aggressive=pages(merge((x for r in per for x in r),GAP),end)
    exact=pages(merge(((k*PAGE,(k+1)*PAGE) for k in original),0),end)
    assert exact==original
    for limit in (64,512):
        stock_n=sum(reqs(q,limit) for q in stock)
        print(name,limit,
              len(original)*PAGE,len(aggressive)*PAGE,len(exact)*PAGE,
              stock_n,reqs(aggressive,limit),reqs(exact,limit))

if __name__=="__main__":
    print("shape max_pages original_union_bytes aggressive_bytes exact_union_bytes stock_jobs aggressive_jobs exact_jobs")
    for name in ("whole","half","sparse"):
        run(name)
