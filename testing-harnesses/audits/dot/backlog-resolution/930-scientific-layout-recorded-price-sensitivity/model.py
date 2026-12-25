"""Recorded local geometry price sensitivity only. ReadAt counts are NOT provider GETs."""
import re,pathlib,statistics,json,sys
from collections import defaultdict
base=pathlib.Path(__file__).resolve().parent.parent
s=(base/'hdfquery926-study/panel.txt').read_text()
def ms(x):
 m=re.fullmatch(r'([0-9.]+)(ns|µs|ms|s)',x);return float(m[1])*{'ns':1e-6,'µs':1e-3,'ms':1,'s':1000}[m[2]]
rows={}; stores={}
for m in re.finditer(r'query926 file=(\d+) mode=(\w+) gap=(\d+) name=(\S+) bytes=(\d+) stored=(\d+) calls=(\d+) cpu=(\S+) wall=(\S+) alloc=(\d+)',s):
 f,k,g,q,n,b,c,t,wall,a=m.groups();rows[int(f),k,int(g),q]=dict(stored=int(b),calls=int(c),cpu=ms(t),wall=ms(wall),alloc=int(a),query=int(n))
for m in re.finditer(r'store926 file=(\d+) mode=(\w+) pack=(\d+) physical=(\d+) replayCPU=(\S+) replayWall=(\S+)',s):
 f,k,p,b,t,w=m.groups();stores[int(f),k]=dict(pack=int(p),physical=int(b),replayCPU=ms(t),replayWall=ms(w))
assert len(rows)==225 and len(stores)==6
modes=[('raw',0),('chunk',0),('row',0),('row',4096),('row',32768)]
weights=[('cpu-only',0,0),('1000MB/s+0.01ms/read',1000,.01),('100MB/s+0.1ms/read',100,.1),('20MB/s+1ms/read',20,1),('5MB/s+5ms/read',5,5),('100MB/s+10ms/read',100,10)]
def price(r,bw,delay):return r['cpu']+(r['stored']/1000/bw if bw else 0)+r['calls']*delay
out=[]
for f in (0,1):
 queries=sorted({q for (ff,k,g,q) in rows if ff==f});assert len(queries) in (21,24)
 for family in ['all','axis','plane','tile','line','wide']:
  qs=[q for q in queries if family=='all' or q.startswith(family)];assert qs
  for label,bw,delay in weights:
   costs={k:sum(price(rows[f,*k,q],bw,delay) for q in qs) for k in modes}
   oracle=sum(min(price(rows[f,*k,q],bw,delay) for k in modes) for q in qs)
   best=min(costs,key=costs.get);raw=costs[('raw',0)]
   print(f, family,label,'best',best,'rel',round(costs[best]/raw,3),'oracle',round(oracle/raw,3))
   for k,c in costs.items():
    debt=stores[f,k[0]]['replayCPU']-stores[f,'raw']['replayCPU']
    saving=(raw-c)/len(qs)
    out.append(dict(file=f,family=family,model=label,layout=k[0],gap=k[1],queries=len(qs),relative_price=c/raw,relative_oracle=oracle/raw,selected=k==best,replay_cpu_debt_ms=debt,mean_query_saving_ms=saving,queries_to_pay_one_extra_replay=(max(debt,0)/saving if saving>0 else None),physical_bytes=stores[f,k[0]]['physical']))
# CPU-only debt is the only meaningful homogeneous CPU break-even; other rows mix illustrative penalties.
dest=pathlib.Path(__file__).parent/'result.json';dest.write_text(json.dumps(out,indent=2)+'\n')
assert len(out)==2*6*6*5
