"""Exact native parity coefficient rank characterization (no format changes)."""
import itertools,json,numpy as np
E=np.zeros(510,dtype=np.uint8);L=np.zeros(256,dtype=np.int16);x=1
for i in range(255):E[i]=x;L[x]=i;x<<=1;x^=0x11d if x&256 else 0
E[255:]=E[:255]
assert x==1
T=np.zeros((256,256),dtype=np.uint8);I=np.zeros(256,dtype=np.uint8)
for a in range(1,256):T[a,1:]=E[int(L[a])+L[1:]];I[a]=E[255-int(L[a])]
def rank(a):
 a=np.array(a,dtype=np.uint8,copy=True);n=len(a)
 for c in range(n):
  nz=np.flatnonzero(a[c:,c])
  if not len(nz):return c
  p=c+int(nz[0]);a[[p,c]]=a[[c,p]];a[c]=T[I[a[c,c]],a[c]]
  q=a[:,c].copy();q[c]=0;a^=T[q[:,None],a[c][None,:]]
 return n
def test(k,m,kind):
 if kind=="native":P=np.array([[E[(r*(k-1-j))%255]for j in range(k)]for r in range(m)],dtype=np.uint8)
 else:P=np.array([[I[j^(k+r)]for j in range(k)]for r in range(m)],dtype=np.uint8)
 cases=bad=0;witness=None
 for d in range(1,min(k,m)+1):
  for lost in itertools.combinations(range(k),d):
   for present in itertools.combinations(range(m),d):
    a=P[np.ix_(present,lost)];cases+=1
    if rank(a)!=d:
     bad+=1
     if witness is None:witness=dict(lost_data=lost,available_parity_rows=present,missing_parity=[p for p in range(m)if p not in present],rank=rank(a),matrix=a.tolist())
 return cases,bad,witness
for k in range(1,17):
 for m in range(1,5):
  n,b,w=test(k,m,"native");cn,cb,cw=test(k,m,"cauchy")
  assert n==cn and not cb
  print(json.dumps(dict(k=k,m=m,cases=n,native_rank_deficient=b,cauchy_rank_deficient=cb,witness=w)))
