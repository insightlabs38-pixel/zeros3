import pathlib,json,numpy as np,hashlib
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5348/time.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split("p=root/'calendar-controls.nc'",1)[0],str(p),'exec'),ns)
a=json.load(open(base/'5348/out/time-oracle.json'));out=[]
rng=np.random.default_rng(5358)
for r in a:
 values=r['values'];N=len(values)
 if not N or any('model'not in v for v in values):
  out.append({'file':r['file'],'var':r['var'],'n':N,'status':'unsupported-or-partial'});continue
 labels=[tuple(v['model'])for v in values]
 dtype=np.dtype(r['dtype']).newbyteorder('>');raw=np.frombuffer(bytes.fromhex(''.join(v['raw_bits']for v in values)),dtype=dtype)
 # Verify numeric monotonicity exactly; date conversion monotone within one supported calendar.
 asc=all(raw[i]<=raw[i+1] and labels[i]<=labels[i+1] for i in range(N-1))
 desc=all(raw[i]>=raw[i+1] and labels[i]>=labels[i+1] for i in range(N-1))
 if not asc and not desc:
  out.append({'file':r['file'],'var':r['var'],'n':N,'status':'nonmonotonic-full-scan'});continue
 direction=1 if asc else -1
 read=0;queries=[];order=list(range(N))if asc else list(range(N-1,-1,-1))
 def labelAt(i):
  global read
  read+=1;j=order[i]
  got=tuple(ns['convert'](float(raw[j]),r['units'],r['calendar']))
  assert got==labels[j]
  return got
 def bound(key,right):
  lo,hi=0,N
  while lo<hi:
   m=(lo+hi)//2;x=labelAt(m)
   if x<key or right and x==key:lo=m+1
   else:hi=m
  return lo
 for q in range(100):
  if q%4==0:v=labels[int(rng.integers(N))];low=high=v
  elif q%4==1:low,high=min(labels),max(labels)
  else:
   A,B=labels[int(rng.integers(N))],labels[int(rng.integers(N))];low,high=min(A,B),max(A,B)
  l,h=bound(low,False),bound(high,True);got=sorted(order[l:h]);want=[i for i,v in enumerate(labels)if low<=v<=high];assert got==want
  queries.append({'lo':list(low),'hi':list(high),'rows':len(want),'first':min(got)if got else None,'end':max(got)+1 if got else None})
 out.append({'file':r['file'],'var':r['var'],'n':N,'status':'verified-monotonic','direction':direction,'validation_reads':N,'query_probes':read,'full_scan_probes':N*100,'raw_sha256':hashlib.sha256(raw.tobytes()).hexdigest(),'query_cases':queries})
 print(r['file'],r['var'],N,direction,read,N*100,flush=True)
(base/'5358/out/seek.json').write_text(json.dumps(out,separators=(',',':'))+'\n')
