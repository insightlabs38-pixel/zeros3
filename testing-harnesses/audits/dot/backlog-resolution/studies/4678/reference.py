"""Actual exact multi-codec ZFS archive paging tradeoff with generic controls."""
import pathlib,sys,json,struct,hashlib,zstandard,random,bisect,statistics
root=pathlib.Path(sys.argv[1]);m=json.load(open('studies/4674/out/result.json'));sha=lambda b:hashlib.sha256(b).hexdigest();compress=zstandard.ZstdCompressor(level=9,write_checksum=True).compress;decode=zstandard.ZstdDecompressor().decompress
data=[];ids={};streams=[]
for q in m['rows']:
 z=(root/q['file']).read_bytes();assert sha(z)==q['sourceSHA'];at=0;writes={w['record']:w for w in q['writes']};rows=[];meta=bytearray();prefix=[]
 while at<len(z):
  h=z[at:at+312];t,decl=struct.unpack_from('<II',h);n=decl if t==0 else (struct.unpack_from('<I',h,36)[0] or ((struct.unpack_from('<I',h,28)[0]+7)//8*8)) if t==1 else writes[at]['physicalBytes'] if t==3 else 0;p=z[at+312:at+312+n];used=writes[at]['encodedBytes'] if t==3 else n;assert not any(p[used:]);v=p[:used]
  if v not in ids:ids[v]=len(data);data.append(v)
  prefix.append(at);rows.append((h,ids[v],n-used,n));meta+=h+struct.pack('<II',ids[v],n-used);at+=312+n
 assert at==len(z);streams.append(dict(z=z,meta=compress(bytes(meta)),metaBytes=len(meta),rows=rows,prefix=prefix))
rng=random.Random(4677);queries=[]
for i,s in enumerate(streams):
 for _ in range(200):
  at=rng.randrange(len(s['z']));n=min(rng.choice((4096,16384)),len(s['z'])-at);queries.append((i,at,n))
def stats(cost):
 s=sorted(cost);return dict(total=sum(s),median=int(statistics.median(s)),p95=s[int(.95*(len(s)-1))])
def structured(target):
 pages=[];loc=[];cur=bytearray()
 for v in data:
  if cur and len(cur)+len(v)>target:pages.append(bytes(cur));cur=bytearray()
  loc.append((len(pages),len(cur),len(v)));cur+=v
 if cur or not pages:pages.append(bytes(cur))
 compressed=[compress(p) for p in pages];index=16+len(pages)*16+len(loc)*12+len(streams)*56
 archive=bytearray(struct.pack('<4sIII',b'ZSP2',len(pages),len(loc),len(streams)));at=index
 for raw,c in zip(pages,compressed):archive+=struct.pack('<QII',at,len(c),len(raw));at+=len(c)
 for pi,off,n in loc:archive+=struct.pack('<III',pi,off,n)
 for s in streams:archive+=bytes.fromhex(sha(s['z']))+struct.pack('<QQII',len(s['z']),at,len(s['meta']),len(s['rows']));at+=len(s['meta'])
 assert len(archive)==index
 for p in compressed:archive+=p
 for s in streams:archive+=s['meta']
 assert len(archive)==at;b=bytes(archive)
 magic,np,nl,ns=struct.unpack_from('<4sIII',b);assert magic==b'ZSP2';p=16;table=[]
 for _ in range(np):table.append(struct.unpack_from('<QII',b,p));p+=16
 refs=[]
 for _ in range(nl):refs.append(struct.unpack_from('<III',b,p));p+=12
 members=[]
 for _ in range(ns):digest=b[p:p+32].hex();size,mo,mn,nr=struct.unpack_from('<QQII',b,p+32);p+=56;members.append((digest,size,mo,mn,nr))
 assert p==index and all(off+cl<=len(b) for off,cl,rl in table)
 def read(i,at,n):
  digest,size,mo,mn,nr=members[i];assert 0<=at<=size and n<=size-at
  meta=decode(b[mo:mo+mn]);assert len(meta)==320*nr;prefix=[];pos=0;rows=[]
  for j in range(nr):
   h=meta[j*320:j*320+312];pid,pad=struct.unpack_from('<II',meta,j*320+312);pi,po,pn=refs[pid];prefix.append(pos);rows.append((h,pi,po,pn,pad));pos+=312+pn+pad
  assert pos==size;left=n;out=bytearray();seen={}
  while left:
   j=bisect.bisect_right(prefix,at)-1;off=at-prefix[j];h,pi,po,pn,pad=rows[j]
   if off<312:take=min(left,312-off);out+=h[off:off+take]
   else:
    off-=312;take=min(left,pn+pad-off);assert take>0
    if off<pn:
     k=min(take,pn-off);page=seen.get(pi)
     if page is None:pp,cl,rl=table[pi];page=decode(b[pp:pp+cl]);assert len(page)==rl;seen[pi]=page
     assert po+pn<=len(page);out+=page[po+off:po+off+k]+bytes(take-k)
    else:out+=bytes(take)
   at+=take;left-=take
  c=sum(table[x][1] for x in seen);return bytes(out),c,c+mn
 for i,s in enumerate(streams):out,_,_=read(i,0,len(s['z']));assert out==s['z'] and sha(out)==members[i][0]
 cold=[];warm=[]
 for i,at,n in queries:
  out,w,c=read(i,at,n);assert out==streams[i]['z'][at:at+n];warm.append(w);cold.append(c)
 return dict(kind='structured',target=target,pages=len(pages),index=index,stored=len(b),sha=sha(b),cold=stats(cold),warm=stats(warm))
def generic(target):
 pages=[[compress(s['z'][i:i+target]) for i in range(0,len(s['z']),target)] for s in streams];np=sum(len(p) for p in pages);index=16+np*16+len(streams)*48;archive=bytearray(struct.pack('<4sIII',b'ZGP2',np,len(streams),target));at=index
 for i,p in enumerate(pages):
  for j,c in enumerate(p):archive+=struct.pack('<QII',at,len(c),min(target,len(streams[i]['z'])-j*target));at+=len(c)
 first=0
 for i,p in enumerate(pages):archive+=bytes.fromhex(sha(streams[i]['z']))+struct.pack('<QII',len(streams[i]['z']),first,len(p));first+=len(p)
 assert len(archive)==index
 for p in pages:
  for c in p:archive+=c
 assert len(archive)==at;b=bytes(archive);magic,np,ns,t=struct.unpack_from('<4sIII',b);assert magic==b'ZGP2' and t==target;p=16;table=[]
 for _ in range(np):table.append(struct.unpack_from('<QII',b,p));p+=16
 members=[]
 for _ in range(ns):digest=b[p:p+32].hex();size,first,n=struct.unpack_from('<QII',b,p+32);p+=48;members.append((digest,size,first,n))
 assert p==index;cost=[]
 def read(i,at,n):
  digest,size,first,np=members[i];lo,hi=at//target,(at+n-1)//target;out=bytearray();c=0
  for j in range(lo,hi+1):off,cl,rl=table[first+j];v=decode(b[off:off+cl]);assert len(v)==rl;out+=v;c+=cl
  start=at-lo*target;return bytes(out[start:start+n]),c
 for i,s in enumerate(streams):out,_=read(i,0,len(s['z']));assert out==s['z'] and sha(out)==members[i][0]
 for i,at,n in queries:
  out,c=read(i,at,n);assert out==streams[i]['z'][at:at+n];cost.append(c)
 return dict(kind='generic',target=target,index=index,stored=len(b),sha=sha(b),cold=stats(cost),warm=stats(cost))
rows=[]
for target in (4096,16384,65536,262144):rows.extend([structured(target),generic(target)])
print(json.dumps(dict(sourceBytes=sum(len(s['z']) for s in streams),queries=len(queries),selectedOutput=sum(n for _,_,n in queries),rows=rows),separators=(',',':')))
