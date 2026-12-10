import sys,re,collections
src=open(sys.argv[1]).read().split('\n')
secs=[]
for l in src[83:160]:
    m=re.match(r'//\s+(\d+)\s+(.*)',l)
    if m: secs.append((int(m.group(1)),m.group(2)))
secs.sort()
import bisect
starts=[s[0] for s in secs]
def sec(line): return secs[bisect.bisect_right(starts,line)-1]
profs=sys.argv[2:]
cols=[]
for p in profs:
    blocks={}
    for l in open(p):
        m=re.match(r'.*zeros3\.go:(\d+)\.\d+,(\d+)\.\d+ (\d+) (\d+)',l)
        if not m: continue
        k=(int(m.group(1)),int(m.group(2)))
        n,c=int(m.group(3)),int(m.group(4))
        prev=blocks.get(k,(n,0)); blocks[k]=(n,max(prev[1],c))
    cols.append(blocks)
allk=set().union(*[set(b) for b in cols])
agg=collections.OrderedDict()
for s in secs: agg[s]=[0]+[0]*len(cols)
for k in allk:
    s=sec(k[0]); n=max(b.get(k,(0,0))[0] for b in cols)
    agg[s][0]+=n
    for i,b in enumerate(cols):
        if b.get(k,(0,0))[1]>0: agg[s][i+1]+=n
print("start\tstmts\t"+"\t".join(p.split('/')[-1] for p in profs)+"\tsection")
tot=[0]*(1+len(cols))
for s,a in agg.items():
    print(f"{s[0]}\t{a[0]}\t"+"\t".join(f"{x/a[0]*100:.0f}%" if a[0] else "-" for x in a[1:])+f"\t{s[1][:60]}")
    tot=[x+y for x,y in zip(tot,a)]
print(f"TOTAL\t{tot[0]}\t"+"\t".join(f"{x/tot[0]*100:.1f}%" for x in tot[1:]))
