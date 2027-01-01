import math,hashlib,json,sys
from pathlib import Path
from fractions import Fraction
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='c6317f4abacfed766782500b29789913bf1ebf07'
s=b.decode();a=s.index('func vqMeasure(');z=s.index('\n// ---- graphs and vectors',a);fn=s[a:z]
assert 'sq += r.Recall * r.Recall' in fn and 'r.Least = max(0, r.Recall*n/(n+1)-2*math.Sqrt(sq/n/(n+1)))' in fn
print(json.dumps({'kind':'source','function_sha256':hashlib.sha256(fn.encode()).hexdigest()}))
def least(n,j):
 p=j/n;ss=n*p*(1-p)+p*p
 return max(0,p*n/(n+1)-2*math.sqrt(ss/n/(n+1)))
def direct(n,j):
 a=[0.]*(n-j)+[1.]*j;p=sum(a)/n
 ss=sum((y-p)**2 for y in a)+p*p
 return max(0,p*n/(n+1)-2*math.sqrt(ss/n/(n+1)))
def C(n,k):return math.comb(n,k) if 0<=k<=n else 0
def hype(N,B,n,j):
 return Fraction(sum(C(B,x)*C(N-B,n-x) for x in range(max(j,0,n-(N-B)),min(n,B)+1)),C(N,n))
def bino(n,p,j):
 a,d=p.numerator,p.denominator
 return Fraction(sum(C(n,x)*a**x*(d-a)**(n-x) for x in range(j,n+1)),d**n)
def threshold(n,p,fn):
 # The first sample outcome whose asserted lower bound exceeds p.
 return next((j for j in range(n+1) if fn(n,j)>float(p)),n+1)
def exact_threshold(n,prob,alpha):
 lo=0;hi=n+1
 while lo<hi:
  mid=(lo+hi)//2
  if prob(mid)<=alpha:hi=mid
  else:lo=mid+1
 return lo
def emit(d):print(json.dumps(d,sort_keys=True))
def main():
 panels=0
 for n in [5,10,20,50,100,200,400,800]:
  for j in range(n+1):
   if j:assert least(n,j)>=least(n,j-1)
   assert abs(least(n,j)-direct(n,j))<1e-12,(n,j)
   panels+=1
 emit({'kind':'source_formula_differential','panels':panels})
 # Exact rational population grids, binary outcomes suffice as a counterexample.
 alpha=Fraction(1,20);ks=[5,10,20,50,100,200];rates=[Fraction(x,1000) for x in [100,300,500,700,800,850,900,925,950,960,970,975,980,985,990,995,999]]
 for N in [200,1000,10000]:
  for n in ks:
   if n>N:continue
   worst=[Fraction(0),None];exworst=Fraction(0);panels=0;unsafe=0
   for rate in rates:
    B=int(N*rate);p=Fraction(B,N)
    if p in (0,1):continue
    j=threshold(n,p,least);v=hype(N,B,n,j)
    exact=exact_threshold(n,lambda x:hype(N,B,n,x),alpha)
    risk=hype(N,B,n,exact);assert risk<=alpha
    exworst=max(exworst,risk);panels+=1
    if v>alpha:unsafe+=1
    if v>worst[0]:worst=[v,(B,j,exact,risk)]
   emit({'kind':'finite_grid','population':N,'sample':n,'panels':panels,'heuristic_over_alpha':unsafe,'worst_heuristic_risk':float(worst[0]),'worst_exact_risk':float(exworst),'worst_at':None if worst[1] is None else [worst[1][0],worst[1][1],worst[1][2],float(worst[1][3])]})
 # IID queries (not iid neighbors); exact rational binomial tails and familywise Bonferroni.
 for n in ks:
  maxrisk=Fraction(0);at=None;unsafe=0;mx=Fraction(0);mxb=Fraction(0)
  for p in rates:
   j=threshold(n,p,least);risk=bino(n,p,j)
   if risk>alpha:unsafe+=1
   if risk>maxrisk:maxrisk=risk;at=p
   e=exact_threshold(n,lambda t:bino(n,p,t),alpha)
   v=bino(n,p,e);assert v<=alpha;mx=max(mx,v)
   e=exact_threshold(n,lambda t:bino(n,p,t),alpha/8)
   v=bino(n,p,e);assert v<=alpha/8;mxb=max(mxb,v)
  emit({'kind':'iid_grid','sample':n,'panels':len(rates),'heuristic_over_alpha':unsafe,'worst_heuristic_risk':float(maxrisk),'worst_at':float(at),'worst_exact_risk':float(mx),'worst_single_effort_bonferroni_eight':float(mxb)})

 # All discontinuity thresholds, not just a coarse grid. For fixed binary
 # outcomes the adverse upper tail grows with p between successive lower
 # bounds; evaluate at each bound from below. Exact finite populations use
 # the greatest integer B with B/N strictly below that floating threshold.
 for N in [1000,10000]:
  for n in ks:
   worst=Fraction(0);at=None
   for j in range(n+1):
    p=Fraction.from_float(least(n,j));B=(p.numerator*N-1)//p.denominator
    if B<0:continue
    risk=hype(N,B,n,j)
    if risk>worst:worst=risk;at=(B,j)
   emit({'kind':'finite_all_discontinuities','N':N,'sample':n,'worst_risk':float(worst),'at':at})
 def approx_tail(n,p,j):
  if p==0:return float(j==0)
  if p==1:return 1.
  return math.fsum(math.exp(math.lgamma(n+1)-math.lgamma(x+1)-math.lgamma(n-x+1)+x*math.log(p)+(n-x)*math.log1p(-p)) for x in range(j,n+1))
 for n in ks+[400,800]:
  candidates=sorted(((approx_tail(n,least(n,j),j),j) for j in range(n+1) if least(n,j)>0),reverse=True)[:3]
  # Independently calculate exact rational upper-tail evaluation at the
  # exact float boundary for highest approximate candidates. Since equality
  # is not rejection, this is a supremum from below, not an attained event.
  exact=[(bino(n,Fraction.from_float(least(n,j)),j),j) for _,j in candidates]
  risk,j=max(exact)
  emit({'kind':'iid_all_discontinuities','sample':n,'screened':sum(least(n,j)>0 for j in range(n+1)),'exact_top_candidates':len(exact),'worst_risk_supremum':float(risk),'at_lower':least(n,j),'at_successes':j})

if __name__=='__main__':main()
