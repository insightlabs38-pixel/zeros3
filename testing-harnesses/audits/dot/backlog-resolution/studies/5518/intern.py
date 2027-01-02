import pathlib,json,struct,hashlib,gzip,collections,bisect,io
P=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(__file__).parent/'out'
p=P/'5517/holdout.py';ns={'__file__':str(p)};exec(p.read_text().split('\nresults=[]')[0],ns)
N=ns['N'];vu=ns['vu'];get=ns['get'];zz=ns['zz'];iz=ns['iz'];hu=ns['hu'];gz=ns['gz'];adraw=ns['adraw'];addecode=ns['addecode'];digest=ns['digest'];fixtures=ns['fixtures'];root=ns['root']
def history(sp):
 r=bytearray(vu(len(sp)));end=0
 for a,b in sp:r+=vu(a-end)+vu(b-a);end=b
 return r
def unhist(b,i):
 n,i=get(b,i);assert n>0;out=[];end=0
 for k in range(n):
  dt,i=get(b,i);l,i=get(b,i);a=end+dt;end=a+l;assert 0<=a<end<=N and (k==0 or dt>0);out.append((a,end))
 return tuple(out),i
def idsraw(block,ident):
 r=bytearray(vu(len(block)));prev=0
 for v,ls in block.items():
  r+=vu(v-prev)+vu(len(ls));prev=v;near=0;hid=0
  for w,sp in ls:
   i=ident[sp];r+=vu(w-near)+vu(zz(i-hid));near=w;hid=i
 return bytes(r)
def idsdecode(b,i=0):
 n,i=get(b,i);assert 0<n<=128;r={};p=0
 for _ in range(n):
  x,i=get(b,i);p+=x;assert p not in r;c,i=get(b,i);ls=[];near=hid=0
  for _ in range(c):
   z,i=get(b,i);near+=z;z,i=get(b,i);hid+=iz(z);assert hid>=0;ls.append((near,hid))
  r[p]=ls
 assert i==len(b);return r
def localraw(block):
 h=sorted({sp for ls in block.values()for _,sp in ls});ident={sp:i for i,sp in enumerate(h)}
 r=bytearray(vu(len(h)))
 for sp in h:r+=history(sp)
 return bytes(r)+idsraw(block,ident)
def localdecode(b):
 n,i=get(b,0);h=[]
 for _ in range(n):sp,i=unhist(b,i);h.append(sp)
 assert h==sorted(set(h));ids=idsdecode(b,i);return {v:[(w,h[j])for w,j in ls]for v,ls in ids.items()}
def dictrows(h,width):
 rows=[]
 for at in range(0,len(h),width):
  v=bytearray(vu(len(h[at:at+width])))
  for sp in h[at:at+width]:v+=history(sp)
  rows.append((2,at,min(at+width,len(h))-1,bytes(v)))
 return rows
def dictdecode(b):
 n,i=get(b,0);r=[]
 for _ in range(n):sp,i=unhist(b,i);r.append(sp)
 assert i==len(b);return r
fmt='<B3xIIQQI32s';W=struct.calcsize(fmt);assert W==64
def packrows(meta,variant,rows):
 h=struct.pack('<4sIII',b'ZHI1',variant,len(meta),len(rows))+hu(meta)+meta;off=len(h)+W*len(rows)+32;table=bytearray();payload=[]
 for k,a,b,v in rows:
  c=gz(v);table+=struct.pack(fmt,k,a,b,off,len(v),len(c),hu(c));off+=len(c);payload.append(c)
 blob=h+table+hu(table)+b''.join(payload);assert len(blob)==off;return blob
def readrows(meta,variant,blob):
 magic,tag,ml,n=struct.unpack_from('<4sIII',blob);assert (magic,tag,ml)==(b'ZHI1',variant,len(meta))and hu(meta)==blob[16:48]and blob[48:48+ml]==meta
 p=48+ml;tb=blob[p:p+W*n];off=p+W*n+32;assert hu(tb)==blob[off-32:off];last={};rows=[]
 for i in range(n):
  k,a,b,o,raw,sz,h=struct.unpack_from(fmt,tb,i*W);assert k in (0,1,2)and 0<=a<=b and a>last.get(k,-1)and o==off and 0<sz<=len(blob)-off and raw<=16<<20
  c=blob[o:o+sz];assert hu(c)==h
  with gzip.GzipFile(fileobj=io.BytesIO(c))as z:v=z.read(raw+1)
  assert len(v)==raw;rows.append((k,a,b,v,sz));last[k]=b;off+=sz
 assert off==len(blob);return rows
