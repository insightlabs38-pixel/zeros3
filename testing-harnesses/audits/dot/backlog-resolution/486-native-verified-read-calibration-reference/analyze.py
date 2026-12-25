import re,statistics as st,collections,sys,math
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'family=(\S+) size=(\d+) samples=(\d+) encoded_mean=(\d+) mode=(\S+) arm=(\d+) rep=(\d+) n=(\d+) ns=(\S+) alloc=(\S+)',l):
  d[(m[1],int(m[2]),m[5],int(m[6]))].append((float(m[9]),float(m[10]),int(m[3]),int(m[4])))
med={k:tuple(st.median(a) for a in zip(*v)) for k,v in d.items()}
def fit(data):
 # Nonnegative intercept and slope, ordinary LS. Expose negative unconstrained estimate.
 n=len(data);x=sum(a for a,b in data)/n;y=sum(b for a,b in data)/n
 slope=sum((a-x)*(b-y) for a,b in data)/sum((a-x)**2 for a,b in data);inter=y-slope*x
 if slope<0:return y,0,(inter,slope)
 if inter<0:return 0,sum(a*b for a,b in data)/sum(a*a for a,b in data),(inter,slope)
 return inter,slope,(inter,slope)
def score(data,inter,slope):
 err=[abs(inter+slope*x-y)/max(1,y) for x,y in data]
 return (round(100*st.median(err),2),round(100*max(err),2))
for mode in ['memory','handles','open']:
 for arm in [0,1]:
  train=[(k[1],v[0]) for k,v in med.items() if k[2:]==(mode,arm) and k[0] in ('Go','CLDR')]
  hold=[(k[1],v[0]) for k,v in med.items() if k[2:]==(mode,arm) and k[0] in ('ELF','DEX')]
  if not train or not hold:continue
  inter,slope,un=fit(train)
  print(mode,arm,'n_train',len(train),'n_hold',len(hold),'fit_ns',round(inter,2),round(slope,4),'unconstrained',tuple(round(x,4) for x in un),'train_median_max_pct',score(train,inter,slope),'heldout_median_max_pct',score(hold,inter,slope))
  # Existing sparse / whole slopes only, fit intercept to warm observations for fair relative comparison.
  # This is not a comparison of the full historical cold or whole-object model.
  for label,prior in [('sparse_slope',[1.8,6.4][arm]),('whole_slope',[1.5,3.0][arm])]:
   i=max(0,st.median(y-prior*x for x,y in train))
   print(' ',label,'prior_ns_per_byte',prior,'warm_train_intercept',round(i,3),'heldout_median_max_pct',score(hold,i,prior))
  for k,v in med.items():
   if k[2:]==(mode,arm):print('  ',k[0],k[1], 'median_ns',round(v[0],2),'alloc',round(v[1],2),'samples',v[2],'encoded_mean',v[3])
# Fit nonnegative intercept, logical and stored bytes from the same 8
# training points, enumerate active variable subsets; evaluate unseen families.
def solve(A,b):
 a=[list(row)+[v] for row,v in zip(A,b)];n=len(a)
 for i in range(n):
  k=max(range(i,n),key=lambda j:abs(a[j][i]))
  if abs(a[k][i])<1e-10:return None
  a[i],a[k]=a[k],a[i];p=a[i][i];a[i]=[x/p for x in a[i]]
  for j in range(n):
   if j!=i:
    q=a[j][i];a[j]=[x-q*y for x,y in zip(a[j],a[i])]
 return [row[-1] for row in a]
for mode in ['memory','handles','open']:
 train=[([1,k[1]/1024,v[3]/1024],v[0]) for k,v in med.items() if k[2:]==(mode,1) and k[0] in ('Go','CLDR')]
 hold=[([1,k[1]/1024,v[3]/1024],v[0]) for k,v in med.items() if k[2:]==(mode,1) and k[0] in ('ELF','DEX')]
 if not train or not hold:continue
 best=None
 for mask in range(1,8):
  ix=[j for j in range(3) if mask>>j&1];A=[[sum(x[i]*x[j] for x,y in train) for j in ix]for i in ix];b=[sum(x[i]*y for x,y in train) for i in ix];sol=solve(A,b)
  if sol is None or min(sol)<-1e-7:continue
  c=[0.]*3
  for i,v in zip(ix,sol):c[i]=v
  sse=sum((sum(a*b for a,b in zip(x,c))-y)**2 for x,y in train)
  if best is None or sse<best[0]:best=sse,c
 c=best[1];err=[abs(sum(a*b for a,b in zip(x,c))-y)/y for x,y in hold]
 print('packed-aware',mode,'intercept_ns/logical_ns_per_B/stored_ns_per_B',round(c[0],3),round(c[1]/1024,5),round(c[2]/1024,5),'hold_median_max_pct',round(100*st.median(err),2),round(100*max(err),2))
