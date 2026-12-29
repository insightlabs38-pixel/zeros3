"""Exact discrete frontier comparison using only native observed arm receipts."""
from pathlib import Path
import argparse,json,re
from fractions import Fraction as F
a=argparse.ArgumentParser();a.add_argument('--prior-only',action='store_true');args=a.parse_args()
root=Path(__file__).resolve().parents[1]
old_re=re.compile(r'actual lanes=\[([^]]+)\] stored=(\d+) allocated=(\d+) wholeLogical=(\d+) 3selectedLogical=(\d+) pareto=(true|false)')
control_re=re.compile(r'actual scope=\[([^]]+)\] profile=(\S+) stored=(\d+) allocated=(\d+) wholeLogical=(\d+) threeSelectedLogical=(\d+) blocked=(\d+) wholeFallback=(\d+)')
new_re=re.compile(r'actual lanes=\[([^]]+)\] restart=(\d+) stored=(\d+) allocated=(\d+) wholeLogical=(\d+) 3selectedLogical=(\d+)')
groups={3:[],4:[]}
def row(scope,origin,mode,lanes,nums):
 r=dict(origin=origin,profile=mode,lanes=lanes,stored=int(nums[0]),allocated=int(nums[1]),whole=int(nums[2]),selected=int(nums[3]))
 groups[scope].append(r);return r
for m in old_re.finditer((root/'3809/out/panel.txt').read_text()):
 lanes=m[1].split();row(len(lanes),'3809','auto',lanes,m.groups()[1:5])
assert [len(groups[n]) for n in (3,4)]==[18,54]
for m in control_re.finditer((root/'3845/out/panel.txt').read_text()):
 n=len(m[1].split());row(n,'3845',m[2],['raw']*n,m.groups()[2:6])
assert [len(groups[n]) for n in (3,4)]==[24,60]
if not args.prior_only:
 for m in new_re.finditer((root/'3863/out/panel.txt').read_text()):
  lanes=m[1].split(); row(len(lanes),'3863','restart'+m[2],lanes,m.groups()[2:6])
 # Exact number of raw-containing configurations: three-file 14? Compute from the prior native lanes instead.
 for n,g in groups.items():
  expected=1+2*sum('raw' in r['lanes'] for r in g if r['origin']=='3809')
  assert sum(r['origin']=='3863' for r in g)==expected,(n,expected,len(g))
def vec(r,physical='stored'):return tuple(r[k] for k in (physical,'whole','selected'))
def dom(a,b,physical='stored'):
 p,q=vec(a,physical),vec(b,physical);return all(x<=y for x,y in zip(p,q)) and p!=q
def front(g,physical='stored'):return [p for p in g if not any(dom(q,p,physical) for q in g)]
def key(r):return (r['origin'],r['profile'],tuple(r['lanes']))
def brief(r):return [*key(r),*vec(r)]
axis=[F(0),F(1,64),F(1,16),F(1,4),F(1),F(4),F(16),F(64)]
for n,g in sorted(groups.items()):
 prior=[r for r in g if r['origin']!='3863'];new=[r for r in g if r['origin']=='3863']
 output={'scope':n,'old_points':len(prior),'new_points':len(new)}
 for physical in ('stored','allocated'):
  pf=front(prior,physical);af=front(g,physical)
  materially_new=[r for r in af if r['origin']=='3863' and all(vec(r,physical)!=vec(p,physical) for p in prior)]
  strictly_removed=[r for r in pf if any(dom(p,r,physical) for p in new)]
  improvements=[]
  for w in axis:
   for z in axis:
    def score(r):return r[physical]+w*r['whole']+z*r['selected']
    p=min(prior,key=lambda r:(score(r),vec(r,physical),key(r)))
    q=min(g,key=lambda r:(score(r),vec(r,physical),key(r)))
    if score(q)<score(p):improvements.append([str(w),str(z),str(score(p)),str(score(q)),brief(q)])
  output[physical]=dict(prior_frontier=len(pf),combined_frontier=len(af),new_distinct=[brief(r) for r in materially_new],prior_dominated=[brief(r) for r in strictly_removed],improved_weight_pairs=improvements)
 print(json.dumps(output,sort_keys=True))
