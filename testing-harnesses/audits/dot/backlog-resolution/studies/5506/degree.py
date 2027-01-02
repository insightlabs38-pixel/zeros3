import pathlib,struct,hashlib,gzip,collections,bisect,tarfile,json,io
P=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(__file__).parent/'out';out.mkdir(exist_ok=True)
source=json.loads((P/'5486/out/interval.json').read_text());meta=json.dumps(source['revision_manifest'],sort_keys=True,separators=(',',':')).encode()
archive=pathlib.Path('/tmp/zs-caida5484/as-caida.tar.gz')
assert hashlib.sha256(archive.read_bytes()).hexdigest()==source['source_sha256']
T=122
def hu(b):return hashlib.sha256(b).digest()
def vu(x):
 assert x>=0
 r=bytearray()
 while x>=128:r.append(128+(x&127));x>>=7
 r.append(x);return r
def du(b,i):
 x=0
 for sh in range(0,64,7):
  if i>=len(b):raise ValueError('short varint')
  v=b[i];i+=1;x|=(v&127)<<sh
  if v<128:return x,i
 raise ValueError('varint')
def zz(x):return x*2 if x>=0 else -x*2-1
def iz(x):return (x>>1)^-(x&1)
def table(blob,magic,d,width):
 if len(blob)<80:raise ValueError('header')
 m,di,nm,n=struct.unpack_from('<4sIII',blob)
 if m!=magic or di!=d or nm!=len(meta) or n>4096 or blob[48:48+nm]!=meta or hu(meta)!=blob[16:48]:raise ValueError('manifest')
 p=48+nm;tb=blob[p:p+width*n];off=p+width*n+32
 if len(tb)!=width*n or hu(tb)!=blob[off-32:off]:raise ValueError('directory')
 rows=[];last=-1
 for i in range(n):
  q=i*width
  if width==60:a,b,o,raw,sz=struct.unpack_from('<IIQQI',tb,q);lo,hi=0,T
  else:a,b,lo,hi,o,raw,sz=struct.unpack_from('<IIHHQQI',tb,q)
  if a>b or not 0<=lo<hi<=T or o!=off or not 0<sz<=len(blob)-off or raw>16<<20 or (width==60 and a<=last):raise ValueError('geometry')
  rows.append((a,b,lo,hi,o,raw,sz,tb[q+width-32:q+width]));off+=sz;last=b
 if off!=len(blob):raise ValueError('tail')
 return rows,p+width*n+32
def payload(blob,row):
 a,b,lo,hi,o,r,n,h=row;c=blob[o:o+n]
 if hu(c)!=h:raise ValueError('member checksum')
 with gzip.GzipFile(fileobj=io.BytesIO(c))as f:v=f.read(r+1)
 if len(v)!=r:raise ValueError('member length')
 return v
def adjacency(v):
 n,i=du(v,0);ret={};prior=0;assert 0<n<=128
 for _ in range(n):
  a,i=du(v,i);prior+=a;assert prior not in ret;cnt,i=du(v,i);near=0;ls=[]
  for _ in range(cnt):
   b,i=du(v,i);near+=b;l=v[i]-1;i+=1;nn,i=du(v,i);sp=[];end=0
   for _ in range(nn):
    dt,i=du(v,i);ln,i=du(v,i);start=end+dt;end=start+ln;assert ln>0 and end<=T;sp.append((start,end))
   assert sp and l in (-1,0,1,2);ls.append((near,l,sp))
  ret[prior]=ls
 assert i==len(v);return ret
def degree_events(ls):
 by={}
 for _,l,sp in ls:
  e=by.setdefault(l,collections.Counter())
  for a,b in sp:e[a]+=1;e[b]-=1
 return {l:sorted((t,k)for t,k in e.items()if k) for l,e in by.items()}
