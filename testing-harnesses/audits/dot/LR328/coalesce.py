#!/usr/bin/env python3
import pathlib,re,statistics,sys
rate=[(0.1,1000),(1,1000),(10,100),(80,100)]
path=pathlib.Path(sys.argv[1]); profiles={}; tape={}
for l in path.read_text().splitlines():
    m=re.search(r'LR328 page=(\d+) partSizes=\[([\d ]+)\] fullDict=(\d+)',l)
    if m:
        k=int(m[1]); v=([int(i) for i in m[2].split()],int(m[3]))
        assert k not in profiles or profiles[k]==v
        profiles[k]=v
    m=re.search(r'LR328 page=(\d+) root=(\d+) selected=\[([\d ]*)\]',l)
    if m:
        k=(int(m[1]),int(m[2])); t=[int(i) for i in m[3].split()]
        assert k not in tape or tape[k]==t
        tape[k]=t
assert len(profiles)==3
print('page\trtt_ms\tMbps\troots\tp50_bytes\tp95_bytes\tp50_gets\tp95_gets\tp50_cost_ms\tp95_cost_ms\twhole_cost_ms\twin_roots')
def pct(a,n):a=sorted(a);return a[len(a)*n//100]
for page,(parts,whole) in sorted(profiles.items()):
    offsets=[0]
    for n in parts:offsets.append(offsets[-1]+n)
    requests=[v for (pg,_),v in tape.items() if pg==page]
    for rtt,mbps in rate:
        byte_ms=mbps*125
        gap_cut=rtt*byte_ms
        out=[]
        for x in requests:
            got=r=0
            prev=None
            for i in x:
                a,b=offsets[i:i+2]
                if prev is None or a-prev>gap_cut:
                    r+=1;got+=b-a
                else:got+=b-prev
                prev=b
            out.append((got,r,got/byte_ms+r*rtt))
        B,R,C=zip(*out)
        Control=rtt+whole/byte_ms
        print(page,rtt,mbps,len(out),pct(B,50),pct(B,95),pct(R,50),pct(R,95),round(pct(C,50),4),round(pct(C,95),4),round(Control,4),sum(c<Control for c in C),sep='\t')
