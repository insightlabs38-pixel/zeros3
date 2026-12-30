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
 compressed=[compress(p) for p in pages];index=16+len(pages)*16+len(loc)*12+len(streams)*(32+8+8+4+4)
 total=index+sum(map(len,compressed))+sum(len(s['meta']) for s in streams);cold=[];warm=[]
 for i,at,n in queries:
  s=streams[i];z=s['z'];original=at;left=n;out=bytearray();seen={};meta=decode(s['meta']);assert len(meta)==s['metaBytes']
  while left:
   j=bisect.bisect_right(s['prefix'],at)-1;off=at-s['prefix'][j];h=meta[j*320:j*320+312];pid,pad=struct.unpack_from('<II',meta,j*320+312);pi,po,pn=loc[pid]
   if off<312:take=min(left,312-off);out+=h[off:off+take]
   else:
    off-=312;take=min(left,pn+pad-off);assert take>0
    if off<pn:
     k=min(take,pn-off);page=seen.get(pi)
     if page is None:page=decode(compressed[pi]);seen[pi]=page
     out+=page[po+off:po+off+k]+bytes(take-k)
    else:out+=bytes(take)
   at+=take;left-=take
  assert out==z[original:original+n];c=sum(len(compressed[x]) for x in seen);warm.append(c);cold.append(c+len(s['meta']))
 return dict(kind='structured',target=target,pages=len(pages),index=index,stored=total,cold=stats(cold),warm=stats(warm))
def generic(target):
 pages=[[compress(s['z'][i:i+target]) for i in range(0,len(s['z']),target)] for s in streams];index=16+sum(len(p)*16 for p in pages)+len(streams)*48;total=index+sum(len(x) for p in pages for x in p);cost=[]
 for i,at,n in queries:
  first,last=at//target,(at+n-1)//target;p=pages[i];out=b''.join(decode(p[j]) for j in range(first,last+1));start=at-first*target;assert out[start:start+n]==streams[i]['z'][at:at+n];cost.append(sum(len(p[j]) for j in range(first,last+1)))
 return dict(kind='generic',target=target,index=index,stored=total,cold=stats(cost),warm=stats(cost))
rows=[]
for target in (4096,16384,65536,262144):rows.extend([structured(target),generic(target)])
print(json.dumps(dict(sourceBytes=sum(len(s['z']) for s in streams),queries=len(queries),selectedOutput=sum(n for _,_,n in queries),rows=rows),separators=(',',':')))
