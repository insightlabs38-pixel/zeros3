import pathlib,json,statistics,time,collections
import weighted as m
P=pathlib.Path(__file__).parent
def partitions(n,k):
 def walk(i,ms):
  if i==n:
   if len(ms)==k:yield tuple(ms)
   return
  bit=1<<i
  for j in range(len(ms)):
   a=list(ms);a[j]|=bit;yield from walk(i+1,a)
  if len(ms)<k:yield from walk(i+1,ms+[bit])
 yield from walk(0,[])
def metric(v,p):
 t=sum(v);return t,max(v)/(t/p)
rows=[];checks=[]
for name,ps in [('chunks-dev-branches.jsonl.gz',[2,4]),('chunks-ho-branches.jsonl.gz',[2,4,8]),('chunks-ho-tenants.jsonl.gz',[2,4,8])]:
 size,bs,ks=m.load(name);names=sorted(bs);n=len(names);sets=[bs[b] for b in names];u=sum(size.values());weights=[sum(size[d] for d in a) for a in sets]
 exact={};rowcost={};lower={};upper={}
 for mask in range(1,1<<n):
  idx=[i for i in range(n) if mask>>i&1]
  seen=set().union(*(sets[i] for i in idx));exact[mask]=sum(size[k] for k in seen);rowcost[mask]=sum(len(sets[i]) for i in idx);lower[mask]=max(weights[i] for i in idx);upper[mask]=sum(weights[i] for i in idx)
 for p in ps:
  if n<p:
   checks.append({'dataset':name,'parts':p,'nonempty_impossible':True,'buckets':n});continue
  pp=list(partitions(n,p));actual={a:metric([exact[x] for x in a],p) for a in pp}
  for k in (32,128,256):
   for salt in (0,1,2):
    rank={d:m.rank(d,salt) for d in size};assert len(set(rank.values()))==len(rank);hsize={rank[d]:w for d,w in size.items()}
    for weighted in (False,True):
     pri={rank[d]:(w if weighted else 1)*2.**64/(rank[d]+1) for d,w in size.items()}
     def top(xs):return tuple(sorted(xs,key=lambda x:(-pri[x],x))[:k])
     one=[top(rank[d] for d in xs) for xs in sets];table={0:()};est={0:0.}
     for mask in range(1,1<<n):
      lo=mask&-mask;i=lo.bit_length()-1;z=top(set(table[mask^lo])|set(one[i]));table[mask]=z
      if len(z)<k:v=sum(hsize[x] for x in z)
      else:
       tau=pri[z[-1]];v=sum(max(hsize[x],tau) if weighted else hsize[x]*max(1.,tau) for x in z[:-1])
      est[mask]=max(lower[mask],min(upper[mask],v))
     pred={a:metric([est[x] for x in a],p) for a in pp}
     for cap in (1.1,1.3,1.5,2.0):
      oracle=[v for v in actual.values() if v[1]<=cap];opt=min(oracle) if oracle else None
      # No exact values in this order. First estimated feasible by objective, then estimated infeasible by balance.
      order=sorted(pp,key=lambda a:(0,pred[a][0],pred[a][1],a) if pred[a][1]<=cap else (1,pred[a][1],pred[a][0],a))
      for kbest in (1,4,16,64):
       verified={};best=None;num=0
       for a in order[:kbest]:
        for x in a:
         if x not in verified:verified[x]=exact[x] # exact confirmation oracle, not proposal
        result=metric([verified[x] for x in a],p);num+=1
        if result[1]<=cap and (best is None or result<best):best=result
       rows.append(dict(dataset=name,parts=p,cap=cap,k=k,weighted=weighted,salt=salt,top=kbest,oracle_feasible=bool(opt),found=best is not None,verified_candidates=num,unique_subsets=len(verified),rows_scanned=sum(rowcost[x] for x in verified),all_subsets=len(exact),all_rows=sum(rowcost.values()),regret=(best[0]-opt[0])/u if best and opt else None))
       assert not best or opt is not None
       if name.startswith('chunks-ho-branches') and p==4 and cap==1.3 and k==256 and salt==0 and weighted and kbest==16:
        st=time.perf_counter_ns();local={}
        for x in verified:
         seen=set().union(*(sets[i] for i in range(n) if x>>i&1));local[x]=sum(size[k] for k in seen)
        assert local==verified
        checks.append(dict(dataset=name,parts=p,top=kbest,unique_subsets=len(local),exact_local_ns=time.perf_counter_ns()-st,all_subsets=len(exact)))
(P/'panel.json').write_text(json.dumps(rows,indent=2));(P/'checks.json').write_text(json.dumps(checks,indent=2))
for weighted in (False,True):
 for k in (32,128,256):
  for cap in (1,4,16,64):
   a=[r for r in rows if r['weighted']==weighted and r['k']==k and r['top']==cap and r['oracle_feasible']]
   found=[r for r in a if r['found']];print(weighted,k,cap,len(found),len(a),statistics.median(r['unique_subsets']/r['all_subsets'] for r in a),statistics.median(r['regret'] for r in found),max(r['regret'] for r in found))
print('checks',checks)
