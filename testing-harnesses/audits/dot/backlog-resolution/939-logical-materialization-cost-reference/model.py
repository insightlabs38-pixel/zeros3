"""Independent native-record-cover query plan reference from 934's observed local pack geometry.
Predict exact full-record read bytes only for ordinary packed rows. Compare actual native receipt before trusting.
Subtile reassembly verified from exact canonical climate array, not a production endpoint.
"""
import re,bisect,pathlib,json,math,itertools,hashlib,statistics,numpy as np
p=pathlib.Path(__file__).resolve().parent;w=p.parent
s=(w/'netcdftile934-study/panel.txt').read_text()
assert (w/'netcdftile934-study/panel.exit').read_text().strip()=='0' and 'PASS' in s
geos={}
for m in re.finditer(r'geom934 file=(\d+) ext=(\[[^\]]+\]) morton=(true|false) index=(\d+) from=(\d+) end=(\d+) pack=(-?\d+) record=(\d+) stored=(\d+) codec=(\d+)',s):
 f,ex,mo,i,a,b,pack,off,stored,codec=m.groups();key=tuple(map(int,ex[1:-1].split())),mo=='true';geos.setdefault(key,[]).append(tuple(map(int,(i,a,b,pack,off,stored,codec))))
actual={}
for m in re.finditer(r'query934 file=\d+ ext=(\[[^\]]+\]) morton=(true|false) name=(\S+) bytes=(\d+) tiles=(\d+) logicalCalls=(\d+) stored=(\d+) calls=(\d+)',s):
 ex,mo,n,nb,t,c,b,reads=m.groups();actual[tuple(map(int,ex[1:-1].split())),mo=='true',n]=(int(b),int(reads),int(c))
assert len(geos)==4 and len(actual)==120
# Native current/subtile/DP measurements from independently executing 937.
run=(w/'netcdfplan937-study/panel.txt').read_text(); assert (w/'netcdfplan937-study/panel.exit').read_text().strip()=='0'
def ms(x):
 m=re.fullmatch(r'([0-9.]+)(ns|µs|ms|s)',x);return float(m[1])*{'ns':1e-6,'µs':.001,'ms':1,'s':1000}[m[2]]
measured={}
for m in re.finditer(r'query937 file=\d+ ext=(\[[^\]]+\]) morton=(true|false) policy=(\w+) name=(\S+) bytes=(\d+) tiles=(\d+) logicalCalls=(\d+) stored=(\d+) calls=(\d+) cpu=(\S+) wall=(\S+) alloc=(\d+)',run):
 ex,mo,pol,n,nb,t,c,b,reads,cpu,wall,alloc=m.groups();measured[tuple(map(int,ex[1:-1].split())),mo=='true',n,pol]=(int(b),int(reads),int(c),ms(cpu),int(alloc))
assert len(measured)==180
queries=json.loads((w/'netcdf932-study/expected.json').read_text());shape=(624,89,180);item=4
arr=np.fromfile(w/'netcdf932-canonical/ersstv5.nc.array',dtype=np.uint8).reshape(shape+(item,))
def morton(c):
 return sum(((x>>bit)&1)<<(bit*len(c)+j)for bit in range(16)for j,x in enumerate(c))
def flat(coord,shape):
 r=0
 for x,z in zip(coord,shape):r=r*z+x
 return r
