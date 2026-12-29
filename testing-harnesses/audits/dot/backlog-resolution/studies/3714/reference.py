"""Additional low-cost deterministic placement orders; compare actual source proxy."""
import collections,hashlib,importlib.util,json,math,pathlib,sys,time
p=pathlib.Path(__file__).parent.parent/'3711/placement.py'
spec=importlib.util.spec_from_file_location('orig',p);orig=importlib.util.module_from_spec(spec);spec.loader.exec_module(orig)
MASK=(1<<64)-1
def permutation(n,h,mode):
    start=int.from_bytes(h[:8],'big')%n
    if mode=='affine':
      units=[i for i in range(1,n) if math.gcd(i,n)==1]
      stride=units[int.from_bytes(h[8:16],'big')%len(units)]
      return [(start+stride*i)%n for i in range(n)]
    # Stable non-cryptographic placement shuffle; input is already SHA-256.
    # No use as content identity, integrity proof, or security randomness.
    state=int.from_bytes(h[8:16],'big')
    def next64():
      nonlocal state
      state=(state+0x9e3779b97f4a7c15)&MASK
      z=state;z=((z^(z>>30))*0xbf58476d1ce4e5b9)&MASK
      z=((z^(z>>27))*0x94d049bb133111eb)&MASK
      return z^(z>>31)
    order=list(range(n))
    for i in range(n-1,0,-1):
      limit=(1<<64)//(i+1)*(i+1)
      v=next64()
      while v>=limit:v=next64()
      j=v%(i+1);order[i],order[j]=order[j],order[i]
    return order
def metrics(n,k,m,groups,records,mode):
    w=k+m;count=[0]*n;weighted=[0]*n;co=[[0]*n for _ in range(n)];bc=[[0]*n for _ in range(n)]
    baseline=[];roles=[[0]*n for _ in range(w)];tols=[]
    start=time.monotonic_ns()
    for h,size in records:
      if mode in ('hash','stock'):
       chosen=orig.choose(n,w,groups,h,mode,[])
      else:
       order=permutation(n,h,mode);busy=set();loads=collections.Counter();chosen=[]
       for j in range(w):
        at=min((x for x in order if x not in busy),key=lambda x:loads[groups[x]])
        chosen.append(at);busy.add(at);loads[groups[at]]+=1
      tol=orig.tolerance(chosen,groups,m);tols.append(tol)
      for j,a in enumerate(chosen):
       count[a]+=1;weighted[a]+=size;roles[j][a]+=1
       for b in chosen:
        if a!=b:co[a][b]+=1;bc[a][b]+=size
    elapsed=time.monotonic_ns()-start
    ratios=[(orig.stats([co[i][j]for j in range(n)if j!=i])['max_over_mean'],orig.stats([bc[i][j]for j in range(n)if j!=i])['max_over_mean'])for i in range(n)]
    return dict(mode=mode,per_domain=orig.stats(count),weighted=orig.stats(weighted),pairs=orig.stats([co[i][j]for i in range(n)for j in range(i+1,n)]),worst_pair_ratio=max(x[0]for x in ratios),worst_weighted_ratio=max(x[1]for x in ratios),role_ratio=max(orig.stats(x)['max_over_mean']for x in roles),tolerance_min=min(tols),tolerance_max=max(tols),reference_wall_ns=elapsed)
def main():
 root=pathlib.Path(sys.argv[1]);prior=json.load(open(p.parent/'out/result.json'));m=[]
 for f in sorted(root.rglob('*.go')):
  if f.is_file():
   b=f.read_bytes();h=hashlib.sha256(b).hexdigest();m.append((str(f.relative_to(root)),h,len(b)))
 assert hashlib.sha256(json.dumps(m,separators=(',',':')).encode()).hexdigest()==prior['corpus']['manifest_sha']
 records=sorted({bytes.fromhex(h):n for _,h,n in m}.items())
 rows=[]
 for r in prior['rows']:
  n,k,m,groups=(r[x]for x in ('n','k','m','groups'))
  out=[metrics(n,k,m,groups,records,mode) for mode in ('stock','hash','affine','shuffle')]
  for q in out:assert q['tolerance_min']>=out[0]['tolerance_min']
  for q,old in zip(out[:2],r['metrics'][:2]):
   assert q['worst_pair_ratio']==old['worst_failed_domain_repair_max_over_mean'] and q['worst_weighted_ratio']==old['worst_weighted_repair_max_over_mean']
  rows.append(dict(n=n,k=k,m=m,groupstyle=r['groupstyle'],metrics=out))
 print(json.dumps(dict(corpus=prior['corpus'],rows=rows),indent=2))
if __name__=='__main__':main()
