"""Sampled integer-day bounded temporal monitoring, not full dense-time STL."""
import csv,datetime,decimal,random,hashlib,json,sys
from pathlib import Path
D=decimal.Decimal
sha=lambda b:hashlib.sha256(b).hexdigest()
def enc(x):return json.dumps(x,separators=(',',':'),sort_keys=True).encode()
def chain(old,x):return sha(bytes.fromhex(old)+enc(x))
p=Path(sys.argv[1]);assert sha(p.read_bytes())=='0845078a290b48e3149ab8639966824110a251db4e06fc144c06ebb534af23be'
rows=list(csv.DictReader(p.open()));start=datetime.date.fromisoformat(rows[0]['date']);data={}
for r in rows:
 day=(datetime.date.fromisoformat(r['date'])-start).days
 # exact decimal tenths, no binary floating ambiguity in predicates
 entry=[int(D(r[k])*10) for k in ('precipitation','temp_max','temp_min','wind')]
 assert day not in data;data[day]=entry
assert sorted(data)==list(range(1461))
formula={
 'rain-each-three':(5,'G[0,3] F[0,2] precipitation>0'),
 'warm-calm':(6,'F[0,4] (temp_max>=150 && G[0,2] wind<50)'),
 'warm-until-rain':(5,'temp_max>=100 U[1,5] precipitation>0')
}
identity=sha(enc(formula))
def evaluate(name,t,get):
 if name=='rain-each-three':return all(any(get(j)[0]>0 for j in range(i,i+3)) for i in range(t,t+4))
 if name=='warm-calm':return any(get(i)[1]>=150 and all(get(j)[3]<50 for j in range(i,i+3)) for i in range(t,t+5))
 if name=='warm-until-rain':return any(get(i)[0]>0 and all(get(j)[1]>=100 for j in range(t,i)) for i in range(t+1,t+6))
 raise ValueError(name)
# Independent offline direct oracle via full truth tables and straightforward
# finite-window Boolean reductions, conservative unknown if domain incomplete.
def oracle(observed):
 out={}
 for name,(h,_) in formula.items():
  table={}
  for t in range(len(data)-h):
   vals=[observed.get(j) for j in range(t,t+h+1)]
   if any(v is None for v in vals):table[t]='unknown';continue
   rain=[v[0]>0 for v in vals];warm=[v[1]>=150 for v in vals];ten=[v[1]>=100 for v in vals];calm=[v[3]<50 for v in vals]
   if name=='rain-each-three':v=all(any(rain[i:i+3]) for i in range(4))
   elif name=='warm-calm':v=any(warm[i] and all(calm[i:i+3]) for i in range(5))
   else:v=any(rain[i] and all(ten[:i]) for i in range(1,6))
   table[t]=str(v).lower()
  out[name]=table
 return out
class Monitor:
 def __init__(self,s=None):
  self.s=s or {'schema':1,'formula_sha':identity,'wm':0,'next':{k:0 for k in formula},'pending':{},'observed_count':0,'source_chain':'00'*32,'output_chain':'00'*32}
  assert self.s['schema']==1 and self.s['formula_sha']==identity
  self.s['pending']={int(k):v for k,v in self.s['pending'].items()}
 def add(self,t,v):
  if t<self.s['wm']:raise ValueError('late outside committed watermark')
  if t in self.s['pending']:
   if self.s['pending'][t]!=v:raise ValueError('conflicting day')
   return
  self.s['pending'][t]=v
  self.s['observed_count']+=1;self.s['source_chain']=chain(self.s['source_chain'],[t,v])
 def watermark(self,wm):
  if wm<self.s['wm']:raise ValueError('watermark decrease')
  self.s['wm']=wm;out=[]
  for name,(h,_) in formula.items():
   t=self.s['next'][name]
   # watermark is lower bound for future arrival timestamps, so day t+h
   # is closed only when strictly less than watermark.
   while t+h<wm:
    vals=self.s['pending']
    v='unknown' if any(j not in vals for j in range(t,t+h+1)) else str(evaluate(name,t,vals.__getitem__)).lower()
    rec=[name,t,v];out.append(rec);self.s['output_chain']=chain(self.s['output_chain'],rec);t+=1
   self.s['next'][name]=t
  floor=min(self.s['next'].values())
  self.s['pending']={k:v for k,v in self.s['pending'].items() if k>=floor}
  return out
 def durable(self):return enc(self.s)
def replay(observed,restart):
 m=Monitor();out=[];rng=random.Random(617);peak=0;checks=0
 for begin in range(0,len(data),17):
  end=min(begin+17,len(data));batch=list(range(begin,end));rng.shuffle(batch)
  for t in batch:
   if t in observed:m.add(t,observed[t])
   peak=max(peak,len(m.s['pending']))
  out+=m.watermark(end)
  # A regular late arrival beyond the published watermark is refused;
  # no source or output receipt changes. Gap is not guessed or filled.
  before=m.durable()
  try:m.add(begin,data[begin]);raise AssertionError('late allowed')
  except ValueError:pass
  assert before==m.durable()
  if restart and begin%51==0:
   m=Monitor(json.loads(before));assert m.durable()==before;checks+=1
 return m,out,peak,checks
for label,observed in [('complete',data),('explicit-gaps',{t:v for t,v in data.items() if not (410<=t<418 or 1000<=t<1005)})]:
 expected=oracle(observed)
 old,out,peak,_=replay(observed,False);new,out2,peak2,checks=replay(observed,True)
 assert out==out2 and old.durable()==new.durable() and peak==peak2
 got={k:{} for k in formula}
 for name,t,v in out:assert t not in got[name];got[name][t]=v
 assert got==expected
 print(json.dumps({'case':label,'real_rows':len(data),'observed':len(observed),'output_atoms':len(out),'unknown_by_formula':{k:sum(v=='unknown' for v in rows.values()) for k,rows in got.items()},'coverage_by_formula':{k:len(v) for k,v in got.items()},'peak_pending_days':peak,'checkpoint_roundtrips':checks,'output_chain':new.s['output_chain'],'source_observed_chain':new.s['source_chain'],'state_sha':sha(new.durable()),'formula_sha':identity}))
