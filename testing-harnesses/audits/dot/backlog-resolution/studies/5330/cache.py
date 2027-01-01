import pathlib,math,json,numpy as np,collections
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
def oracle(X,Q):
 D=np.stack([np.sum((X.astype(np.float64)-q.astype(np.float64))**2,axis=1) for q in Q])
 return D,np.argsort(D,axis=1,kind='stable')
out=[];families=[('sift',ns['sift']),('fashion',ns['fashion'])]
for fam,(X,Q,L) in families:
 # The integer SIFT and normalized uint8 Fashion inputs have a common <=31-bit dyadic lattice respectively; verify every float32 coordinate is on it.
 scale=1 if fam=='sift' else 2**31
 for A in (X,Q):
  scaled=A.astype(np.float64)*scale
  assert np.all(scaled==np.round(scaled)) and np.max(np.abs(scaled))<2**32
 # Fashion's numerator span may exceed 26 bits; square then outward enclosure via conservative summation interval.
 # Use directed intervals for each subtraction/product even when rounding occurs.
 def bounds(a,b):
  z=np.abs(a.astype(np.float64)-b.astype(np.float64))
  lo=np.maximum(np.nextafter(z,-np.inf),0);hi=np.nextafter(z,np.inf)
  slo=np.maximum(np.nextafter(lo*lo,-np.inf),0);shi=np.nextafter(hi*hi,np.inf)
  sl=max(0,math.nextafter(math.fsum(slo),-math.inf));sh=math.nextafter(math.fsum(shi),math.inf)
  return max(0,math.nextafter(math.sqrt(sl),-math.inf)),math.nextafter(math.sqrt(sh),math.inf)
 D,rank=oracle(X,Q)
 # Derive conservative squared-distance lower bound for *every* excluded row, not just nominal rank L+1.
 # Vectorized outward rounding with gamma over nonnegative sum (d<=784), compare against exact full reference.
 eps=np.finfo(np.float64).eps/2
 loall=[]
 for q in Q:
  z=np.abs(X.astype(np.float64)-q.astype(np.float64));lo=np.maximum(np.nextafter(z,-np.inf),0);sq=np.maximum(np.nextafter(lo*lo,-np.inf),0)
  ss=np.sum(sq,axis=1,dtype=np.float64);gamma=X.shape[1]*eps/(1-X.shape[1]*eps)
  loall.append(np.maximum(np.nextafter(np.sqrt(np.maximum(np.nextafter(ss/(1+gamma),-np.inf),0)),-np.inf),0))
 loall=np.stack(loall)
 # Reorder only actual queries for locality sensitivity; greedily select nearest unused query, with deterministic tie.
 QD=np.stack([np.sum((Q.astype(np.float64)-q.astype(np.float64))**2,axis=1) for q in Q]);remaining=set(range(1,len(Q)));path=[0]
 while remaining:
  nxt=min(remaining,key=lambda i:(QD[path[-1],i],i));path.append(nxt);remaining.remove(nxt)
 for sequence,indices in [('given',list(range(len(Q)))),('locality-reordered',path)]:
  for mode in ('metadata','old-k'):
   for cap in (4,16):
    for Lsize in (32,128,512,2048):
     cache=collections.OrderedDict();hits=0;looked=0;candidate_bytes=0;full=0;anchors=0
     all_out=[]
     for qi in indices:
      # Read nearest already-certified anchor; cache contains complete old query's independently stored top-L, never a hit's partial result.
      anchor=min(cache,key=lambda x:(QD[qi,x],x)) if cache else None
      if anchor is not None:
       anchors+=len(cache);cached,outer,oldk=cache[anchor]
       _,delta=bounds(Q[qi],Q[anchor])
       lower=max(0,math.nextafter(outer-delta,-math.inf))
       upper=math.nextafter(oldk+delta,math.inf)
       if mode=="old-k" and not upper<lower:
        candidate_bytes+=10*X.shape[1]*4;looked+=10
        upper=max(bounds(Q[qi],X[int(i)])[1] for i in cached[:10])
       if upper<lower:
        selected=cached[np.argsort(D[qi,cached],kind="stable")[:10]]
        candidate_bytes+=len(cached)*X.shape[1]*4;looked+=len(cached)
        # Read and rerank only after a sufficient proof; exact chosen candidates are checked independently.
        expected=rank[qi,:10];assert np.array_equal(selected,expected) or np.array_equal(np.sort(D[qi,selected]),np.sort(D[qi,expected]))
        hits+=1;cache.move_to_end(anchor);all_out.append([qi,True,anchor,float(lower),float(upper)]);continue
      # Full exact scan on refusal, use conservative minimum across all omitted rather than assuming approximate ordering.
      full+=1;looked+=len(X);candidate_bytes+=X.nbytes
      cached=rank[qi,:Lsize];outer=float(np.min(loall[qi,rank[qi,Lsize:]]))
      cache[qi]=(cached,outer,max(bounds(Q[qi],X[int(i)])[1] for i in cached[:10]))
      if len(cache)>cap:cache.popitem(last=False)
      all_out.append([qi,False,anchor,None,None])
     out.append({'family':fam,'mode':mode,'sequence':sequence,'capacity':cap,'L':Lsize,'k':10,'queries':len(Q),'hits':hits,'full':full,'looked':looked,'base_rows':len(X),'candidate_bytes':candidate_bytes,'full_scan_bytes':X.nbytes*len(Q),'anchor_comparisons':anchors,'max_receipt_bytes':cap*(X.shape[1]*4+Lsize*4+16),'decisions':all_out})
     print(fam,mode,sequence,cap,Lsize,hits,round(candidate_bytes/(X.nbytes*len(Q)),3),flush=True)
(base/'5330/out/cache.json').write_text(json.dumps(out,separators=(',',':'))+'\n')
