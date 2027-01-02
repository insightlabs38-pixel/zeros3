import pathlib,hashlib,struct,gzip,json,tarfile,collections,bisect,statistics
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5490/out'
source=json.load(open(base/'5486/out/interval.json'));meta=json.dumps(source['revision_manifest'],sort_keys=True,separators=(',',':')).encode()
def vu(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def du(b,i):
 x=0
 for shift in range(0,64,7):
  v=b[i];i+=1;x|=(v&127)<<shift
  if v<128:return x,i
 raise ValueError('varint')
def table(blob):
 magic,d,ml,n=struct.unpack_from('<4sIII',blob);assert magic==b'ZGT1'
 assert blob[48:48+ml]==meta and hashlib.sha256(meta).digest()==blob[16:48]
 p=48+ml;t=blob[p:p+60*n];assert hashlib.sha256(t).digest()==blob[p+60*n:p+60*n+32]
 ds=[]
 for k in range(n):
  a,b,off,r,sz=struct.unpack_from('<IIQQI',t,k*60);ds.append((a,b,off,r,sz,t[k*60+28:k*60+60]))
 assert ds[-1][2]+ds[-1][4]==len(blob)
 return ds,p+60*n+32
def unpack(data):
 n,i=du(data,0);v=0;out={}
 for _ in range(n):
  x,i=du(data,i);v+=x;k,i=du(data,i);near=0;rows=[]
  for _ in range(k):
   x,i=du(data,i);near+=x;l=data[i]-1;i+=1;m,i=du(data,i);end=0;sp=[]
   for _ in range(m):
    a,i=du(data,i);b,i=du(data,i);a+=end;end=a+b;sp.append((a,end))
   assert sp;rows.append((near,l,sp))
  out[v]=rows
 assert i==len(data);return out
def pack(m):
 raw=bytearray(vu(len(m)));prior=0
 for v,ls in sorted(m.items()):
  raw+=vu(v-prior);prior=v;raw+=vu(len(ls));near=0
  for w,l,sp in ls:
   raw+=vu(w-near)+bytes([l+1])+vu(len(sp));near=w;end=0
   for a,b in sp:raw+=vu(a-end)+vu(b-a);end=b
 return bytes(raw)
def oldblock(blob,d):
 a,b,off,r,sz,h=d;c=blob[off:off+sz];assert hashlib.sha256(c).digest()==h
 data=gzip.decompress(c);assert len(data)==r;return unpack(data)
# New disjoint query epochs and deterministic actual source vertices.
epochs=(3,15,42,70,102,117);wanted={source['revision_manifest'][i]['name']:i for i in epochs};queries={}
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz','r:gz') as z:
 for f in z:
  if f.name not in wanted:continue
  g=wanted[f.name];raw=z.extractfile(f).read();assert hashlib.sha256(raw).hexdigest()==source['revision_manifest'][g]['raw_sha256']
  adj=[collections.defaultdict(list),collections.defaultdict(list)]
  for l in raw.splitlines():
   if not l.strip() or l.startswith(b'#'):continue
   a,b,k=map(int,l.split());adj[0][a].append((b,k));adj[1][b].append((a,k))
  for d in range(2):
   vals=sorted(adj[d]);sample=vals[17::max(1,len(vals)//40)];hub=sorted(vals,key=lambda v:(-len(adj[d][v]),v))[:8]
   for v in set(sample+hub):queries[d,g,v]=sorted(adj[d][v])
rows=[]
for d in range(2):
 blob=(base/f'5486/out/dir{d}.carrier').read_bytes();assert hashlib.sha256(blob).hexdigest()==source['directions'][str(d)]['sha256']
 ds,header=table(blob);starts=[r[0]for r in ds]
 old=[oldblock(blob,r) for r in ds]
 for span in (16,32,64,122):
  tableBytes=0;payload=0;members={};recombined=collections.defaultdict(list)
  for first in range(0,122,span):
   last=min(first+span,122)
   for k,m in enumerate(old):
    cut={}
    for v,ls in m.items():
     dest=[]
     for w,l,sp in ls:
      clipped=[(max(a,first),min(b,last))for a,b in sp if max(a,first)<min(b,last)]
      if clipped:dest.append((w,l,clipped));recombined[v,w,l].extend(clipped)
     if dest:cut[v]=dest
    raw=pack(cut);b=gzip.compress(raw,compresslevel=6,mtime=0)
    assert unpack(gzip.decompress(b))==cut
    members[first,k]=(b,hashlib.sha256(b).digest());payload+=len(b);tableBytes+=64 # exact modeled fields incl time span, vertex range, size, offset and SHA
  for m in old:
   for v,ls in m.items():
    for w,l,sp in ls:
     joined=[]
     for a,b in recombined[v,w,l]:
      if joined and joined[-1][1]==a:joined[-1]=(joined[-1][0],b)
      else:joined.append((a,b))
     assert joined==sp
  sizes=[];baseline=[]
  for (dd,g,v),want in queries.items():
   if dd!=d:continue
   k=bisect.bisect_right(starts,v)-1;assert k>=0
   first=g//span*span;b,h=members[first,k];assert hashlib.sha256(b).digest()==h
   m=unpack(gzip.decompress(b));actual=[(w,l)for w,l,sp in m.get(v,[])if any(a<=g<b for a,b in sp)]
   assert actual==want
   sizes.append(len(b));baseline.append(ds[k][4])
  r={'direction':d,'slab':span,'members':len(members),'payload':payload,'metadata':48+len(meta)+32+tableBytes,'total':payload+48+len(meta)+32+tableBytes,'selected_queries':len(sizes),'cold_selected_median':statistics.median(sizes),'cold_selected_total':sum(sizes),'cold_selected_max':max(sizes),'baseline_total':sum(baseline),'baseline_median':statistics.median(baseline),'baseline_full_carrier':len(blob)}
  print(r,flush=True);rows.append(r)
(out/'slabs.json').write_text(json.dumps(rows,indent=2)+'\n')
