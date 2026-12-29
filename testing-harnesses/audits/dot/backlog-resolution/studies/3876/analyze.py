from pathlib import Path
from fractions import Fraction as F
import json,re
root=Path(__file__).parent
s=(root/'out/panel.txt').read_text()
pat=re.compile(r'actual lanes=\[([^]]+)\] restart=(\d+) stored=(\d+) allocated=(\d+) wholeLogical=(\d+) footer=(\d+) narrow=(\d+) wide=(\d+)')
rows={3:[],4:[]}
for m in pat.finditer(s):
 n=len(m[1].split());rows[n].append(dict(lanes=m[1].split(),restart=int(m[2]),**dict(zip(['stored','allocated','whole','footer','narrow','wide'],map(int,m.groups()[2:])))))
def vec(x,phys):return tuple(x[k] for k in [phys,'whole','footer','narrow','wide'])
def dom(a,b,phys):
 p,q=vec(a,phys),vec(b,phys);return p!=q and all(i<=j for i,j in zip(p,q))
def front(a,phys):return [x for x in a if not any(dom(y,x,phys) for y in a)]
def key(x):return (x['restart'],tuple(x['lanes']))
# Hypothetical query occurrence weights on separately measured read classes, not monetary prices.
scenarios={
 'storage-biased':(F(1,16),F(1,16),F(1,16),F(1,16)),
 'full-scan':(F(4),F(1,16),F(1,16),F(1,16)),
 'footer-heavy':(F(1,16),F(4),F(1,4),F(1,16)),
 'narrow-heavy':(F(1,16),F(1,4),F(4),F(1,16)),
 'rowgroup-heavy':(F(1,4),F(1,4),F(1,16),F(4)),
 'balanced':(F(1),F(1),F(1),F(1))}
for n,g in sorted(rows.items()):
 prior=[x for x in g if x['restart']==0];new=[x for x in g if x['restart']!=0]
 assert len(prior)==(54 if n==4 else 18)
 assert len(new)==2*sum('raw' in x['lanes'] for x in prior)
 out=dict(scope=n,prior=len(prior),new=len(new))
 for phys in ['stored','allocated']:
  pf=front(prior,phys);nf=front(g,phys)
  def best(k,w):
   def score(x):return x[phys]+sum(wt*x[f] for wt,f in zip(w,['whole','footer','narrow','wide']))
   p=min(k,key=lambda x:(score(x),vec(x,phys),key(x)));return dict(score=str(score(p)),row=p)
  out[phys]=dict(prior_frontier=len(pf),combined_frontier=len(nf),new_distinct=[x for x in nf if x['restart'] and all(vec(x,phys)!=vec(y,phys) for y in prior)],prior_removed=[x for x in pf if any(dom(y,x,phys) for y in new)],scenarios={k:dict(prior=best(prior,w),combined=best(g,w)) for k,w in scenarios.items()})
 print(json.dumps(out,sort_keys=True,separators=(',',':')))
