"""Bounded page geometry for captured native readAt demand, not provider timing.

Each fixture lane starts its own simulated LRU; we preserve request order,
byte ranges and observed object consistency. Provider read-ahead, representation
decode, latency, parallel fulfillment and the persistent disk page format are
intentionally not inferred from this replay.
"""
from collections import defaultdict, OrderedDict
from pathlib import Path
import sys

panels = defaultdict(list)
for l in Path(sys.argv[1]).read_text().splitlines():
    if l.startswith("TRACE173 "):
        _,size,request,rep,key,off,n,limit,cached = l.split()
        size,request,rep,key,off,n,limit = map(int,(size,request,rep,key,off,n,limit))
        assert 0<=off<off+n<=limit
        panels[size,request,rep].append((key,off,n,limit,cached=="true"))

def replay(rows, page, cap, bound=8<<20):
    cache=OrderedDict()
    used=bytes_read=gets=single=cached_calls=0
    for key, off, n, size, cached in rows:
        if not cached:
            gets+=(n+bound-1)//bound
            bytes_read+=n
            continue
        first,last=off//page,(off+n-1)//page
        cached_calls += 1
        single+=first==last
        pending=[]
        for i in range(first,last+1):
            k=key,i
            if k in cache:
                cache.move_to_end(k)
            else:
                pending.append(i)
        prior=-2
        run=0
        for i in pending:
            start=i*page
            take=min(page,size-start)
            bytes_read+=take
            if i!=prior+1 or run+take>bound:
                gets+=1
                run=0
            prior=i
            run+=take
            cache[key,i]=take
            used+=take
            while used>cap:
                _,v=cache.popitem(last=False)
                used-=v
    return gets,bytes_read,single,cached_calls

print("fixture_size\tlogical_read\titeration\tcache_bytes\tpage_bytes\tsim_GETs\tsim_wire_bytes\twithin_one_page\tcached_calls")
for k,rows in sorted(panels.items()):
    for cap in (256<<10,1<<20,64<<20):
        for page in (4096,8192,16384,32768):
            print(*k,cap,page,*replay(rows,page,cap),sep="\t")