def encode(block):
 a=bytearray(vu(len(block)));pv=0
 for u,ls in block.items():
  a+=vu(u-pv);pv=u
  ev=degree_events(ls);a+=vu(len(ev))
  for l,e in sorted(ev.items()):
   a.append(l+1);a+=vu(len(e));prior=0;degree=0
   for t,k in e:
    assert 0<=t<=T and degree+k>=0;a+=vu(t-prior)+vu(zz(k));prior=t;degree+=k
   assert degree==0
 return a
def decode(v,row):
 n,i=du(v,0);pv=0;r={}
 if not 0<n<=128:raise ValueError('vertex count')
 for _ in range(n):
  dv,i=du(v,i);pv+=dv
  if pv in r or not row[0]<=pv<=row[1]:raise ValueError('vertex order')
  nr,i=du(v,i);d={}
  if not 0<nr<=4:raise ValueError('relations')
  for _ in range(nr):
   l=v[i]-1;i+=1;ne,i=du(v,i);pt=0;c=0;ls=[]
   if l not in (-1,0,1,2)or l in d or not 0<ne<=T+1:raise ValueError('relation')
   for k in range(ne):
    dt,i=du(v,i);z,i=du(v,i);t=pt+dt;change=iz(z);c+=change
    if t>T or (dt==0 and k) or not change or c<0:raise ValueError('event order/count')
    ls.append((t,c));pt=t
   if c:raise ValueError('unterminated')
   d[l]=ls
  r[pv]=d
 if i!=len(v)or min(r)!=row[0]or max(r)!=row[1]:raise ValueError('extent')
 return r
def count_at(d,t):
 return {l:ls[j][1]for l,ls in d.items()if (j:=bisect.bisect_right(ls,(t,1<<64))-1)>=0 and ls[j][1]}
def lookup(rows,keys,u,t=0):
 j=bisect.bisect_right(keys,u)-1
 if j<0:return None
 r=rows[j]
 if not r[0]<=u<=r[1]:return None
 return r
def pack(d,blocks):
 h=struct.pack('<4sIII',b'ZGD1',d,len(meta),len(blocks))+hu(meta)+meta;at=len(h)+60*len(blocks)+32;tb=bytearray()
 for a,b,r,c in blocks:
  tb+=struct.pack('<IIQQI',a,b,at,r,len(c))+hu(c);at+=len(c)
 return h+tb+hu(tb)+b''.join(x[3]for x in blocks)
def refused(fn):
 try:fn()
 except (ValueError,AssertionError,IndexError,struct.error,EOFError):return
 raise AssertionError('accepted invalid carrier')
carriers=[]
for d in range(2):
 old=(P/f'5486/out/dir{d}.carrier').read_bytes();rows,oldmeta=table(old,b'ZGT1',d,60)
 blocks=[];truth={}
 for r in rows:
  a=adjacency(payload(old,r));v=encode(a);c=gzip.compress(v,compresslevel=6,mtime=0);blocks.append((r[0],r[1],len(v),c))
  for u,ls in a.items():truth[u]=degree_events(ls)
 body=pack(d,blocks);rr,metadata=table(body,b'ZGD1',d,60);assert len(rr)==len(rows)
 allrows={}
 for r in rr:
  m=decode(payload(body,r),r);allrows.update(m)
 for u,ds in truth.items():
  got=allrows[u]
  for l,ev in ds.items():
   n=0;z=[]
   for t,k in ev:n+=k;z.append((t,n))
   assert got[l]==z
 assert allrows.keys()==truth.keys()
 bad=bytearray(body);bad[40]^=1;refused(lambda:table(bytes(bad),b'ZGD1',d,60));refused(lambda:table(body[:-1],b'ZGD1',d,60))
 bad=bytearray(body);bad[rr[0][4]]^=1;refused(lambda:payload(bytes(bad),rr[0]))
 path=out/f'degree{d}.carrier';path.write_bytes(body)
 # Build generation event map from decoded degree carrier rather than original intervals.
 timeline=[[]for _ in range(T+1)]
 for u,ds in allrows.items():
  for l,ls in ds.items():
   for t,n in ls:timeline[t].append((u,l,n))
 slabs={}
 for budget in (10,25):
  v=(P/f'5494/out/d{d}-budget{budget}.carrier').read_bytes();rs,_=table(v,b'ZGA1',d,64);groups=collections.defaultdict(list)
  for r in rs:groups[r[0]].append(r)
  slabs[budget]=(groups,sorted(groups))
 carriers.append((d,old,rows,[r[0]for r in rows],body,rr,[r[0]for r in rr],timeline,allrows,slabs,metadata))
 print('carrier',d,'degree',len(body),'adjacency',len(old),'metadata',metadata,'vertices',len(allrows),'events',sum(map(len,timeline)),flush=True)
