import math,json
from fractions import Fraction
# Query recall outcomes {0,middle,1} with real top-k-compatible fractions.
# Independent query sampling, fixed declared single-effort policies.
def one(n,m,weights):
 d=sum(weights);p=Fraction(weights[1],d)*m+Fraction(weights[2],d);pf=float(p)
 powers=[[w**j for j in range(n+1)] for w in weights]
 cs=[math.comb(n,j) for j in range(n+1)]
 good=0;al=0
 for x in range(n+1):
  if not powers[0][x]:continue
  for y in range(n-x+1):
   z=n-x-y
   numer=cs[x]*math.comb(n-x,y)*powers[0][x]*powers[1][y]*powers[2][z]
   if not numer:continue
   al+=numer;r=(float(m)*y+z)/n
   ss=x*r*r+y*(float(m)-r)**2+z*(1-r)**2+r*r
   least=max(0,r*n/(n+1)-2*math.sqrt(ss/n/(n+1)))
   if least>pf:good+=numer
 assert al==d**n,(n,m,weights)
 return Fraction(good,al)
patterns=[(0,1,99),(1,0,99),(0,10,90),(1,9,90),(5,15,80),(20,30,50),(0,50,50),(45,45,10)]
for n in [20,50,100,200]:
 worst=Fraction(0);at=None;over=0;count=0
 for m in [Fraction(1,10),Fraction(1,2),Fraction(9,10)]:
  for w in patterns:
   v=one(n,m,w);count+=1
   if v>Fraction(1,20):over+=1
   if v>worst:worst=v;at=(float(m),w)
 print(json.dumps({'kind':'fractional_iid_exact','n':n,'panels':count,'above_05':over,'worst_risk':float(worst),'at':at},sort_keys=True))
