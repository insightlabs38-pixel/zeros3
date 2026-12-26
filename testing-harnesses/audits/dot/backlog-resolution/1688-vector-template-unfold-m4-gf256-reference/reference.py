"""m=4 template-unfold reference inspired by WiseCode, native-style GF(256).
Exact exhaustive m-column rank for each reported geometry, actual file-backed
source and executable selected repair; no native format, no network claim.
"""
import argparse,hashlib,itertools,json,os,random,tempfile,time
from pathlib import Path
import numpy as np
N=256
EXP=np.zeros(510,dtype=np.uint8);LOG=np.zeros(N,dtype=np.int16)
x=1
for i in range(255):
 EXP[i]=x;LOG[x]=i;x<<=1
 if x&N:x^=0x11d
assert x==1 and len(set(map(int,EXP[:255])))==255
EXP[255:]=EXP[:255]
MUL=np.zeros((N,N),dtype=np.uint8)
for i in range(1,N):MUL[i,1:]=EXP[int(LOG[i])+LOG[1:]]
INV=np.zeros(N,dtype=np.uint8)
for i in range(1,N):INV[i]=EXP[255-int(LOG[i])]
M=4;SLICE=16<<10
def mul(a,b):return MUL[a,b]
def inv(a):return INV[a]
def gauss(a,need_inverse=False):
 a=np.array(a,dtype=np.uint8,copy=True);nr,nc=a.shape;r=0;ids=np.arange(nr)
 z=np.eye(nr,dtype=np.uint8) if need_inverse else None
 for c in range(nc):
  nz=np.flatnonzero(a[r:,c])
  if not len(nz):continue
  p=r+int(nz[0])
  if p!=r:
   a[[p,r]]=a[[r,p]];ids[[p,r]]=ids[[r,p]]
   if z is not None:z[[p,r]]=z[[r,p]]
  k=inv(a[r,c]);a[r]=mul(k,a[r])
  if z is not None:z[r]=mul(k,z[r])
  f=a[:,c].copy();f[r]=0
  a^=mul(f[:,None],a[r][None,:])
  if z is not None:z^=mul(f[:,None],z[r][None,:])
  r+=1
  if r==nr:break
 return r,list(map(int,ids[:r])),z
def inverse(a):
 r,_,z=gauss(a,True);return z if r==len(a) else None

