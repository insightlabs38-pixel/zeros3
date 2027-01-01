import math,re,json,hashlib
from fractions import Fraction
from pathlib import Path
P=Path(__file__).parent
b=(P/'owner-questions.txt').read_bytes()
assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='51166a310b4182d0928e6cb65cab7261cdf04146'
alpha=Fraction(1,20)
N=200;K=10
def C(n,k):
 return math.comb(n,k) if 0<=k<=n else 0
def tail(N,B,n,x):
 return Fraction(sum(C(B,j)*C(N-B,n-j) for j in range(max(0,n-(N-B)),min(x,B,n)+1)),C(N,n))
def upper(N,n,x,a=alpha):
 # Lower tail decreases in B. Invert the exact one-sided test.
 assert 0<=x<=n<=N and 0<a<1
 lo=x;hi=N-(n-x)
 while lo<hi:
  m=(lo+hi+1)//2
  if tail(N,m,n,x)>a:lo=m
  else:hi=m-1
 return lo
def needed(N,B,a=alpha):
 lo=0;hi=N
 while lo<hi:
  m=(lo+hi)//2
  if tail(N,B,m,0)<=a:hi=m
  else:lo=m+1
 return lo
def out(**d):print(json.dumps(d,sort_keys=True))
def emit_panels():
 lines=b.decode().split('\n\n')[0].splitlines()[1:]
 n=0
 for l in lines:
  if ' auto ' not in l:continue
  m=re.fullmatch(r'(w[12]) (\w+) auto recall (\S+) promised (\S+) widened (\S+) exact (\S+) compared (\d+) ms (\S+)',l);assert m,l
  family,arm,r,p,w,e,comp,ms=m.groups();w=0 if w=='None' else int(w);e=0 if e=='None' else int(e)
  missing=(1-Fraction(r))*N*K;assert missing.denominator==1;missing=int(missing)
  assert 0<=e<=w<=N
  # Exact fallback cohort is inside flagged W. No assumptions about unflagged complete results.
  capacity=(w-e)*K;other=(N-w)*K
  low=max(0,missing-other);high=min(missing,capacity);assert low<=high
  def witness(flagmiss):
   a=[0]*e;rem=flagmiss
   for _ in range(w-e):v=min(K,rem);a.append(v);rem-=v
   assert rem==0
   rem=missing-flagmiss
   for _ in range(N-w):v=min(K,rem);a.append(v);rem-=v
   assert rem==0 and len(a)==N and sum(a)==missing and sum(a[:w])==flagmiss
   return sum(x>0 for x in a[:w]),sum(x>0 for x in a[w:])
  a=witness(low);z=witness(high)
  out(kind='actual_aggregate_partial_id',family=family,arm=arm,n=N,k=K,mean_recall=float(Fraction(r)),reported_measured=float(Fraction(p)),widened=w,exact_fallback=e,misses=missing,flagged_miss_range=[low,high],unflagged_miss_range=[missing-high,missing-low],synthetic_witness_min_flagged_bad=a,synthetic_witness_max_flagged_bad=z,unflagged_recall_range=[1-(missing-low)/other,1-(missing-high)/other] if other else None)
  n+=1
 assert n==6
def exhaustive():
 families=0;maxrisk=Fraction(0)
 for N in range(1,16):
  for n in range(N+1):
   for B in range(N+1):
    risk=sum(Fraction(C(B,x)*C(N-B,n-x),C(N,n)) for x in range(n+1) if B>upper(N,n,x))
    assert risk<=alpha,(N,n,B,risk)
    maxrisk=max(maxrisk,risk);families+=1
 out(kind='finite_exact_fixed_coverage',panels=families,worst=float(maxrisk))
 # Every ordered binary path represented by a uniformly random B-subset.
 # Step alpha_j=alpha/(j*(j+1)); exact terminal count known, no peeking inflation.
 import itertools
 panels=0;worst=Fraction(0)
 for N in range(1,11):
  for B in range(N+1):
   bad=0;count=0
   for idx in itertools.combinations(range(N),B):
    idx=set(idx);x=0;failed=False
    for n in range(1,N+1):
     x+=int(n-1 in idx)
     if B>upper(N,n,x,alpha/Fraction(n*(n+1))):failed=True;break
    bad+=failed;count+=1
   risk=Fraction(bad,count);assert risk<=alpha
   worst=max(worst,risk);panels+=1
 out(kind='finite_exact_any_look_alpha_spending',panels=panels,worst=float(worst))
def sample_cost():
 for nrows in [200,1000,10000]:
  for rate in [Fraction(1,100),Fraction(1,20),Fraction(1,10)]:
   B=(nrows*rate.numerator+rate.denominator-1)//rate.denominator
   n=needed(nrows,B)
   assert tail(nrows,B,n,0)<=alpha
   assert n==0 or tail(nrows,B,n-1,0)>alpha
   out(kind='zero_failure_sample_cost',population=nrows,minimum_bad=B,samples=n,confidence=float(1-alpha),zero_failure_upper_bad=upper(nrows,n,0),risk=float(tail(nrows,B,n,0)))
 # Independent exact two-stratum fixed sample confidence: all success control.
 for a,b,m1,m2 in [(62,138,30,50),(190,10,60,10),(0,200,0,100)]:
  u1=upper(a,m1,0,alpha/2);u2=upper(b,m2,0,alpha/2)
  un=upper(a+b,m1+m2,0)
  out(kind='hypothetical_zero_failure_stratified',population=[a,b],samples=[m1,m2],upper_bad=[u1,u2],mean_recall_lower=1-(u1+u2)/(a+b),unstratified_same_total_sample=1-un/(a+b))
if __name__=='__main__':
 emit_panels();exhaustive();sample_cost()
