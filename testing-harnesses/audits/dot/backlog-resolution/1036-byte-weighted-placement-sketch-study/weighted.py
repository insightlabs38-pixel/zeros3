import pathlib,sys,json,gzip,hashlib,statistics,collections,time
P=pathlib.Path(__file__).resolve().parent
def load(name):
 size={};bs=collections.defaultdict(set);ks=[]
 for l in gzip.open(P/name,'rt'):
  r=json.loads(l);x=set()
  for d,n in r['c'] or []:
   assert n>0 and (d not in size or size[d]==n)
   size[d]=n;x.add(d)
  bs[r['b']].update(x);ks.append((r['b'],r['k'],x))
 return size,dict(bs),ks
def orig_plan(bs,weights,P,shared,slack=0.3):
 cap=(1+slack)*sum(weights.values())/P;load=[0.]*P;members=[[] for _ in range(P)];out={}
 for b in sorted(sorted(bs),key=lambda x:-weights[x]):
  best,bestv=None,None
  for p in range(P):
   gain=sum(shared(b,m) for m in members[p]);fits=load[p]+weights[b]-gain<=cap or not members[p]
   v=(fits,gain,-load[p])
   if bestv is None or v>bestv:best,bestv=p,v
  out[b]=best;members[best].append(b);load[best]+=weights[b]-bestv[1]
 return out
def score(bs,size,mp,p):
 sets=[set() for _ in range(p)]
 for b,i in mp.items():sets[i].update(bs[b])
 per=[sum(size[x] for x in s) for s in sets];u=sum(size.values());tot=sum(per)
 return dict(unique_all=u,unique_sum=tot,dup_frac=(tot-u)/u,per_part=per,nonempty=sum(x>0 for x in per),balance=max(per)/(tot/p))
def paired_original(bs,size,weights,p,k):
 prefix={d:int(d[:16],16) for d in size};assert len(set(prefix.values()))==len(prefix)
 sk={b:dict(sorted((prefix[d],size[d]) for d in s)[:k]) for b,s in bs.items()}
 def shared(b1,b2):
  s1,s2=sk[b1],sk[b2];u=sorted(set(s1)|set(s2))[:k]
  if not u:return 0.
  both=[h for h in u if h in s1 and h in s2]
  if len(u)<k:return float(sum(s1[h] for h in both))
  span=u[-1]/2.**64;nu=len(u)/span;fr=len(both)/len(u);mean=sum(s1[h] for h in both)/len(both) if both else 0
  return fr*nu*mean
 return orig_plan(bs,weights,p,shared)
def rank(d,salt):
 if salt==0:return int(d[:16],16)
 return int.from_bytes(hashlib.sha256(bytes([salt])+bytes.fromhex(d)).digest()[:8],'big')
def layout_union(names,weights,p,initial,estimate,merge):
 cap=1.3*sum(weights.values())/p;load=[0.]*p;state=[None]*p;out={}
 for i,b in enumerate(sorted(sorted(names),key=lambda x:-weights[x])):
  x=initial[b]
  if i<p:chosen=i;gain=0
  else:
   best=None
   for j,y in enumerate(state):
    g=min(float(weights[b]),load[j],max(0.,estimate(x,y)))
    v=(load[j]+weights[b]-g<=cap,g,-load[j],-j)
    if best is None or v>best:best=v;chosen=j;gain=g
  state[chosen]=merge(state[chosen],x) if state[chosen] is not None else x
  load[chosen]=max(load[chosen],weights[b],load[chosen]+weights[b]-gain)
  out[b]=chosen
 return out
def sketch_family(bs,size,k,salt,weighted):
 ranks={d:rank(d,salt) for d in size};assert len(set(ranks.values()))==len(ranks)
 pr={h:(size[d] if weighted else 1)*2.**64/(h+1) for d,h in ranks.items()}
 hsize={h:size[d] for d,h in ranks.items()}
 def top(xs):return frozenset(sorted(xs,key=lambda h:(-pr[h],h))[:k])
 initial={b:top(ranks[d] for d in s) for b,s in bs.items()}
 def merge(x,y):return top(x|y)
 def gain(x,y):
  if not x or not y:return 0.
  z=sorted(x|y,key=lambda h:(-pr[h],h))[:k]
  if len(z)<k:return float(sum(hsize[h] for h in z if h in x and h in y))
  tau=pr[z[-1]]
  return sum((max(hsize[h],tau) if weighted else hsize[h]*max(1.,tau)) for h in z[:-1] if h in x and h in y)
 return initial,gain,merge
def main():
 panel=[]
 cases=[('chunks-dev-branches.jsonl.gz','placement-dev-branches.jsonl',[2,4]),('chunks-ho-branches.jsonl.gz','placement-ho-branches.jsonl',[2,4,8]),('chunks-ho-tenants.jsonl.gz','placement-ho-tenants.jsonl',[2,4,8])]
 for name,orig,ps in cases:
  size,bs,ks=load(name);weights={b:sum(size[x] for x in s) for b,s in bs.items()}
  published={(r['parts'],r['layout']):r for r in map(json.loads,open(P/orig))}
  for p in ps:
   def emit(layout,mp,k=0,salt=0,ns=0):
    x=score(bs,size,mp,p);row=dict(dataset=name,layout=layout,parts=p,k=k,salt=salt,plan_ns=ns,**x);panel.append(row);print(json.dumps(row),flush=True)
    if layout in ('original-exact','original-count'):
     old=published[p,'affine-exact' if layout=='original-exact' else 'affine-sketch256']
     assert x['per_part']==old['per_part'],(name,p,layout,x['per_part'],old['per_part'])
   st=time.perf_counter_ns();m=orig_plan(bs,weights,p,lambda a,b:sum(size[c] for c in bs[a]&bs[b]));emit('original-exact',m,ns=time.perf_counter_ns()-st)
   st=time.perf_counter_ns();m=paired_original(bs,size,weights,p,256);emit('original-count',m,256,0,time.perf_counter_ns()-st)
   st=time.perf_counter_ns();m=layout_union(bs,weights,p,bs,lambda x,y:sum(size[c] for c in x&y),lambda x,y:x|y);emit('exact-union-seeded',m,ns=time.perf_counter_ns()-st)
   for k in (32,64,128,256):
    for salt in (0,1,2):
     for weighted in (False,True):
      st=time.perf_counter_ns();sk,gain,merge=sketch_family(bs,size,k,salt,weighted);m=layout_union(bs,weights,p,sk,gain,merge);ns=time.perf_counter_ns()-st
      emit('weighted-union-seeded' if weighted else 'count-union-seeded',m,k,salt,ns)
 (P/'panel.json').write_text(json.dumps(panel,indent=2)+'\n')
if __name__=='__main__':main()
