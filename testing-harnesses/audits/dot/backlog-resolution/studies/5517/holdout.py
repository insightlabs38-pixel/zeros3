import hashlib, pathlib, gzip, struct, json, collections, bisect, io
root=pathlib.Path('/tmp/zs-temporal5517');out=pathlib.Path(__file__).parent/'out';N=122
fixtures={'CollegeMsg.txt.gz':('50ae2d98ed3bad9ddb18dbd495a89e5e10cfb8f7e86932827db29fc41b41f9fa',59835,1899),'email-Eu-core-temporal.txt.gz':('f6cc93249978e59d1aba111b55ea10ec553917419a3be1210012b5db3580efa6',332334,986)}
def hu(b):return hashlib.sha256(b).digest()
def vu(n):
 assert n>=0
 b=bytearray()
 while n>=128:b.append(128+(n&127));n>>=7
 b.append(n);return b
def get(b,i):
 v=0
 for sh in range(0,64,7):
  if i>=len(b):raise ValueError('short')
  n=b[i];i+=1;v|=(n&127)<<sh
  if n<128:return v,i
 raise ValueError('varint')
def zz(n):return 2*n if n>=0 else -2*n-1
def iz(n):return (n>>1)^-(n&1)
def gz(b):return gzip.compress(b,compresslevel=6,mtime=0)
def adraw(m):
 r=bytearray(vu(len(m)));p=0
 for v,ls in m.items():
  r+=vu(v-p)+vu(len(ls));p=v;near=0
  for w,sp in ls:
   r+=vu(w-near)+vu(len(sp));near=w;end=0
   for a,b in sp:r+=vu(a-end)+vu(b-a);end=b
 return bytes(r)
def addecode(b):
 n,i=get(b,0);assert 0<n<=128;r={};p=0
 for _ in range(n):
  x,i=get(b,i);p+=x;assert p not in r;c,i=get(b,i);near=0;ls=[]
  for _ in range(c):
   x,i=get(b,i);near+=x;z,i=get(b,i);assert z>0;end=0;sp=[]
   for _ in range(z):
    d,i=get(b,i);l,i=get(b,i);a=end+d;end=a+l;assert 0<=a<end<=N;sp.append((a,end))
   ls.append((near,sp))
  r[p]=ls
 assert i==len(b);return r
def degrees(ls):
 e=collections.Counter()
 for _,sp in ls:
  for a,b in sp:e[a]+=1;e[b]-=1
 n=0;ret=[]
 for t,d in sorted(e.items()):
  if d:n+=d;assert n>=0;ret.append((t,n))
 assert n==0
 return ret
def degraw(m):
 r=bytearray(vu(len(m)));p=0
 for v,ls in m.items():
  r+=vu(v-p)+vu(len(ls));p=v;pt=pd=0
  for at,n in ls:r+=vu(at-pt)+vu(zz(n-pd));pt=at;pd=n
 return bytes(r)
def degdecode(b):
 n,i=get(b,0);assert 0<n<=128;p=0;r={}
 for _ in range(n):
  d,i=get(b,i);p+=d;assert p not in r;ne,i=get(b,i);pt=pn=0;ls=[]
  for k in range(ne):
   dt,i=get(b,i);x,i=get(b,i);pt+=dt;dn=iz(x);pn+=dn;assert 0<=pt<=N and pn>=0 and dn and (dt>0 or k==0);ls.append((pt,pn))
  assert pn==0;r[p]=ls
 assert i==len(b);return r
def pack(meta,d,kind,rows):
 h=struct.pack('<4sIII',b'ZHT1',d,kind,len(meta))+hu(meta)+meta+struct.pack('<I',len(rows));size=len(h)+60*len(rows)+32;tb=bytearray()
 for a,b,raw,c in rows:tb+=struct.pack('<IIQQI',a,b,size,len(raw),len(c))+hu(c);size+=len(c)
 blob=h+tb+hu(tb)+b''.join(r[3]for r in rows);assert len(blob)==size;return blob
