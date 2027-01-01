import pathlib,hashlib,json,heapq,random,statistics
P=pathlib.Path(__file__).resolve().parents[2]
s=(P/'studies/5389/study.py').read_text();ns={'__file__':str(P/'studies/5389/study.py')};exec(s.split('result=[]\nfor order')[0],ns)
data=ns['data'];cut=ns['cut'];digest=ns['digest'];results=[]
def visits(cuts,runs):
 return sum((b+127)//128-a//128 for x,y in zip(cuts,cuts[1:]) for a,b in zip(x,y) if a<b)
for order in (0,4,5):
 allkeys=[order]+[i for i in range(7) if i!=order]
 keys=[tuple(r[i] for i in allkeys)+(i,) for i,r in enumerate(data)]
 for layout in ('shuffle','clustered','reverse','round-robin'):
  inp=list(keys)
  if layout=='shuffle':random.Random(472).shuffle(inp)
  elif layout=='clustered':inp.sort(key=lambda x:(x[0],x[-1]%23))
  elif layout=='reverse':inp.sort(reverse=True)
  for nr in (4,16,64):
   runs=[sorted(inp[i::nr] if layout=='round-robin' else inp[i*len(inp)//nr:(i+1)*len(inp)//nr]) for i in range(nr)]
   base=list(heapq.merge(*runs));n=len(base);world=sum((len(r)+127)//128 for r in runs)
   for requested in (8,32):
    uniform=[cut(runs,i*n//requested)[0] for i in range(requested+1)]
    # A conservative cap of 15% worst-case extra block visits from boundary overlap.
    capped=max(1,min(requested,1+int(.15*world)//nr))
    capcuts=[cut(runs,i*n//capped)[0] for i in range(capped+1)]
    adaptive=[uniform[0]];ranks=[0];pivots=0
    for i in range(1,requested):
     center=i*n//requested;span=max(1,n//requested//20)
     best=None
     for off in (-span,-span//2,0,span//2,span):
      rank=center+off
      if rank<=ranks[-1] or rank>=n:continue
      x,p=cut(runs,rank);pivots+=p
      # Interior boundaries split physical source blocks only if both sides of
      # their local cut have rows; rank distance is a secondary tie-break.
      score=sum(0<a<len(r) and a%128!=0 for a,r in zip(x,runs))
      k=(score,abs(off),rank)
      if best is None or k<best[0]:best=(k,x)
     ranks.append(best[0][2]);adaptive.append(best[1])
    ranks.append(n);adaptive.append(uniform[-1])
    for label,cs in [('uniform',uniform),('capped',capcuts),('fence',adaptive)]:
     out=[];sz=[]
     for x,y in zip(cs,cs[1:]):
      z=list(heapq.merge(*(r[a:b] for r,a,b in zip(runs,x,y))));out+=z;sz.append(len(z))
     assert out==base
     results.append(dict(order=order,layout=layout,runs=nr,requested=requested,policy=label,stripes=len(sz),max_rows=max(sz),min_rows=min(sz),mean_rows=n/len(sz),source_blocks=world,visits=visits(cs,runs),extra_pivots=pivots if label=='fence' else 0,sha256=digest([data[k[-1]] for k in out])))
out=dict(source_sha256=hashlib.sha256((P/'fixtures/pypi4979/events.jsonl.gz').read_bytes()).hexdigest(),arms=len(results),results=results)
(P/'studies/5390/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('arms',len(results))
for label in ['uniform','capped','fence']:
 q=[v for v in results if v['policy']==label];print(label,'block amplification max',max(v['visits']/v['source_blocks'] for v in q),'median',statistics.median(v['visits']/v['source_blocks'] for v in q),'max imbalance',max(v['max_rows']/v['mean_rows'] for v in q))
