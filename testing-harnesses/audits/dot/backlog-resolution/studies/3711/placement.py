"""Placement economics, not native parity I/O or failure-recovery protocol.
Baseline mirrors DF235 domain-order tie rule; test exact tolerance first.
"""
import collections,hashlib,itertools,json,math,os,pathlib,random,sys
def diff_counts(n,block):
    c=[0]*n
    for a,b in itertools.permutations(block,2):c[(a-b)%n]+=1
    return c[1:]
def score(n,block):
    c=diff_counts(n,block)
    return (max(c),sum(v*v for v in c))
def find_block(n,w):
    if w==n:return list(range(n))
    rng=random.Random(n*10000+w)
    cur=list(range(w));best=cur[:];bs=score(n,best)
    def scalar(v):return v[0]*(n*w*w)+v[1]
    for _ in range(10):
      cur=[0]+rng.sample(range(1,n),w-1);cs=score(n,cur)
      for i in range(3500):
       j=rng.randrange(1,w);v=rng.randrange(1,n)
       if v in cur:continue
       nxt=cur[:];nxt[j]=v;ns=score(n,nxt)
       temp=1+((3500-i)/3500)**2*n*w
       if ns<cs or rng.random()<math.exp(min(0,(scalar(cs)-scalar(ns))/temp)):
        cur,cs=nxt,ns
        if cs<bs:best,bs=cur[:],cs
    return sorted(best)
def choose(n,w,groups,h,mode,offsets):
    start=int.from_bytes(h[:8],'big')%n
    busy=set();loads=collections.Counter();chosen=[]
    if mode=='hash':
      order=sorted(range(n),key=lambda i:hashlib.sha256(h+i.to_bytes(4,'big')).digest())
    for j in range(w):
      if mode=='stock':order=[(start+j+t)%n for t in range(n)]
      elif mode=='cyclic':
       order=[(start+x)%n for x in offsets[j:]+offsets[:j]]
       order.extend(x for x in ((start+t)%n for t in range(n)) if x not in order)
      at=min((i for i in order if i not in busy),key=lambda i:loads[groups[i]])
      chosen.append(at);busy.add(at);loads[groups[at]]+=1
    return chosen
def tolerance(chosen,groups,m):
    for i,c in enumerate(sorted(collections.Counter(groups[x] for x in chosen).values(),reverse=True)):
      m-=c
      if m<0:return i
    return len(chosen)
def stats(v):
    a=list(v);mean=sum(a)/len(a)
    return dict(min=min(a),max=max(a),mean=mean,max_over_mean=max(a)/mean if mean else 0,cv=(sum((x-mean)**2 for x in a)/len(a))**.5/mean if mean else 0)
def evaluate(n,k,m,groups,records,offsets):
    w=k+m;pair=[{} for _ in range(3)]
    baseline=[]
    for mode in ('stock','hash','cyclic'):
      counts=[0]*n;weight=[0]*n;co=[[0]*n for _ in range(n)];bc=[[0]*n for _ in range(n)];tol=[]
      role=[[0]*n for _ in range(w)]
      for digest,size in records:
       chosen=choose(n,w,groups,digest,mode,offsets);tolerance_now=tolerance(chosen,groups,m);tol.append(tolerance_now)
       if mode=='stock':baseline.append(tolerance_now)
       else:assert tolerance_now>=baseline[len(tol)-1]
       # Equal-column and size-weighted proxy only. Real tail geometry is separate.
       for j,a in enumerate(chosen):
        counts[a]+=1;weight[a]+=size;role[j][a]+=1
        for b in chosen:
         if a!=b:co[a][b]+=1;bc[a][b]+=size
      pairs=[co[a][b] for a in range(n) for b in range(a+1,n)]
      gp=[]
      for failure in range(n):
       co_row=[co[failure][b] for b in range(n) if b!=failure]
       bc_row=[bc[failure][b] for b in range(n) if b!=failure]
       gp.append((stats(co_row)['max_over_mean'],stats(bc_row)['max_over_mean']))
      pair[['stock','hash','cyclic'].index(mode)]=dict(mode=mode,per_domain=stats(counts),per_domain_weight=stats(weight),pairs=stats(pairs),worst_failed_domain_repair_max_over_mean=max(x[0]for x in gp),worst_weighted_repair_max_over_mean=max(x[1]for x in gp),role_max_over_mean=max(stats(x)['max_over_mean']for x in role),tolerance_min=min(tol),tolerance_max=max(tol))
    return pair
def main():
    root=pathlib.Path(sys.argv[1]);records=[];manifest=[]
    for p in sorted(root.rglob('*.go')):
     if not p.is_file():continue
     b=p.read_bytes();h=hashlib.sha256(b).digest()
     # Distinct exact source identities sampled as deterministic pack-ID proxies.
     records.append((h,len(b)));manifest.append((str(p.relative_to(root)),h.hex(),len(b)))
    by={h:n for h,n in records};records=sorted(by.items())
    rows=[]
    for n,k,m,groupstyle in [(7,2,1,'independent'),(13,3,1,'independent'),(31,4,2,'independent'),(19,4,2,'independent'),(32,8,2,'independent'),(24,6,3,'independent'),(24,6,3,'paired'),(12,4,2,'unequal')]:
     groups=list(range(n)) if groupstyle=='independent' else ([i//2 for i in range(n)] if groupstyle=='paired' else [0]*4+[1]*2+[2]*2+[3]*2+[4]+[5])
     off=find_block(n,k+m)
     rows.append(dict(n=n,k=k,m=m,groupstyle=groupstyle,groups=groups,offsets=off,difference_counts=diff_counts(n,off),metrics=evaluate(n,k,m,groups,records,off)))
    print(json.dumps(dict(corpus=dict(files=len(manifest),unique=len(records),bytes=sum(n for _,n in records),manifest_sha=hashlib.sha256(json.dumps(manifest,separators=(',',':')).encode()).hexdigest(),identity="actual source SHA as source-independent full-column placement proxy, not physical pack IDs"),rows=rows),indent=2))
if __name__=='__main__':main()