def unpack(meta,d,kind,blob):
 magic,di,ki,ml=struct.unpack_from('<4sIII',blob);assert (magic,di,ki,ml)==(b'ZHT1',d,kind,len(meta))and hu(meta)==blob[16:48]and blob[48:48+ml]==meta
 p=48+ml;n=struct.unpack_from('<I',blob,p)[0];p+=4;tb=blob[p:p+60*n];off=p+60*n+32;assert len(tb)==60*n and hu(tb)==blob[off-32:off]
 rr=[];last=-1
 for i in range(n):
  a,b,o,raw,sz=struct.unpack_from('<IIQQI',tb,i*60);h=tb[i*60+28:(i+1)*60];assert a>last and b>=a and o==off and raw<=16<<20 and 0<sz<=len(blob)-off;c=blob[o:o+sz];assert hu(c)==h
  with gzip.GzipFile(fileobj=io.BytesIO(c))as z:v=z.read(raw+1)
  assert len(v)==raw;rr.append((a,b,v,sz));off+=sz;last=b
 assert off==len(blob);return rr,p+60*n+32
def joint(meta,kind,left,right):
 h=struct.pack('<4sII',b'ZHJ1',kind,len(meta))+hu(meta)+meta+struct.pack('<I',len(left));fmt='<IIB3xQQI32sQQI32s';w=struct.calcsize(fmt);off=len(h)+w*len(left)+32;tb=bytearray();parts=[];ali=0
 for l,r in zip(left,right):
  a,b,raw,c=l;a2,b2,raw2,c2=r;assert (a,b)==(a2,b2)
  x=(off,len(raw),len(c),hu(c));parts.append(c);off+=len(c)
  alias=raw==raw2
  if alias:y=(0,0,0,b'\0'*32);ali+=1
  else:y=(off,len(raw2),len(c2),hu(c2));parts.append(c2);off+=len(c2)
  tb+=struct.pack(fmt,a,b,int(alias),*x,*y)
 blob=h+tb+hu(tb)+b''.join(parts);assert len(blob)==off
 # Actual shared physical readback of every block in both orientations.
 start=len(h);bt=blob[start:start+w*len(left)];assert hu(bt)==blob[start+w*len(left):start+w*len(left)+32];at=start+w*len(left)+32
 for i,(l,r)in enumerate(zip(left,right)):
  a,b,alias,o,raw,sz,x,ro,rr,rs,y=struct.unpack_from(fmt,bt,i*w);assert (a,b)==l[:2]and o==at
  c=blob[o:o+sz];assert hu(c)==x and gzip.decompress(c)==l[2]and len(l[2])==raw;at+=sz
  if alias:assert (ro,rr,rs,y)==(0,0,0,b'\0'*32)and l[2]==r[2]
  else:
   assert ro==at;c=blob[ro:ro+rs];assert hu(c)==y and gzip.decompress(c)==r[2]and len(r[2])==rr;at+=rs
 assert at==len(blob);return len(blob),ali,hu(blob).hex()
def digest(s):
 return hu(b''.join(struct.pack('<II',*p)for p in sorted(s))).hex()
