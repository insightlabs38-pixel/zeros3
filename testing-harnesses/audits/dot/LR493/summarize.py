"""Report logical file bytes and a page-residency upper bound, not device I/O."""
import csv
from collections import defaultdict, OrderedDict
from pathlib import Path
import sys

def merge(ranges):
    result=[]
    for start,end in sorted(ranges):
        if not result or result[-1][1]<start:
            result.append((start,end))
        else:
            result[-1]=(result[-1][0],max(result[-1][1],end))
    return result

def intersect(a,b):
    i=j=total=0
    while i<len(a) and j<len(b):
        x,y=a[i]
        u,v=b[j]
        total+=max(0,min(y,v)-max(x,u))
        if y<v: i+=1
        else: j+=1
    return total

def page_sim(events, current, earlier, capacity_pages):
    lru=OrderedDict()
    hits=served=0
    for phase,pack,off,n in events:
        if phase > current:
            break
        for page in range(off//4096,(off+n-1)//4096+1):
            at=(pack,page)
            n_page=min(off+n,(page+1)*4096)-max(off,page*4096)
            old=lru.pop(at,None)
            if phase==current:
                served+=n_page
                if old==earlier:
                    hits+=n_page
            lru[at]=phase
            if len(lru)>capacity_pages:
                lru.popitem(last=False)
    return hits, served

def liveness_page_misses(events,capacity_pages,carry):
    lru=OrderedDict()
    misses=0
    for phase,pack,off,n in events:
        if phase!=3 and not carry:
            continue
        for page in range(off//4096,(off+n-1)//4096+1):
            at=(pack,page)
            prior=lru.pop(at,None)
            if phase==3 and prior is None:
                misses+=1
            lru[at]=phase
            if len(lru)>capacity_pages:
                lru.popitem(last=False)
    return misses

def analyze(path):
    events=[tuple(map(int,[r['phase'],r['pack_id'],r['off'],r['n']]))
            for r in csv.DictReader(path.open())]
    assert all(x[2]>=0 and x[3]>0 for x in events)
    assert sorted(x[0] for x in events)==[x[0] for x in events]
    ranges=defaultdict(list)
    totals=defaultdict(int)
    for phase,pack,off,n in events:
        ranges[phase,pack].append((off,off+n))
        totals[phase]+=n
    assert set(totals)=={1,2,3}
    distinct={k:merge(v) for k,v in ranges.items()}
    print(path.stem, 'read_bytes', dict(totals))
    print('  verify->liveness exact distinct overlap', sum(
        intersect(regions,distinct.get((3,pack),[])) for (stage,pack),regions
        in distinct.items() if stage==2))
    print('  stage->verify exact distinct overlap', sum(
        intersect(regions,distinct.get((2,pack),[])) for (stage,pack),regions
        in distinct.items() if stage==1))
    # Hindsight only: try completed proof packs most recently observed first.
    # The application currently owns candidate ordering and failure reporting.
    rank={pack:i for i,(p,pack,off,n) in enumerate(events) if p==2}
    prefix=[x for x in events if x[0]!=3]
    tail=[x for x in events if x[0]==3]
    reverse_pack=prefix+sorted(tail,key=lambda e:-rank.get(e[1],-1))
    for budget in (256<<10,1<<20,4<<20,8<<20,32<<20):
        model=page_sim(events,3,2,budget//4096)
        cold=liveness_page_misses(events,budget//4096,False)
        warm=liveness_page_misses(events,budget//4096,True)
        print('  cache_bytes=',budget,'verify->liveness first-touch bytes:',model,
              'liveness page fills without/with prior phases:',cold,warm,
              'proof-recency order:',liveness_page_misses(reverse_pack,budget//4096,True))

if __name__ == "__main__":
  for path in map(Path,sys.argv[1:]):
    analyze(path)
