import pathlib,hashlib,json,heapq,random,bisect,collections,statistics
P=pathlib.Path(__file__).resolve().parents[2];ns={'__file__':str(P/'studies/5389/study.py')}
exec((P/'studies/5389/study.py').read_text().split('result=[]\nfor order')[0],ns)
data=ns['data'];oracle_cut=ns['cut'];results=[];B=128
class Access:
 def __init__(self):self.visits=[]
 def touch(self,r,i):self.visits.append((r,i//B))
 def costs(self):
  unique=len(set(self.visits));out={'touches':len(self.visits),'distinct':unique}
  for cap in (8,32,128):
   cache=collections.OrderedDict();miss=0
   for key in self.visits:
    if key in cache:cache.move_to_end(key)
    else:
     miss+=1;cache[key]=None
     if len(cache)>cap:cache.popitem(last=False)
   out['miss'+str(cap)]=miss
  return out
def search(a,r,key,lo,hi,upper,access):
 while lo<hi:
  m=(lo+hi)//2;access.touch(r,m)
  if a[m]<key or upper and a[m]==key:lo=m+1
  else:hi=m
 return lo
def fenced(a,fences,r,key,lo,hi,upper,access):
 # Use complete first keys as exact conservative page separators; unique total keys.
 page=(bisect.bisect_right(fences,key) if upper else bisect.bisect_left(fences,key))-1
 if page<0:pos=0
 else:
  x=page*B;y=min(len(a),x+B)
  pos=search(a,r,key,x,y,upper,access)
 return min(hi,max(lo,pos))
def cut(runs,fences,rank,access,mode):
 if rank==0:return [0]*len(runs)
 if rank==sum(map(len,runs)):return list(map(len,runs))
 lo=[0]*len(runs);hi=list(map(len,runs))
 def find(i,key,l,h,u):
  return fenced(runs[i],fences[i],i,key,l,h,u,access) if mode else search(runs[i],i,key,l,h,u,access)
 while True:
  j=max(range(len(runs)),key=lambda i:hi[i]-lo[i]);assert hi[j]>lo[j]
  k=(lo[j]+hi[j])//2;access.touch(j,k);pivot=runs[j][k]
  lb=[find(i,pivot,lo[i],hi[i],False) for i in range(len(runs))]
  n=sum(lb)
  if n==rank:return lb
  if n>rank:hi=lb
  else:lo=[find(i,pivot,lb[i],hi[i],True) for i in range(len(runs))]
for order in (0,4,5):
 fields=[order]+[i for i in range(7) if i!=order]
 keys=[tuple(r[i] for i in fields)+(j,) for j,r in enumerate(data)]
 for layout in ('shuffle','clustered','reverse','round-robin'):
  inp=list(keys)
  if layout=='shuffle':random.Random(472).shuffle(inp)
  elif layout=='clustered':inp.sort(key=lambda x:(x[0],x[-1]%23))
  elif layout=='reverse':inp.sort(reverse=True)
  for nr in (4,16,64):
   runs=[sorted(inp[i::nr] if layout=='round-robin' else inp[i*len(inp)//nr:(i+1)*len(inp)//nr]) for i in range(nr)]
   fences=[r[::B] for r in runs]
   directory=sum(len(json.dumps(k,separators=(',',':'),ensure_ascii=False).encode())+16 for f in fences for k in f)
   for stripes in (2,8,32):
    a=Access();b=Access()
    for i in range(1,stripes):
     rank=i*len(inp)//stripes
     x=cut(runs,fences,rank,a,0);y=cut(runs,fences,rank,b,1);assert x==y==oracle_cut(runs,rank)[0]
    results.append(dict(order=order,layout=layout,runs=nr,stripes=stripes,directory_bytes=directory,pages=sum(map(len,fences)),direct=a.costs(),fence=b.costs()))
out=dict(source_sha256=hashlib.sha256((P/'fixtures/pypi4979/events.jsonl.gz').read_bytes()).hexdigest(),arms=len(results),results=results)
(P/'studies/5391/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('exact arms',len(results),'max directory',max(x['directory_bytes'] for x in results))
for key in ('touches','distinct','miss8','miss32','miss128'):
 a=[x['fence'][key]/x['direct'][key] for x in results if x['direct'][key]];print(key,round(min(a),3),round(statistics.median(a),3),round(max(a),3))