results=[]
previous=json.loads((P/'5517/out/holdout.json').read_text())
for file,(expected,n,V)in fixtures.items():
 data=(root/file).read_bytes();assert hu(data).hex()==expected
 ev=sorted((t,u,v)for u,v,t in (tuple(map(int,l.split()))for l in gzip.decompress(data).splitlines()if l.strip()and not l.startswith(b'#')))
 assert len(ev)==n;start=ev[0][0];span=ev[-1][0]-start+1;cuts=[start+(span*(i+1)+N-1)//N for i in range(N)]
 for days in (7,30):
  pairs=collections.defaultdict(list)
  for t,u,v in ev:
   lo=bisect.bisect_right(cuts,t);hi=bisect.bisect_right(cuts,t+days*86400)
   if lo>=hi:continue
   ls=pairs[u,v]
   if ls and lo<=ls[-1][1]:ls[-1]=(ls[-1][0],max(hi,ls[-1][1]))
   else:ls.append((lo,hi))
  prior=next(x for x in previous if x['dataset']==file and x['window_days']==days)
  assert len(pairs)==prior['edge_histories'] and sum(len(x)for x in pairs.values())==prior['intervals']
  vertices=sorted({u for a,b in pairs for u in(a,b)});where={u:i//128 for i,u in enumerate(vertices)}
  ds=[{u:[]for u in vertices},{u:[]for u in vertices}];events=[[]for _ in range(N+1)]
  for (u,v),sp in pairs.items():
   sp=tuple(sp);ds[0][u].append((v,sp));ds[1][v].append((u,sp))
   for a,b in sp:events[a].append(((u,v),1));events[b].append(((u,v),-1))
  for d in range(2):
   for q in ds[d].values():q.sort()
  active=set();manifest=[]
  for i in range(N):
   for p,k in events[i]:
    if k>0:active.add(p)
    else:active.remove(p)
   manifest.append({'cut':cuts[i],'count':len(active),'graph_sha':digest(active)})
  meta=json.dumps({'source':expected,'window_days':days,'cuts':manifest},sort_keys=True,separators=(',',':')).encode()
  groups=[]
  for d in range(2):groups.append([{u:ds[d][u]for u in vertices[q:q+128]}for q in range(0,len(vertices),128)])
  queries=[]
  for d in range(2):
   for t in (3,15,42,70,102,117):
    count={u:sum(any(a<=t<b for a,b in sp)for _,sp in ls)for u,ls in ds[d].items()}
    hubs=sorted(vertices,key=lambda u:(-count[u],u))[:8];sample=vertices[17::max(1,len(vertices)//40)]
    for u in set(hubs+sample):queries.append((d,t,u,[v for v,sp in ds[d][u]if any(a<=t<b for a,b in sp)]))
  freq=collections.Counter(tuple(sp)for sp in pairs.values())
  baseline=None
  for mode,order,width in [('raw','none',0),('local','lex',0)]+[('global',o,w)for o in ('lex','frequency')for w in(32,128,512)]:
   rows=[];h=[];ident={}
   if mode=='global':
    h=sorted(freq,key=(lambda sp:sp)if order=='lex'else(lambda sp:(-freq[sp],sp)));ident={sp:i for i,sp in enumerate(h)}
   for d in range(2):
    for block in groups[d]:
     v=adraw(block)if mode=='raw'else localraw(block)if mode=='local'else idsraw(block,ident)
     rows.append((d,min(block),max(block),v))
   if mode=='global':rows+=dictrows(h,width)
   variant=0 if mode=='raw'else 1 if mode=='local'else 10+width+(1000 if order=='frequency'else 0)
   blob=packrows(meta,variant,rows);actual=readrows(meta,variant,blob);dblocks=[[],[]];dct=[];dcost=[]
   for k,a,b,v,sz in actual:
    if k==2:
     assert a==len(dct);r=dictdecode(v);assert len(r)==b-a+1;dct+=r;dcost.append(sz)
    else:dblocks[k].append((v,sz))
   if mode=='global':assert dct==h
   decs=[[],[]]
   for d in range(2):
    for (data2,sz),want in zip(dblocks[d],groups[d]):
     if mode=='raw':r={u:[(v,tuple(sp))for v,sp in ls]for u,ls in addecode(data2).items()}
     elif mode=='local':r=localdecode(data2)
     else:r={u:[(v,dct[i])for v,i in ls]for u,ls in idsdecode(data2).items()}
     assert r==want
     decs[d].append(r)
   read=[0,0];pages=0
   for d,t,u,want in queries:
    b=where[u];r=decs[d][b];actualNeighbors=[v for v,sp in r[u]if any(a<=t<b for a,b in sp)];assert actualNeighbors==want
    read[d]+=dblocks[d][b][1]
    if mode=='global':
     ids=idsdecode(dblocks[d][b][0])[u];need={i//width for _,i in ids};read[d]+=sum(dcost[i]for i in need);pages+=len(need)
   rec={'dataset':file,'window_days':days,'mode':mode,'order':order,'width':width,'distinct_histories':len(freq),'edges':len(pairs),'bytes':len(blob),'held_bytes':sum(read),'held_queries':len(queries),'extra_dictionary_members':pages,'sha256':hu(blob).hex()}
   if mode=='raw':baseline=rec;assert baseline
   rec['size_ratio']=rec['bytes']/baseline['bytes'];rec['read_ratio']=rec['held_bytes']/baseline['held_bytes'];results.append(rec);print(rec,flush=True)
(out/'intern.json').write_text(json.dumps(results,indent=2)+'\n')
