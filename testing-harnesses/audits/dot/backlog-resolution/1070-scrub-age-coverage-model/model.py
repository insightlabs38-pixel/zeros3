import gzip,json,sys,collections,math
rows=[json.loads(l) for l in gzip.open(sys.argv[1],'rt')]
epochs=[r for r in rows if r['step']=='maintenance'];assert len(epochs)==24
livepan=[];known={}
for r in epochs:
 p={}
 for name,logical,allocated,mtime,ino in r['files']:
  if not name.endswith('.pack'):continue
  identity=name.rsplit('/',1)[-1];assert logical>0 and allocated>=logical
  if identity in known:assert known[identity]==logical
  known[identity]=logical;p[identity]=logical
 livepan.append(p)
def quant(rows,q):
 a=sorted(rows);total=sum(n for age,n in a);target=q*total
 for age,n in a:
  target-=n
  if target<=0:return age
 return 0
def run(frac,mode,limit):
 # Simulation only; age is epochs since birth/last modeled full verification.
 last={};birth={};credit=0;cursor='';ever=set();retired_overdue=0;hist=[];totalbytes=0;proofs=0
 maxpack=max(known.values())
 for k,p in enumerate(livepan):
  for id in list(last):
   if id not in p:
    if k-last[id]>limit:retired_overdue+=1
    last.pop(id);birth.pop(id)
  for id in p:
   if id not in last:last[id]=k;birth[id]=k
  assert set(last)==set(p)
  nominal=int(sum(p.values())*frac);available=nominal+credit
  order=list(p)
  if mode=='name-cursor':order.sort(key=lambda id:(id<=cursor,id))
  elif mode=='age-fifo':order.sort(key=lambda id:(last[id],birth[id],id))
  elif mode=='age-small-ties':order.sort(key=lambda id:(last[id],p[id],birth[id],id))
  elif mode=='size-weighted-age':order.sort(key=lambda id:(-(k-last[id])*p[id],last[id],id))
  else:raise ValueError(mode)
  spent=0;selected=[]
  for id in order:
   if p[id]<=available-spent:
    spent+=p[id];selected.append(id);last[id]=k;ever.add(id)
    if mode=='name-cursor':cursor=id
   elif mode=='age-fifo':break # strict oldest cannot be starved by younger pack fitting
  credit=min(maxpack,available-spent)
  assert spent<=available and len(selected)==len(set(selected))
  totalbytes+=spent;proofs+=len(selected)
  ages=[(k-last[id],p[id]) for id in p]
  hist.append(dict(epoch=k,live=len(p),bytes=sum(p.values()),nominal=nominal,spent=spent,credit=credit,verified=len(selected),max_age=max((a for a,n in ages),default=0),p95_byte_age=quant(ages,.95),overdue_bytes=sum(n for a,n in ages if a>limit),age_byte_epochs=sum(a*n for a,n in ages)))
 return dict(frac=frac,mode=mode,limit=limit,read_bytes=totalbytes,proofs=proofs,ever=len(ever),retired_overdue=retired_overdue,max_age=max(x['max_age'] for x in hist),p95_max=max(x['p95_byte_age'] for x in hist),overdue_byte_epochs=sum(x['overdue_bytes'] for x in hist),age_byte_epochs=sum(x['age_byte_epochs'] for x in hist),history=hist)
results=[run(f,m,l) for f in (.1,.25,.5,1.) for m in ('name-cursor','age-fifo','age-small-ties','size-weighted-age') for l in (4,8)]
print(json.dumps(dict(epochs=len(epochs),unique_packs=len(known),physical_lengths_min=min(known.values()),physical_lengths_max=max(known.values()),results=results),indent=2))
