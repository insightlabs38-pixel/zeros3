"""Small m=2 template-unfold vector code reference inspired by OSDI26 WiseCode.
Independent GF(256), exact all-pair rank proof and real file-backed repair.
Not a reproduction of WiseCode's published general coefficient search, native
ZeroS3 format, MDS claim for another geometry, or network throughput benchmark.
"""
import argparse,hashlib,itertools,json,os,random,tempfile,time
from pathlib import Path
import numpy as np

A=4;M=2;SLICE=16<<10
# GF(256), primitive polynomial x^8+x^4+x^3+x^2+1; exact independent tables.
EXP=np.zeros(510,dtype=np.uint8);LOG=np.zeros(256,dtype=np.int16)
x=1
for i in range(255):EXP[i]=x;LOG[x]=i;x<<=1;x^=0x11d if x&256 else 0
assert x==1 and len(set(map(int,EXP[:255])))==255
EXP[255:]=EXP[:255]
MUL=np.zeros((256,256),dtype=np.uint8)
for i in range(1,256):MUL[i,1:]=EXP[int(LOG[i])+LOG[1:]]
INV=np.zeros(256,dtype=np.uint8)
for i in range(1,256):INV[i]=EXP[255-int(LOG[i])]

def inverse(a):
 a=np.array(a,dtype=np.uint8,copy=True)
 n=len(a);z=np.eye(n,dtype=np.uint8)
 for c in range(n):
  nz=np.flatnonzero(a[c:,c])
  if len(nz)==0:return None
  p=c+int(nz[0])
  if p!=c:a[[p,c]]=a[[c,p]];z[[p,c]]=z[[c,p]]
  k=INV[a[c,c]];a[c]=MUL[k,a[c]];z[c]=MUL[k,z[c]]
  for i in range(n):
   if i!=c and a[i,c]:
    k=a[i,c];a[i]^=MUL[k,a[c]];z[i]^=MUL[k,z[c]]
 assert np.array_equal(a,np.eye(n,dtype=np.uint8))
 return z

def column_ids(cols):
 return [i*A+j for i in cols for j in range(A)]
