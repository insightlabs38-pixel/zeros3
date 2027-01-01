import pathlib,hashlib,json,heapq,random,bisect,collections,statistics
P=pathlib.Path(__file__).resolve().parents[2];ns={'__file__':str(P/'studies/5389/study.py')};exec((P/'studies/5389/study.py').read_text().split('result=[]\nfor order')[0],ns)
data=ns['data'];oracle_cut=ns['cut'];B=128
z={'__file__':str(P/'studies/5391/study.py')};s=(P/'studies/5391/study.py').read_text();exec(s.split('for order in (0,4,5):')[0],z);Access=z['Access'];search=z['search']
def encode(t):
 out=bytearray()
 for v in t:
  if isinstance(v,str):out+=b'\x05'+v.encode().replace(b'\0',b'\0\xff')+b'\0'
  else:
   assert v>=0;n=(v.bit_length()+7)//8;out+=bytes([0x20+n])+v.to_bytes(n,'big')
 return bytes(out)
def sep(a,b):
 n=0
 while n<min(len(a),len(b)) and a[n]==b[n]:n+=1
 assert a<b and n<len(b);x=b[:n+1];assert a<x<=b;return x
def fence_find(a,f,r,key,l,h,upper,access):
 if l==h:return l
 if key<a[0] or key==a[0] and not upper:return l
 if key>a[-1] or key==a[-1] and upper:return h
 i=bisect.bisect_right(f,key)-1
 if i<0:return l
 x=i*B;y=min(len(a),x+B)
 if not upper and f[i]==key:return min(h,max(l,x))
 if h<=x or l>=y:return h if h<=x else l
 return search(a,r,key,max(l,x),min(h,y),upper,access)
def select(runs,fences,rank,access):
 if rank==0:return [0]*len(runs)
 if rank==sum(map(len,runs)):return list(map(len,runs))
 lo=[0]*len(runs);hi=list(map(len,runs))
 while True:
  j=max(range(len(runs)),key=lambda i:hi[i]-lo[i]);assert hi[j]>lo[j]
  k=(lo[j]+hi[j])//2;access.touch(j,k);pivot=runs[j][k]
  lb=[k if i==j else fence_find(runs[i],fences[i],i,pivot,lo[i],hi[i],False,access) for i in range(len(runs))]
  n=sum(lb)
  if n==rank:return lb
  if n>rank:hi=lb
  else:lo=[k+1 if i==j else fence_find(runs[i],fences[i],i,pivot,lb[i],hi[i],True,access) for i in range(len(runs))]
results=[]
for order in (0,4,5):
 fields=[order]+[i for i in range(7) if i!=order]
 keys=[tuple(r[i] for i in fields)+(j,) for j,r in enumerate(data)]
 assert sorted(keys,key=encode)==sorted(keys)
 for layout in ('shuffle','clustered','reverse','round-robin'):
  inp=list(keys)
  if layout=='shuffle':random.Random(472).shuffle(inp)
  elif layout=='clustered':inp.sort(key=lambda x:(x[0],x[-1]%23))
  elif layout=='reverse':inp.sort(reverse=True)
  for nr in (4,16,64):
   rows=[sorted(inp[i::nr] if layout=='round-robin' else inp[i*len(inp)//nr:(i+1)*len(inp)//nr]) for i in range(nr)]
   runs=[[encode(k) for k in r] for r in rows]
   assert all(a==sorted(a) for a in runs)
   full=[r[::B] for r in runs];short=[[r[0]]+[sep(r[i-1],r[i]) for i in range(B,len(r),B)] for r in runs]
   fbytes=sum(len(k)+16 for f in full for k in f)+sum(len(r[-1])+16 for r in runs);sbytes=sum(len(k)+16 for f in short for k in f)+sum(len(r[-1])+16 for r in runs)
   for stripes in (2,8,32):
    a,b=Access(),Access()
    for i in range(1,stripes):
     rank=i*len(inp)//stripes
     x=select(runs,full,rank,a);y=select(runs,short,rank,b);assert x==y==oracle_cut(rows,rank)[0]
    results.append(dict(order=order,layout=layout,runs=nr,stripes=stripes,full_directory=fbytes,short_directory=sbytes,full=a.costs(),short=b.costs()))
out=dict(source_sha256=hashlib.sha256((P/'fixtures/pypi4979/events.jsonl.gz').read_bytes()).hexdigest(),arms=len(results),results=results)
(P/'studies/5393/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('exact arms',len(results),'directory ratio');q=[x['short_directory']/x['full_directory'] for x in results];print(round(min(q),3),round(statistics.median(q),3),round(max(q),3))
for key in ('touches','distinct','miss8','miss32','miss128'):
 a=[x['short'][key]/x['full'][key] for x in results if x['full'][key]];print(key,round(min(a),3),round(statistics.median(a),3),round(max(a),3))