results=[]
for file,(expected,n,vertices)in fixtures.items():
 data=(root/file).read_bytes();assert hu(data).hex()==expected
 ev=[]
 for l in gzip.decompress(data).splitlines():
  if not l.strip()or l.startswith(b'#'):continue
  a,b,t=map(int,l.split());ev.append((t,a,b))
 ev.sort();assert len(ev)==n and len({v for _,a,b in ev for v in (a,b)})==vertices
 start=ev[0][0];span=ev[-1][0]-start+1;cuts=[start+(span*(i+1)+N-1)//N for i in range(N)]
 for days in (7,30):
  win=days*86400;pairs=collections.defaultdict(list)
  for t,a,b in ev:
   lo=bisect.bisect_right(cuts,t);hi=bisect.bisect_right(cuts,t+win)
   if lo>=hi:continue
   ls=pairs[a,b]
   if ls and lo<=ls[-1][1]:ls[-1]=(ls[-1][0],max(hi,ls[-1][1]))
   else:ls.append((lo,hi))
  nodes=sorted({v for a,b in pairs for v in(a,b)});where={v:i//128 for i,v in enumerate(nodes)}
  a=[{v:[]for v in nodes},{v:[]for v in nodes}];edges=[collections.Counter()for _ in range(N+1)]
  for (u,v),sp in pairs.items():
   a[0][u].append((v,sp));a[1][v].append((u,sp))
   for l,h in sp:edges[l][u,v]+=1;edges[h][u,v]-=1
  for d in range(2):
   for ls in a[d].values():ls.sort()
  active=set();manifest=[]
  for i in range(N):
   for p,k in edges[i].items():
    if k>0:assert p not in active;active.add(p)
    elif k<0:active.remove(p)
   manifest.append({'cut':cuts[i],'count':len(active),'graph_sha':digest(active)})
  meta=json.dumps({'source':expected,'window_days':days,'cuts':manifest},sort_keys=True,separators=(',',':')).encode()
  dirs=[];packed=[[None,None],[None,None]];decoded=[]
  for d in range(2):
   ad=[];de=[]
   for at in range(0,len(nodes),128):
    vs=nodes[at:at+128];ls={v:a[d][v]for v in vs};da=adraw(ls);dd=degraw({v:degrees(q)for v,q in ls.items()})
    ad.append((vs[0],vs[-1],da,gz(da)));de.append((vs[0],vs[-1],dd,gz(dd)))
   packed[0][d]=ad;packed[1][d]=de
   ds={};top=[[]for _ in range(N+1)];degree=[[]for _ in range(N+1)]
   info=[]
   for kind,rs,dec in ((0,ad,addecode),(1,de,degdecode)):
    blob=pack(meta,d,kind,rs);rr,md=unpack(meta,d,kind,blob);rec={}
    for aa,bb,raw,size in rr:
     val=dec(raw);assert min(val)==aa and max(val)==bb
     rec.update(val)
    if kind==0:
     assert rec==a[d]
     for u,ls in rec.items():
      for v,sp in ls:
       p=(u,v)if d==0 else(v,u)
       for l,h in sp:top[l].append((p,True));top[h].append((p,False))
    else:
     ds=rec
     for u,ls in rec.items():
      for t,k in ls:degree[t].append((u,k))
    info.append((blob,rr,md))
   decoded.append((top,degree,ds,info))
  alias=[joint(meta,k,*packed[k])for k in range(2)]
  cp=collections.Counter();q=collections.deque();pos=0
  active=[set(),set()];degreesNow=[{},{}]
  reciprocity=[];read=[collections.Counter(),collections.Counter()];verified=0
  for i,t in enumerate(cuts):
   while pos<len(ev) and ev[pos][0]<t:
    et,u,v=ev[pos];q.append((et,u,v));cp[u,v]+=1;pos+=1
   while q and q[0][0]<t-win:
    _,u,v=q.popleft();cp[u,v]-=1
    if not cp[u,v]:del cp[u,v]
   truth=set(cp);assert digest(truth)==manifest[i]['graph_sha']
   reciprocity.append(sum((v,u)in truth for u,v in truth)/max(1,len(truth)))
   counts=[collections.Counter(),collections.Counter()]
   for u,v in truth:counts[0][u]+=1;counts[1][v]+=1
   for d,(top,deg,ds,info)in enumerate(decoded):
    for p,added in top[i]:
     if added:assert p not in active[d];active[d].add(p)
     else:active[d].remove(p)
    for u,k in deg[i]:
     if k:degreesNow[d][u]=k
     else:degreesNow[d].pop(u,None)
    assert active[d]==truth and degreesNow[d]==dict(counts[d]);verified+=len(counts[d])
    if i not in(3,15,42,70,102,117):continue
    hubs=sorted(nodes,key=lambda u:(-counts[d][u],u))[:8];sample=nodes[17::max(1,len(nodes)//40)]
    for v in set(hubs+sample):
     ls=ds[v];j=bisect.bisect_right(ls,(i,1<<64))-1;got=ls[j][1]if j>=0 else 0;assert got==counts[d][v]
     block=where[v];read[d]['points']+=1;read[d]['adjacency']+=info[0][1][block][3];read[d]['degree']+=info[1][1][block][3]
  res={'dataset':file,'window_days':days,'source_events':n,'cuts':N,'vertices':len(nodes),'edge_histories':len(pairs),'intervals':sum(len(s)for s in pairs.values()),'verified_degrees':verified,'reciprocity_mean':sum(reciprocity)/N,'separate_adjacency':sum(len(x[3][0][0])for x in decoded),'separate_degree':sum(len(x[3][1][0])for x in decoded),'joint_adjacency':alias[0][0],'adj_alias_blocks':alias[0][1],'adj_joint_sha':alias[0][2],'joint_degree':alias[1][0],'degree_alias_blocks':alias[1][1],'degree_joint_sha':alias[1][2],'blocks':len(packed[0][0]),'held_reads':[dict(x)for x in read]}
  results.append(res);print(res,flush=True)
(out/'holdout.json').write_text(json.dumps(results,indent=2)+'\n')
