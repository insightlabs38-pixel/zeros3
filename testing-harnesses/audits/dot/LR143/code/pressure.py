"""Small deterministic cache-pressure model, deliberately not wall/hardware WAF."""
from collections import Counter
from pathlib import Path
import csv
import sys
BLOCK=4096
PAGE=16384

def footprint(i,w,split=False):
    if split:
        g,k=divmod(i,512); base=g*(BLOCK+512*PAGE)
        lo=base+BLOCK+k*PAGE
        return (lo,lo+w),(base+k*8,base+k*8+8)
    o=i*(PAGE+8);return (o,o+w),(o+w,o+w+8)

def blocks(x):
    a,b=x
    return set(range(a//BLOCK,(b-1)//BLOCK+1))

def fully_covered(spans):
    # Join byte extents first, not rounded block covers.
    merged=[]
    for a,b in sorted(spans):
        if merged and a<=merged[-1][1]:merged[-1]=(merged[-1][0],max(b,merged[-1][1]))
        else:merged.append((a,b))
    return {b for l,h in merged for b in range((l+BLOCK-1)//BLOCK,h//BLOCK)}

class Model:
    def __init__(self,mode,limit):
        self.mode,self.limit=mode,limit//BLOCK
        self.phys={};self.groups={};self.count=0;self.peak=0
        self.stats=Counter()
    def pos(self,key,i):
        k=0 if self.mode=="whole" else i//64
        file=(key,k) if self.mode in ("whole","seg") else (key,0)
        slot=i%64 if self.mode=="seg" else i
        return (key,k),file,slot
    def evict(self,g):
        age,file,rows=self.groups.pop(g)
        self.stats['evictions']+=1
        before=self.phys[file]
        if self.mode in ('whole','seg'):gone=before
        elif self.mode.startswith('clip'):
            split=self.mode=="clip-split"
            spans=[]
            for i,w in rows.items():
                data,tag=footprint(i,w,split)
                spans.append(data)
                if not split:spans.append(tag)
            gone=fully_covered(spans)&before
            self.stats['written']+=8*len(rows)  # explicit marker clears
        else:
            # Ownership-proven arm: exact live extent directory available.
            all_live={b for _,f,rs in self.groups.values() if f==file
                      for i,w in rs.items() for piece in footprint(i,w) for b in blocks(piece)}
            gone=before-all_live
            self.stats['written']+=8*len(rows)
        self.phys[file]=before-gone;self.count-=len(gone)
        after=self.phys[file]
        for _,f,rs in self.groups.values():
            if f!=file:continue
            for i,w in rs.items():
                live=set().union(*(blocks(x) for x in footprint(i,w,self.mode=="clip-split")))
                assert live<=after,(g,i,w)
        return len(gone)
    def step(self,key,idx,width,age):
        g,f,slot=self.pos(key,idx)
        if g in self.groups:
            _,_,rows=self.groups[g]
            if slot in rows:
                assert rows[slot]==width
                self.groups[g]=(age,f,rows);self.stats['hits']+=1
                return
        self.stats['misses']+=1;self.stats['miss_bytes']+=width
        need=set().union(*(blocks(x) for x in footprint(slot,width,self.mode=="clip-split")))
        while self.count+len(need-self.phys.get(f,set()))>self.limit:
            allowed=[(v[0],k) for k,v in self.groups.items() if k!=g]
            if not allowed:
                self.stats['skips']+=1
                return
            self.evict(min(allowed)[1])
        rs=self.groups[g][2] if g in self.groups else {}
        rs[slot]=width;self.groups[g]=(age,f,rs)
        owned=self.phys.setdefault(f,set())
        self.count+=len(need-owned);owned.update(need)
        self.stats['written']+=width+8
        self.peak=max(self.peak,self.count)
        assert self.count<=self.limit
    def end(self):
        in_use={}
        for _,f,rs in self.groups.values():
            used=in_use.setdefault(f,set())
            for i,w in rs.items():
                for x in footprint(i,w,self.mode=="clip-split"):used.update(blocks(x))
        self.stats['stranded']=sum(len(blocks-in_use.get(f,set())) for f,blocks in self.phys.items())*BLOCK
        assert self.count==sum(map(len,self.phys.values()))

def records(fn):
    return [(key,int(i),int(w)) for _,key,i,w in (line.split('\t') for line in Path(fn).read_text().splitlines())]

def main():
    # Independent byte/sector enumeration at two contrived boundaries.
    assert fully_covered([(1,4090),(4090,8192)])=={1}
    assert fully_covered([(0,4095),(4096,8192)])=={1}
    assert len(set().union(*(blocks(x) for x in footprint(9,PAGE,True))))==5
    fields=['hits','misses','miss_bytes','written','skips','evictions','stranded']
    out=csv.writer(sys.stdout,delimiter="\t")
    out.writerow(['trace','mib','policy','phase','peak',*fields])
    for fn in sys.argv[1:]:
        rows=records(fn)
        for mib in (2,4,12):
            for mode in ('whole','seg','clip','clip-split','owned'):
                m=Model(mode,mib<<20)
                age=0
                for phase,rr in enumerate((rows,rows,rows[::-1])):
                    previous=m.stats.copy()
                    for key,i,w in rr:
                        m.step(key,i,w,age);age+=1
                    m.end()
                    counts=[m.stats[k]-previous[k] if k!='stranded' else m.stats[k] for k in fields]
                    assert counts[0]+counts[1]==len(rows)
                    out.writerow([Path(fn).stem,mib,mode,phase,m.peak*BLOCK,*counts])
if __name__=="__main__":main()