def layout(tile_order,ext):
 grid=tuple((n+e-1)//e for n,e in zip(shape,ext));coords=list(itertools.product(*(range(x)for x in grid)))
 if tile_order:coords.sort(key=morton)
 table={};data=bytearray()
 for k in coords:
  origin=tuple(x*e for x,e in zip(k,ext));tile_shape=tuple(min(e,n-o)for e,n,o in zip(ext,shape,origin));slices=tuple(slice(o,o+n)for o,n in zip(origin,tile_shape))
  b=arr[slices].tobytes();table[k]=(len(data),len(b),origin,tile_shape);data.extend(b)
 assert len(data)==arr.nbytes
 return grid,table,data
def current_groups(spans,ends):
 out=[]
 for a,b in spans:
  if out and b-out[-1][0]<=4<<20 and (a==out[-1][1] or bisect.bisect_right(ends,out[-1][1]-1)==bisect.bisect_right(ends,a)):
   out[-1]=(out[-1][0],b)
  else:out.append((a,b))
 return out
def metrics(groups,rows,ends):
 cost=calls=0
 for a,b in groups:
  first,last=bisect.bisect_right(ends,a),bisect.bisect_right(ends,b-1)
  assert 0<=first<=last<len(rows)
  prev=None
  for i in range(first,last+1):
   _,_,_,pack,off,n,codec=rows[i];cost+=n
   if prev is None or pack!=prev[0] or off!=prev[1]:calls+=1
   prev=(pack,off+n)
 return cost,calls,len(groups),sum(b-a for a,b in groups)
allout=[]
for ext,mo in sorted(geos):
 rows=geos[ext,mo];assert all(i==j and b>a and (i==0 and a==0 or i>0 and a==rows[i-1][2])for j,(i,a,b,*_) in enumerate(rows))
 ends=[x[2]for x in rows];assert ends[-1]==arr.nbytes
 codecs=sorted({x[-1]for x in rows});grid,table,data=layout(mo,ext)
 print('layout',ext,mo,'records',len(rows),'codecs',codecs)
 for q in queries:
  start=tuple(q['start']);ex=tuple(q['extent']);hi=tuple(x+y for x,y in zip(start,ex));select=list(itertools.product(*(range(a//e,(h-1)//e+1)for a,h,e in zip(start,hi,ext))))
  tiles=sorted([table[x]for x in select]);whole=[(a,a+n)for a,n,_,_ in tiles];actualcost=actual[ext,mo,q['name']]
  current=current_groups(whole,ends);pred=metrics(current,rows,ends)
  spans=[]
  for off,n,origin,tshape in tiles:
   lo=tuple(max(a,b)for a,b in zip(start,origin));u=tuple(min(a,b+e)for a,b,e in zip(hi,origin,tshape))
   for ij in itertools.product(*(range(l,h)for l,h in zip(lo[:-1],u[:-1]))):
    c=ij+(lo[-1],);rel=tuple(v-o for v,o in zip(c,origin));dst=tuple(v-o for v,o in zip(c,start))
    a=off+flat(rel,tshape)*item;b=a+(u[-1]-lo[-1])*item
    spans.append((a,b,flat(dst,ex)*item))
  spans.sort();out=bytearray(q['bytes'])
  for a,b,dest in spans:out[dest:dest+b-a]=data[a:b]
  assert hashlib.sha256(out).hexdigest()==q['sha256']
  # Collapse same-record and adjacent intervals first. Subsequent DP uses additive stored-byte and
  # run-count price approximations, with an explicit 4MiB group memory bound, never changing selected data.
  direct=current_groups([(a,b)for a,b,_ in spans],ends)
  result={'layout':list(ext),'morton':mo,'query':q['name'],'actual':actualcost,'whole_model':pred,'subtile_cover_model':metrics(direct,rows,ends)}
  # A smallest-boundary additive recurrence only for this local measured geometry. Use per-record stored prefix,
  # physical run breaks and the exact record extent of each candidate group.
  ps=[0];pc=[0]
  for i,r in enumerate(rows):
   ps.append(ps[-1]+r[5]);pc.append(pc[-1]+(1 if i==0 or r[3]!=rows[i-1][3] or r[4]!=rows[i-1][4]+rows[i-1][5] else 0))
  def rangeprice(a,b,pen):
   fi,la=bisect.bisect_right(ends,a),bisect.bisect_right(ends,b-1)
   calls=1+(pc[la+1]-pc[fi+1]);return ps[la+1]-ps[fi]+pen*calls
  for penalty in (16384,):
   for alpha in (0,.25,.5,1,2):
    n=len(direct);dp=[0]+[float('inf')]*n;prev=[-1]*(n+1)
    for j in range(1,n+1):
     for i in range(j-1,-1,-1):
      if direct[j-1][1]-direct[i][0]>4<<20:break
      score=dp[i]+rangeprice(direct[i][0],direct[j-1][1],penalty)+alpha*(direct[j-1][1]-direct[i][0])
      if score<dp[j]:dp[j]=score;prev[j]=i
    groups=[];j=n
    while j>0:
     i=prev[j];assert 0<=i<j;groups.append((direct[i][0],direct[j-1][1]));j=i
    groups.reverse();result['dp'+str(penalty)+'alpha'+str(alpha)]=metrics(groups,rows,ends)
  if mo:result['native']={pol:measured[ext,mo,q['name'],pol] for pol in ('whole','subtile','dp16k')}
  allout.append(result)
  print(ext,mo,q['name'],'actual',actualcost,'model',pred,'subtile',result['subtile_cover_model'],'dp16k',result['dp16384alpha0'])
(p/'metrics.json').write_text(json.dumps(allout,indent=2)+'\n')
assert len(allout)==120

for ext,mo in sorted(geos):
 rr=[r for r in allout if r['layout']==list(ext) and r['morton']==mo]
 print('layout',ext,mo)
 for alpha in (0,.25,.5,1,2):
  key='dp16384alpha'+str(alpha)
  print('alpha',alpha,'median vs whole',*[round(statistics.median(x[key][i]/max(x['whole_model'][i],1)for x in rr),3)for i in range(4)],'max logical',round(max(x[key][3]/max(x['whole_model'][3],1)for x in rr),3))
 if mo:
  for policy,key in [('whole','whole_model'),('subtile','subtile_cover_model'),('dp16k','dp16384alpha0')]:
   exact=sum(x['native'][policy][:3]==x[key][:3] for x in rr)
   print('native',policy,'physical exact',exact,'/',len(rr),'median native CPU ratio whole',round(statistics.median(x['native'][policy][3]/max(x['native']['whole'][3],1e-9)for x in rr),3),'logical ratio',round(statistics.median(x[key][3]/max(x['whole_model'][3],1)for x in rr),3))
