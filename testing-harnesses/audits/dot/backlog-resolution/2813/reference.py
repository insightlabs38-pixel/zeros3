from pathlib import Path
from collections import defaultdict
import sys,json,random,hashlib,time
src=Path(sys.argv[1]);raw=(src/'catalog.json').read_bytes()
refs=json.loads(raw)['refs']; refs={k:tuple(v) for k,v in refs.items() if isinstance(v,list)}
files={name:(src/name).read_bytes() for name,_,_ in refs.values()}
keys=list(refs)
numeric=sorted(keys,key=lambda k:tuple(map(int,k.split('.'))))
lexical=sorted(keys)
physical=sorted(keys,key=lambda k:refs[k])
random_1=random.Random(2813).sample(keys,1024)
random_all=keys[:];random.Random(91).shuffle(random_all)
band=[k for k in numeric if 30<=int(k.split('.')[0])<130 and int(k.split('.')[2])%3==0]
repeated=random.Random(8).choices(lexical,k=1024)
for label,order in [('numeric',numeric),('lexical',lexical),('physical',physical),('random1024',random_1),('random-all',random_all),('strided-band',band),('duplicates',repeated)]:
 expected=hashlib.sha256(b''.join(files[refs[k][0]][refs[k][1]:refs[k][1]+refs[k][2]] for k in order)).hexdigest()
 for batch in [64,256,512,1024,4096]:
  for gap in [0,256]:
   calls=read=peak=0;h=hashlib.sha256();at=time.perf_counter()
   for start in range(0,len(order),batch):
    group=order[start:start+batch]; plan=defaultdict(list)
    out=[None]*len(group)
    for i,k in enumerate(group):
     name,off,n=refs[k];plan[name].append((off,n,i))
    staged=0
    for name,req in plan.items():
     req.sort();i=0
     while i<len(req):
      begin,n,_=req[i];end=begin+n;j=i+1
      while j<len(req) and req[j][0]<=end+gap and req[j][0]+req[j][1]-begin<=65536:
       end=max(end,req[j][0]+req[j][1]);j+=1
      b=files[name][begin:end];calls+=1;read+=len(b);staged+=len(b)
      for off,n,ind in req[i:j]:out[ind]=memoryview(b)[off-begin:off-begin+n]
      i=j
    peak=max(peak,staged)
    for b in out:h.update(b)
   assert h.hexdigest()==expected
   print(label,len(order),batch,gap,calls,read,peak,round((time.perf_counter()-at)*1000,3),expected[:12],sep='\t')