def colids(cols,a):return [i*a+j for i in cols for j in range(a)]
def sx(i,template):return (i%template//M,i%M)
def matrix(n,alpha,template,lam,vector):
 h=np.zeros((M*alpha,n*alpha),dtype=np.uint8)
 for i in range(n):
  s,x=sx(i,template);stride=M**s
  for j in range(alpha):
   digit=j//stride%M
   v=lam[i*M+digit] if vector else lam[i*M]
   rows={j}
   if vector:rows.add(j+(x-digit)*stride)
   coeff=[1,v]
   for k in range(2,M):coeff.append(int(mul(coeff[-1],v)))
   for row in rows:h[M*row:M*(row+1),i*alpha+j]=coeff
 return h
def rank_all(h,n,a):
 for ids in itertools.combinations(range(n),M):
  if gauss(h[:,colids(ids,a)])[0]!=M*a:return ids
 return None

def choose(n,a,t):
 # Assign coefficients incrementally within actual local groups. Never
 # claim the local checks prove the final geometry by themselves: full
 # independent rank verification follows completion.
 for attempt in range(4):
  rng=random.Random(168800+n*97+a+attempt)
  lam=[];retry_total=0;checked=0
  for i in range(n):
   done=False
   for retry in range(128):
    available=[x for x in range(1,N)if x not in lam]
    cand=lam+rng.sample(available,M)
    h=matrix(i+1,a,t,cand,True)
    same=[j for j in range(i)if sx(j,t)[0]==sx(i,t)[0]]
    ok=True
    for prev in itertools.combinations(same,M-1):
     checked+=1
     if gauss(h[:,colids(prev+(i,),a)])[0]!=M*a:ok=False;break
    if ok:lam=cand;done=True;break
    retry_total+=1
   if not done:break
  if len(lam)!=n*M:continue
  h=matrix(n,a,t,lam,True)
  if rank_all(h,n,a) is None:return h,lam,retry_total,checked,attempt
 raise AssertionError("GF256 incremental search exhausted")

def apply(h,d):
 ans=np.zeros((h.shape[0],d.shape[1]),dtype=np.uint8)
 for i,row in enumerate(h):
  for j in np.flatnonzero(row):ans[i]^=mul(row[j],d[j])
 return ans

def encode(h,n,a,data):
 d=np.frombuffer(data,dtype=np.uint8).astype(np.uint8).reshape((n-M)*a,SLICE)
 z=inverse(h[:,len(d):]);assert z is not None
 ans=np.vstack([d,apply(z,apply(h[:,:len(d)],d))]);assert not np.any(apply(h,ans))
 return ans
def vector_rows(h,n,a,t,lost):
 unknown=colids(lost,a)
 if len(lost)==1:
  s,x=sx(lost[0],t)
  rows=[M*j+r for j in range(a)if j//(M**s)%M==x for r in range(M)]
 else:
  rows=[];remain=list(range(a));rank=0
  while rank<len(unknown):
   best=None
   for j in remain:
    new=rows+[M*j+r for r in range(M)]
    value=gauss(h[np.ix_(new,unknown)])[0]
    if best is None or value>best[0]:best=(value,j,new)
   if best is None or best[0]<=rank:raise AssertionError("rank selection stalled")
   rank,j,rows=best;remain.remove(j)
 rank,pivot,_=gauss(h[np.ix_(rows,unknown)])
 assert rank==len(unknown)
 rows=[rows[i]for i in pivot]
 use=np.any(h[rows]!=0,axis=0);use[unknown]=False
 return rows,unknown,list(map(int,np.flatnonzero(use)))
def rs_rows(h,n,a,lost):
 unknown=colids(lost+list(i for i in range(n)if i not in lost)[:M-len(lost)],a)
 used=set(unknown);return list(range(M*a)),unknown,[i for i in range(n*a)if i not in used]

def file_repairs(h,arr,n,a,t,vector,path):
 fs=[];proofs=[]
 for i in range(n):
  b=arr[i*a:(i+1)*a].astype(np.uint8).tobytes()
  ds=[hashlib.sha256(b[j*SLICE:(j+1)*SLICE]).digest()for j in range(a)]
  file=path/f"{i:03}.bin";file.write_bytes(b+b"".join(ds));fs.append(os.open(file,os.O_RDONLY));proofs.append(ds)
 try:
  result=[]
  rng=random.Random(168701+n*13+a)
  for d in range(1,M+1):
   combos=list(itertools.combinations(range(n),d));chosen=combos if d==1 else rng.sample(combos,min(12,len(combos)))
   byte_count=0;calls=0;elapsed=0;counts=[]
   for lost0 in chosen:
    lost=list(lost0);begin=time.perf_counter_ns()
    rows,unknown,known=vector_rows(h,n,a,t,lost)if vector else rs_rows(h,n,a,lost)
    z=inverse(h[np.ix_(rows,unknown)]);assert z is not None
    payload=[]
    for k in known:
     i,j=divmod(k,a)
     b=os.pread(fs[i],SLICE,j*SLICE);proof=os.pread(fs[i],32,a*SLICE+j*32)
     assert len(b)==SLICE and hashlib.sha256(b).digest()==proof==proofs[i][j]
     byte_count+=len(b)+len(proof);calls+=2
     payload.append(np.frombuffer(b,dtype=np.uint8).astype(np.uint8))
    data=apply(z,apply(h[np.ix_(rows,known)],np.array(payload,dtype=np.uint8)))
    want=arr[colids(lost,a)]
    assert np.array_equal(data[:len(want)],want)
    elapsed+=time.perf_counter_ns()-begin;counts.append(len(known))
   result.append(dict(losses=d,cases=len(chosen),helper=byte_count,calls=calls,elapsed_ns=elapsed,min_helpers=min(counts),max_helpers=max(counts)))
  return result
 finally:
  for f in fs:os.close(f)

def main():
 ap=argparse.ArgumentParser();ap.add_argument("source");ap.add_argument("elf");p=ap.parse_args()
 for n,a,t in [(20,4,4),(20,16,8)]:
  before=time.perf_counter_ns();h,lam,retry,local,attempt=choose(n,a,t);rankns=time.perf_counter_ns()-before
  rs=matrix(n,a,t,lam,False)
  # The Vandermonde scalar control is formally MDS for distinct coefficients,
  # still independently verify exact full matrices at small widths.
  assert rank_all(rs,n,a) is None
  print(json.dumps(dict(width=n,alpha=a,template=t,k=n-M,m=M,coeff=lam,retries=retry,attempt=attempt,local_cases=local,rank_cases=len(list(itertools.combinations(range(n),M))),rank_ns=rankns)),flush=True)
  for family,path in [("go-source",p.source),("go-elf",p.elf)]:
   data=Path(path).read_bytes()[:(n-M)*a*SLICE]
   assert len(data)==(n-M)*a*SLICE
   for vector,H in [(False,rs),(True,h)]:
    before=time.perf_counter_ns();arr=encode(H,n,a,data);enc=time.perf_counter_ns()-before
    with tempfile.TemporaryDirectory(prefix="wise-m4-") as d:result=file_repairs(H,arr,n,a,t,vector,Path(d))
    print(json.dumps(dict(width=n,alpha=a,template=t,family=family,vector=vector,data_bytes=len(data),parity_bytes=M*a*SLICE,data_sha=hashlib.sha256(data).hexdigest(),parity_sha=hashlib.sha256(arr[(n-M)*a:].astype(np.uint8).tobytes()).hexdigest(),encode_ns=enc,repairs=result)),flush=True)
if __name__=="__main__":main()
