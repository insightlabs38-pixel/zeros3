import pathlib,importlib.util,json,itertools,statistics,math,time,collections
P=pathlib.Path(__file__).resolve().parent
q=P.parent/'weightedplace1036-study'
spec=importlib.util.spec_from_file_location('prior',q/'weighted.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def partitions(n,k):
 # Restricted growth sequence, identical owner labels factored out.
 def walk(i,ms):
  if i==n:
   if len(ms)==k:yield tuple(ms)
   return
  bit=1<<i
  for j in range(len(ms)):
   a=list(ms);a[j]|=bit;yield from walk(i+1,a)
  if len(ms)<k:yield from walk(i+1,ms+[bit])
 yield from walk(0,[])
def metric(values,p):
 total=sum(values);bal=max(values)/(total/p)
 return total,bal
def frontier(pts):
 pts=sorted(pts,key=lambda x:(x[1],x[0]));best=1<<80;out=[]
 for total,bal,part in pts:
  if total<best:out.append((total,bal,part));best=total
 return out
def main():
 panels=[];fronts=[]
 for name,ps in [('chunks-dev-branches.jsonl.gz',[2,4]),('chunks-ho-branches.jsonl.gz',[2,4,8]),('chunks-ho-tenants.jsonl.gz',[2,4,8])]:
  size,bs,ks=m.load(name);names=sorted(bs);n=len(names);sets=[bs[b] for b in names];weight=[sum(size[c] for c in s) for s in sets];u=sum(size.values())
  unions={0:set()};exact={0:0};lower={};upper={}
  for mask in range(1,1<<n):
   lo=mask&-mask;j=lo.bit_length()-1;unions[mask]=unions[mask^lo]|sets[j];exact[mask]=sum(size[c] for c in unions[mask])
   w=[weight[i] for i in range(n) if mask>>i&1];lower[mask]=max(w);upper[mask]=sum(w)
  # Precompute sample estimate per subset for all policies, same transmitted item count.
  est={}
  for k in(32,128,256):
   for salt in(0,1,2):
    h={d:m.rank(d,salt) for d in size};hsize={h[d]:w for d,w in size.items()};assert len(hsize)==len(size)
    for weighted in(False,True):
     rank={h[d]:(w if weighted else 1)*2.**64/(h[d]+1) for d,w in size.items()}
     def top(x):return tuple(sorted(x,key=lambda y:(-rank[y],y))[:k])
     one=[top(h[d] for d in s) for s in sets]
     table={0:()};sizes={0:0.}
     for mask in range(1,1<<n):
      lo=mask&-mask;j=lo.bit_length()-1;z=top(set(table[mask^lo])|set(one[j]));table[mask]=z
      if len(z)<k:val=sum(hsize[x] for x in z)
      else:
       tau=rank[z[-1]]
       val=sum(max(hsize[x],tau) if weighted else hsize[x]*max(1.,tau) for x in z[:-1])
      sizes[mask]=min(upper[mask],max(lower[mask],val))
     est[(k,salt,weighted)]=sizes
  for p in ps:
   pp=list(partitions(n,min(n,p)));pts=[(*metric([exact[x] for x in a],p),a) for a in pp];fr=frontier(pts)
   fronts.append(dict(dataset=name,parts=p,buckets=n,partitions=len(pp),frontier=[dict(total=t,dup=(t-u)/u,balance=b,groups=a) for t,b,a in fr]))
   for cap in (1.1,1.3,1.5,2.0):
    feas=[z for z in pts if z[1]<=cap];oracle=min(feas,key=lambda z:(z[0],z[1])) if feas else None
    minimum=min(z[1] for z in pts)
    for (k,salt,weighted),lookup in est.items():
     pred=[(*metric([lookup[x] for x in a],p),a) for a in pp]
     pf=[z for z in pred if z[1]<=cap];chosen=min(pf,key=lambda z:(z[0],z[1])) if pf else min(pred,key=lambda z:(z[1],z[0]))
     actual,bal=metric([exact[x] for x in chosen[2]],p)
     row=dict(dataset=name,parts=p,cap=cap,k=k,salt=salt,weighted=weighted,oracle_feasible=bool(oracle),oracle_min_balance=minimum,oracle_dup=(oracle[0]-u)/u if oracle else None,pred_feasible=bool(pf),actual_feasible=bal<=cap,actual_dup=(actual-u)/u,actual_balance=bal,regret=(actual-oracle[0])/u if oracle and bal<=cap else None,groups=chosen[2]);panels.append(row);print(json.dumps(row),flush=True)
 (P/'frontiers.json').write_text(json.dumps(fronts,indent=2)+'\n');(P/'panel.json').write_text(json.dumps(panels,indent=2)+'\n')
if __name__=='__main__':main()