wanted={r['name']:i for i,r in enumerate(source['revision_manifest'])}
# Raw archive is reverse-chronological. Compare every actual degree map for all
# cuts directly from raw source, applying reverse transitions to decoded values.
current=[{},{}];reverse=[[]for _ in range(T+1)]
revEvents=[]
for d,old,rows,okeys,body,rr,rkeys,tl,allrows,slabs,metadata in carriers:
 rev=[[]for _ in range(T+1)]
 for u,ds in allrows.items():
  for l,ls in ds.items():
   prior=0
   for t,n in ls:rev[t].append((u,l,prior));prior=n
 revEvents.append(rev)
reads={d:collections.Counter()for d in range(2)};stats=collections.Counter();epochs=(3,15,42,70,102,117);seen=[]
with tarfile.open(archive,'r:gz')as z:
 for f in z:
  if f.name not in wanted:continue
  g=wanted[f.name];assert g==T-1-len(seen);seen.append(g)
  raw=z.extractfile(f).read();assert hashlib.sha256(raw).hexdigest()==source['revision_manifest'][g]['raw_sha256']
  adj=[collections.defaultdict(collections.Counter),collections.defaultdict(collections.Counter)]
  for l in raw.splitlines():
   if l.startswith(b'#')or not l.strip():continue
   a,b,k=map(int,l.split());adj[0][a][k]+=1;adj[1][b][k]+=1
  for d,old,rows,okeys,body,rr,rkeys,tl,allrows,slabs,metadata in carriers:
   for u,l,n in revEvents[d][g+1]:
    key=(u,l)
    if n:current[d][key]=n
    else:current[d].pop(key,None)
   truth={(u,l):n for u,x in adj[d].items()for l,n in x.items()}
   assert current[d]==truth,(d,g,len(current[d]),len(truth));stats[d]+=len(truth)
   if g not in epochs:continue
   vs=sorted(adj[d]);sample=vs[17::max(1,len(vs)//40)];hub=sorted(vs,key=lambda u:(-sum(adj[d][u].values()),u))[:8]
   for u in set(sample+hub):
    r=lookup(rr,rkeys,u);assert r
    row=decode(payload(body,r),r)
    assert count_at(row.get(u,{}),g)==dict(adj[d][u]);c=reads[d];c['points']+=1;c['degree']+=r[6]
    oldr=lookup(rows,okeys,u);c['adjacency']+=oldr[6]
    for bud,(groups,keys)in slabs.items():
     grp=groups[keys[bisect.bisect_right(keys,u)-1]];m=next(x for x in grp if x[2]<=g<x[3]);c[f'slab{bud}']+=m[6]
  if g%20==0:print('verified raw cut',g,'edges',sum(sum(x.values())for x in adj[0].values()),flush=True)
assert seen==list(range(T-1,-1,-1))
report=[]
for d,old,rows,okeys,body,rr,rkeys,tl,allrows,slabs,metadata in carriers:
 r={'direction':d,'degree_bytes':len(body),'adjacency_bytes':len(old),'extra_ratio':len(body)/len(old),'metadata':metadata,'verified_raw_degree_pairs':stats[d],'cold_reads':dict(reads[d]),'sha256':hu(body).hex(),'vertices':len(allrows),'events':sum(map(len,tl))}
 report.append(r);print(r,flush=True)
(out/'degree.json').write_text(json.dumps(report,indent=2)+'\n')
