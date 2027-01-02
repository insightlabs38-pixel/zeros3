#!/usr/bin/env python3
"""Exact bound holdout: change filter bins, not shared-key grouping."""
import argparse,bisect,collections,gzip,json,pathlib,statistics,sys,time
from importlib.machinery import SourceFileLoader
base=SourceFileLoader('study5455',str(pathlib.Path(__file__).resolve().parents[1]/'5455/reference.py')).load_module()
def tails(b):
 vals=sorted(v for _,v in b)
 ranks=(1,5,10,25,50,100,250,500,750,900,950,975,990,995,999)
 return sorted(set(vals[p*len(vals)//1000] for p in ranks))
def ranges(b,grp,n,ed):
 out=[[None]*(len(ed)+1) for _ in range(n)]
 for k,v in b:
  g=grp(k);i=bisect.bisect_right(ed,v);z=out[g][i]
  out[g][i]=(v,v) if z is None else (min(z[0],v),max(z[1],v))
 return out
def bounded(s,rg,cut,ge):
 A,B=s;ans=0
 for a,b,r in zip(A,B,rg):
  keep=[i for i,z in enumerate(r) if z is not None and (z[1]>=cut if ge else z[0]<=cut)]
  total=sum(b[i][0] for i in keep);peak=sum(b[i][1] for i in keep)
  ans+=min(a[0]*peak,a[1]*total)
 return ans
def main():
 p=argparse.ArgumentParser();p.add_argument('path');args=p.parse_args()
 with gzip.open(args.path,'rt')as f:ev=[json.loads(l) for l in f]
 assert len(ev)==21559
 train=base.cohort(ev,0)
 methods=('fixed-uniform','fixed-tail','adaptive-uniform','adaptive-tail','adaptive-tail-localrange')
 specs=[base.partition(*x,'hash64') for x in train]
 rec=collections.defaultdict(list)
 for offset in (0,4096,8192,12288):
  data=base.cohort(ev,offset)
  vals=[sorted(v for _,v in b) for _,b in data]
  cuts=[(vals[0][len(vals[0])*h//1000],vals[1][len(vals[1])*c//1000]) for h in (50,250,500,750,900,950,990,999) for c in (1,10,50,100,250,500,750,950)]
  truth=[tuple(base.exact(*data[i],v,i==0) for i,v in enumerate(cut)) for cut in cuts]
  for method in methods:
   start=time.perf_counter_ns();summaries=[];charge=0
   for i,((a,b),(grp,n,mb)) in enumerate(zip(data,specs)):
    source=train[i][1] if method.startswith('fixed') else b
    ed=tails(source) if 'tail' in method else base.edges(source)
    s=base.build(a,b,grp,n,ed)
    rg=ranges(b,grp,n,ed) if 'localrange' in method else None
    charge+=mb+n*16*(2+len(ed))+8*len(ed)
    if rg is not None:charge+=n*16*(len(ed)+1)
    summaries.append((s,ed,rg))
   build=time.perf_counter_ns()-start;start=time.perf_counter_ns();ratios=[];regrets=[];wins=0
   for cut,t in zip(cuts,truth):
    bounds=tuple((bounded(s,rg,cut[i],i==0) if rg is not None else base.bound(s,ed,cut[i],i==0)) for i,(s,ed,rg) in enumerate(summaries))
    assert all(b>=x for b,x in zip(bounds,t)),(offset,method,cut,bounds,t)
    chosen=0 if bounds[0]<=bounds[1] else 1
    wins+=t[chosen]==min(t)
    regrets.append((1+t[chosen])/(1+min(t)))
    ratios.extend((1+b)/(1+x) for b,x in zip(bounds,t))
   r=dict(offset=offset,method=method,wins=wins,arms=len(cuts),median_ratio=statistics.median(ratios),p95_ratio=sorted(ratios)[int(.95*len(ratios))],max_regret=max(regrets),bytes_model=charge,build_ns=build,query_ns=time.perf_counter_ns()-start)
   rec[method].append(r);print(json.dumps(r,sort_keys=True),flush=True)
 for method,rs in rec.items():
  print(json.dumps(dict(method=method,wins=sum(r['wins'] for r in rs),arms=sum(r['arms'] for r in rs),max_regret=max(r['max_regret'] for r in rs)),sort_keys=True))
if __name__=='__main__':main()