def sx(i):
 # Narrow 4-chunk m=2 template with alpha=4, repeat over width.
 return ((i%4)//2,i%2)
def parity_check(n,lam,vector):
 h=np.zeros((M*A,n*A),dtype=np.uint8)
 for i in range(n):
  s,x=sx(i)
  for j in range(A):
   digit=(j>>s)&1
   v=lam[2*i+digit] if vector else lam[2*i]
   rows={j}
   if vector:rows.add((j&~(1<<s))|(x<<s))
   for stripe in rows:
    h[M*stripe,i*A+j]=1
    h[M*stripe+1,i*A+j]=v
 return h

def all_rank(n,h):
 bad=[]
 for pair in itertools.combinations(range(n),M):
  if inverse(h[:,column_ids(pair)]) is None:bad.append(pair)
 return bad
def choose(n):
 for trial in range(64):
  p=random.Random(168600+n*97+trial).sample(range(1,256),2*n)
  h=parity_check(n,p,True)
  # First local groups as a search shortcut, then independent exhaustive
  # verification of all possible pairs; no theorem is assumed in result.
  local=[ij for ij in itertools.combinations(range(n),2)if sx(ij[0])[0]==sx(ij[1])[0]]
  if any(inverse(h[:,column_ids(pair)]) is None for pair in local):continue
  failures=all_rank(n,h)
  if not failures:return h,p,trial,len(local)
 raise AssertionError(f"no coefficients width {n} in bounded search")

def apply(h,d):
 # Dense scalar equations over actual subchunk bytes; independent of native codec.
 assert h.shape[1]==d.shape[0]
 out=np.zeros((h.shape[0],d.shape[1]),dtype=np.uint8)
 for i,row in enumerate(h):
  for j in np.flatnonzero(row):out[i]^=MUL[row[j],d[j]]
 return out

def encode(h,data,n):
 k=n-M;d=np.frombuffer(data,dtype=np.uint8).reshape(k*A,SLICE)
 inv=inverse(h[:,k*A:]);assert inv is not None
 parity=apply(inv,apply(h[:,:k*A],d))
 all_data=np.vstack([d,parity])
 assert not np.any(apply(h,all_data))
 return all_data

def repair(h,rows,unknown,known,blocks):
 lhs=h[np.ix_(rows,unknown)]
 inv=inverse(lhs);assert inv is not None
 rhs=apply(h[np.ix_(rows,known)],blocks)
 return apply(inv,rhs)

def vector_single(h,n,lost):
 s,x=sx(lost)
 rows=[M*j+r for j in range(A)if (j>>s)&1==x for r in range(M)]
 unknown=column_ids([lost])
 used=np.any(h[rows]!=0,axis=0)
 for j in unknown:used[j]=False
 known=list(map(int,np.flatnonzero(used)))
 z=sum(i!=lost and sx(i)==sx(lost)for i in range(n))
 expected=(n-1-z)*(A//M)+z*A
 assert len(known)==expected
 return rows,unknown,known

def rs_single(h,n,lost):
 spare=next(i for i in range(n)if i!=lost)
 unknown=column_ids([lost,spare])
 known=column_ids([i for i in range(n)if i not in [lost,spare]])
 return list(range(M*A)),unknown,known

def file_panel(h,all_data,n,vector,dir):
 # Every helper slice is read once, and its separate stored SHA is also
 # fetched and checked against the independently held root digest inventory.
 # The 32 B proof bytes are counted identically for both layouts.
 total=0;calls=0;duration=0;reads=[]
 fd=[];hashes=[]
 for i in range(n):
  b=all_data[i*A:(i+1)*A].tobytes()
  ds=[hashlib.sha256(b[j*SLICE:(j+1)*SLICE]).digest()for j in range(A)]
  file=dir/f"{i:03}.bin"
  file.write_bytes(b+b"".join(ds))
  fd.append(os.open(file,os.O_RDONLY));hashes.append(ds)
 try:
  def fetch(known):
   nonlocal total,calls
   out=[]
   for k in known:
    i,j=divmod(k,A)
    b=os.pread(fd[i],SLICE,j*SLICE)
    proof=os.pread(fd[i],32,A*SLICE+j*32)
    total+=len(b)+len(proof);calls+=2
    assert len(b)==SLICE and hashlib.sha256(b).digest()==proof==hashes[i][j]
    out.append(np.frombuffer(b,dtype=np.uint8))
   return np.array(out,dtype=np.uint8)
  for lost in range(n):
   rows,unknown,known=vector_single(h,n,lost) if vector else rs_single(h,n,lost)
   before=total;t=time.perf_counter_ns()
   rebuilt=repair(h,rows,unknown,known,fetch(known));duration+=time.perf_counter_ns()-t
   # RS also solves a second unknown healthy column; check the lost column,
   # not just a recomputed parity against the same buffered data.
   assert rebuilt[:A].tobytes()==all_data[lost*A:(lost+1)*A].tobytes()
   reads.append(total-before)
  singles=(total,calls,duration,min(reads),max(reads))
  total=calls=duration=0
  rng=random.Random(168603+n);pairs=list(itertools.combinations(range(n),2))
  chosen=pairs if n<=8 else rng.sample(pairs,12)
  for pair in chosen:
   unknown=column_ids(pair);known=column_ids([i for i in range(n)if i not in pair])
   t=time.perf_counter_ns();r=repair(h,list(range(M*A)),unknown,known,fetch(known));duration+=time.perf_counter_ns()-t
   assert r.tobytes()==all_data[unknown].tobytes()
  return singles,(len(chosen),total,calls,duration)
 finally:
  for f in fd:os.close(f)

def run(n,paths):
 h,lam,retry,local=choose(n)
 rs=parity_check(n,lam,False);assert not all_rank(n,rs)
 print(json.dumps(dict(width=n,k=n-M,alpha=A,template=4,coeff=lam,search_retry=retry,local_rank_cases=local,exact_all_pair_ranks=n*(n-1)//2)))
 for name,path in paths:
  source=Path(path).read_bytes()
  data=source[:(n-M)*A*SLICE];assert len(data)==(n-M)*A*SLICE
  for vector,H in [(False,rs),(True,h)]:
   t=time.perf_counter_ns();all_data=encode(H,data,n);enc=time.perf_counter_ns()-t
   with tempfile.TemporaryDirectory(prefix="wise-reference-") as d:
    single,double=file_panel(H,all_data,n,vector,Path(d))
   print(json.dumps(dict(width=n,family=name,vector=vector,data_sha=hashlib.sha256(data).hexdigest(),parity_sha=hashlib.sha256(all_data[(n-M)*A:].tobytes()).hexdigest(),data_bytes=len(data),parity_bytes=M*A*SLICE,encode_ns=enc,single_repairs=n,single_helper_bytes=single[0],single_calls=single[1],single_ns=single[2],single_min=single[3],single_max=single[4],double_repairs=double[0],double_helper_bytes=double[1],double_calls=double[2],double_ns=double[3])))
def main():
 ap=argparse.ArgumentParser();ap.add_argument("text");ap.add_argument("elf");a=ap.parse_args()
 for n in [8,18,32,64]:run(n,[("go-source",a.text),("go-elf",a.elf)])
if __name__=="__main__":main()
