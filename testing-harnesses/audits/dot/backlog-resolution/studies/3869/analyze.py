from __future__ import annotations
from collections import OrderedDict,Counter
from fractions import Fraction
from pathlib import Path
import argparse,json,re
p=argparse.ArgumentParser();p.add_argument('--self-test',action='store_true');args=p.parse_args()
base=Path(__file__).resolve().parents[1]

def read(study,expected):
 path=base/str(study)/'out'/'panel.txt'
 pat=re.compile(r'proof-trace'+str(study)+r' (?:phase=(\d+) )?query=(\d+) pieces=\[([^]]*)\]')
 tr=[];sizes={}
 for m in pat.finditer(path.read_text()):
  phase=int(m[1] or '0');query=int(m[2]);d={}
  for item in m[3].split():
   h,n=item.split(':');n=int(n);assert re.fullmatch('[0-9a-f]{64}',h) and 0<n<=262144
   assert h not in d and sizes.setdefault(h,n)==n
   d[h]=n
  assert d and list(d)==sorted(d)
  tr.append((phase,query,d))
 assert len(tr)==expected,(study,len(tr),expected)
 assert len({(ph,q) for ph,q,_ in tr})==expected
 return tr

# Current request has separately staged required pieces; byte budget is retained
# post-request cache only. All policies use the same unique verified piece trace.
def model(trace,capacity,mode,reset_phase=False):
 cache=OrderedDict();used=0;freq=Counter();total=hits=misses=0
 total_payload=total_frame=peak=0
 phase_old=None
 for k,(phase,query,items) in enumerate(trace):
  if reset_phase and phase_old is not None and phase!=phase_old:
   cache.clear();used=0;freq.clear()
  phase_old=phase
  if mode=='density_aged' and k and k%16==0:
   freq=Counter({h:max(1,v//2) for h,v in freq.items()})
  for h,n in items.items():
   total+=n+36
   if h in cache:
    assert cache[h]==n;hits+=1
   else:
    misses+=1;total_payload+=n;total_frame+=n+36
  freq.update(items.keys())
  for h,n in items.items():
   if h in cache:
    if mode!='fifo':cache.move_to_end(h)
    continue
   if n>capacity:continue
   if mode=='density_aged':
    # Eviction candidate is selected from currently retained records only;
    # compare aggregate estimated byte benefit before eviction.
    victims=[];need=max(0,used+n-capacity);reclaimed=0
    for v,m in sorted(cache.items(),key=lambda z:(Fraction(freq[z[0]]*(z[1]+36),z[1]),z[0])):
     if reclaimed>=need:break
     victims.append((v,m));reclaimed+=m
    if need and freq[h]*(n+36)<=sum(freq[v]*(m+36) for v,m in victims):continue
    for v,m in victims:del cache[v];used-=m
   else:
    while used+n>capacity:
     _,m=cache.popitem(last=False);used-=m
   cache[h]=n;used+=n;peak=max(peak,used)
  assert 0<=used<=capacity
 return dict(total_piece_wire=total,transferred_piece_wire=total_frame,transferred_payload=total_payload,hits=hits,misses=misses,peak_retained=peak,last_retained=used)
def experiment(trace,label,reset):
 sizes={h:n for _,_,items in trace for h,n in items.items()}
 rows=[]
 for cap in (0,32<<10,64<<10,256<<10,1<<20,4<<20,sum(sizes.values())):
  for mode in ('lru','fifo','density_aged'):
   r=model(trace,cap,mode,reset)
   if cap==0:assert r['total_piece_wire']==r['transferred_piece_wire']
   if cap==sum(sizes.values()) and not reset:assert r['transferred_piece_wire']==sum(n+36 for n in sizes.values())
   rows.append(dict(trace=label,capacity=cap,policy=mode,reset_phase=reset,**r))
 return rows
if args.self_test:
 tr=[(0,0,{'x':10,'y':15}),(0,1,{'x':10}),(1,0,{'y':15}),(1,1,{'x':10,'z':30})]
 assert model(tr,0,'lru')['misses']==6
 assert model(tr,55,'lru')['hits']==3
 assert model(tr,55,'lru',True)['hits']==1
 print('self-control PASS')
else:
 for n,expected in ((3866,75),(3867,132)):
  tr=read(n,expected)
  for reset in ([False,True] if n==3867 else [False]):
   for row in experiment(tr,str(n),reset):print(json.dumps(row,sort_keys=True))
