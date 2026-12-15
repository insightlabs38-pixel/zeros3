"""Offline, exact code-length accounting, not a wire encoder."""
from collections import Counter
from hashlib import sha256
from pathlib import Path
import heapq
import json
import sys
import zlib

root=Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).resolve().parents[1]/"lr964"
pinned=json.loads((root/"manifest.json").read_text())
samples={}
for rec in pinned:
    raw=(root/"data"/rec["file"]).read_bytes()
    if rec["dtype"]!="BF16" or len(raw)!=rec["size"] or sha256(raw).hexdigest()!=rec["sha256"]:
        raise ValueError("pinned BF16 byte slice disagrees")
    exp=bytes((hi<<1|lo>>7)&255 for lo,hi in zip(raw[::2],raw[1::2]))
    samples[rec["file"]]=(rec["family"],exp)
def lengths(freq, symbols, lo=1):
    # Full alphabet is smoothed; this is calibration only.
    while True:
        tree=[(freq[x]+lo,x,x) for x in symbols]
        heapq.heapify(tree)
        seq=256
        while len(tree)>1:
            n,_,x=heapq.heappop(tree)
            m,_,y=heapq.heappop(tree)
            heapq.heappush(tree,(n+m,seq,(x,y)))
            seq+=1
        out={}
        def walk(x,n):
            if isinstance(x,int):out[x]=n
            else:
                for y in x:walk(y,n+1)
        walk(tree[0][2],0)
        if max(out.values())<=15:return out
        lo*=2
def bits(counts, code):return sum(n*code[x] for x,n in counts.items())
def small(n):return (n+7)//8
def dynamic(w):
    co=zlib.compressobj(6,zlib.DEFLATED,-15,8,zlib.Z_HUFFMAN_ONLY)
    return len(co.compress(w)+co.flush())
warm=65536
all_rows=[]
for name,(family,x) in samples.items():
    cal=Counter(x[:warm])
    other=Counter()
    for g,src in samples.values():
        if g!=family:other.update(src[:warm])
    lc=lengths(cal,range(256))
    oc=lengths(other,range(256))
    palette=sorted(range(256),key=lambda c:(-cal[c],c))[:16]
    pc=lengths(cal,palette)
    for width in (2<<10,4<<10,8<<10,32<<10):
        rows=[]
        for at in range(warm,len(x),width//2):
            w=x[at:at+width//2]
            freq=Counter(w)
            local=41+len(w)+min(len(w),dynamic(w)+4)
            fixed=41+len(w)+small(bits(freq,lc))+4
            cross=41+len(w)+small(bits(freq,oc))+4
            verb=0
            rawrows=0
            pb=0
            groups=0
            for off in range(0,len(w),64):
                row=w[off:off+64]
                groups+=1
                if any(e not in pc for e in row):
                    verb+=len(row);rawrows+=1
                else:pb+=bits(Counter(row),pc)
            pal=41+len(w)+small(groups)+verb+small(pb)+4
            rows.append((local,fixed,cross,pal,rawrows,groups))
        local=sum(r[0] for r in rows)
        totals=[local]
        forced=[local]
        wins=[]
        use=[False]
        headers=[0,128,128,24]
        for arm,header in ((1,128),(2,128),(3,24)):
            v=header+sum(min(r[arm],r[0]) for r in rows)
            forced.append(header+sum(r[arm] for r in rows))
            totals.append(min(v,local))
            use.append(v<local)
            wins.append(sum(r[arm]<r[0] for r in rows))
        cold=[0]*4
        warm_read=[0]*4
        logical_window=width
        logical_n=2*(len(x)-warm)
        for k in range(61):
            lo=(k*83971+733)%(logical_n-4096)
            covered=rows[lo//logical_window:(lo+4095)//logical_window+1]
            for arm in range(4):
                cost=sum(min(r[0],r[arm]) if use[arm] else r[0] for r in covered)
                warm_read[arm]+=cost
                cold[arm]+=cost+headers[arm]*int(use[arm] and any(r[arm]<r[0] for r in covered))
        all_rows.append(dict(sample=name,window=width,n=len(rows),scored_data=2*(len(x)-warm),
               totals=totals,forced=forced,wins=wins,cold_read=cold,warm_read=warm_read,raw_palette_rows=sum(r[4] for r in rows),
               palette_rows=sum(r[5] for r in rows)))
print(json.dumps(all_rows,indent=2))
