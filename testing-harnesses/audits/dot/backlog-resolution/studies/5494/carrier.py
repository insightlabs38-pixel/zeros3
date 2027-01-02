import pathlib
p=pathlib.Path(__file__).resolve().parents[1]/'5490/slabs.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('# New disjoint query epochs',1)[0],str(p),'exec'),ns)
import hashlib,struct,gzip,json,tarfile,collections,bisect
base=ns['base'];out=base/'5494/out';meta=ns['meta'];source=ns['source']
selected=json.load(open(base/'5491/out/adaptive.json'))['rows']
def make(d,choice):
 oldblob=(base/f'5486/out/dir{d}.carrier').read_bytes();assert hashlib.sha256(oldblob).hexdigest()==source['directions'][str(d)]['sha256']
 ds,_=ns['table'](oldblob);widths=choice['widths'];assert len(widths)==len(ds);members=[]
 for r,span in zip(ds,widths):
  old=ns['oldblock'](oldblob,r)
  for first in range(0,122,span):
   last=min(first+span,122);cut={}
   for v,ls in old.items():
    dest=[]
    for w,l,sp in ls:
     pp=[(max(a,first),min(b,last))for a,b in sp if max(a,first)<min(b,last)]
     if pp:dest.append((w,l,pp))
    if dest:cut[v]=dest
   raw=ns['pack'](cut);b=gzip.compress(raw,compresslevel=6,mtime=0)
   members.append((r[0],r[1],first,last,len(raw),b))
 head=struct.pack('<4sIII',b'ZGA1',d,len(meta),len(members))+hashlib.sha256(meta).digest()+meta
 off=len(head)+64*len(members)+32;table=[]
 for a,b,lo,hi,n,c in members:
  table.append(struct.pack('<IIHHQQI',a,b,lo,hi,off,n,len(c))+hashlib.sha256(c).digest());off+=len(c)
 tb=b''.join(table);blob=head+tb+hashlib.sha256(tb).digest()+b''.join(m[-1]for m in members)
 assert len(blob)==off==choice['total_bytes'];return blob,oldblob
def openCarrier(blob,d):
 if len(blob)<48:raise ValueError('short header')
 magic,di,ml,n=struct.unpack_from('<4sIII',blob)
 if magic!=b'ZGA1' or di!=d or ml!=len(meta) or n>4096:raise ValueError('header')
 if blob[48:48+ml]!=meta or hashlib.sha256(blob[48:48+ml]).digest()!=blob[16:48]:raise ValueError('manifest')
 p=48+ml;tb=blob[p:p+64*n]
 if len(tb)!=64*n or hashlib.sha256(tb).digest()!=blob[p+64*n:p+64*n+32]:raise ValueError('table')
 off=p+64*n+32;groups={};prior=-1;priorhi=122
 for i in range(n):
  a,b,lo,hi,o,raw,sz=struct.unpack_from('<IIHHQQI',tb,64*i)
  h=tb[64*i+32:64*i+64]
  if o!=off or sz==0 or o+sz>len(blob) or raw>16<<20 or a>b or not 0<=lo<hi<=122:raise ValueError('geometry')
  off+=sz
  if a!=prior:
   if priorhi!=122 or lo!=0 or groups and a<=list(groups.values())[-1][0][1]:raise ValueError('vertex coverage')
   groups[a]=[];prior=a
  elif not groups[a] or groups[a][-1][1]!=b or lo!=priorhi:raise ValueError('time coverage')
  groups[a].append((a,b,lo,hi,o,raw,sz,h));priorhi=hi
 if priorhi!=122 or off!=len(blob):raise ValueError('tail')
 return groups
def member(blob,r):
 a,b,lo,hi,o,raw,sz,h=r;c=blob[o:o+sz]
 if hashlib.sha256(c).digest()!=h:raise ValueError('payload digest')
 # local test trusted gzip source, bounded declared raw and exact decoded extent.
 v=gzip.decompress(c)
 if len(v)!=raw:raise ValueError('payload length')
 m=ns['unpack'](v)
 for k,ls in m.items():
  if not a<=k<=b:raise ValueError('vertex ownership')
  for _,_,sp in ls:
   if not all(lo<=x<y<=hi for x,y in sp):raise ValueError('time ownership')
 return m
def refused(fn):
 try:fn()
 except (ValueError,AssertionError,IndexError,struct.error):return
 raise AssertionError('must refuse')
epochs=(3,15,42,70,102,117);wanted={source['revision_manifest'][i]['name']:i for i in epochs};queries={}
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz','r:gz') as z:
 for f in z:
  if f.name not in wanted:continue
  g=wanted[f.name];raw=z.extractfile(f).read();assert hashlib.sha256(raw).hexdigest()==source['revision_manifest'][g]['raw_sha256']
  adj=[collections.defaultdict(list),collections.defaultdict(list)]
  for l in raw.splitlines():
   if l.startswith(b'#')or not l.strip():continue
   a,b,k=map(int,l.split());adj[0][a].append((b,k));adj[1][b].append((a,k))
  for d in range(2):
   vs=sorted(adj[d]);sample=vs[17::max(1,len(vs)//40)];hub=sorted(vs,key=lambda v:(-len(adj[d][v]),v))[:8]
   for v in set(sample+hub):queries[d,g,v]=sorted(adj[d][v])
rows=[]
for d in range(2):
 for share in (.1,.25):
  choice=next(r for r in selected if r['direction']==d and r.get('budget_share')==share)
  blob,oldblob=make(d,choice);groups=openCarrier(blob,d);ds,_=ns['table'](oldblob);assert len(groups)==len(ds)
  for r in ds:
   old=ns['oldblock'](oldblob,r);joined=collections.defaultdict(list)
   for memb in groups[r[0]]:
    for v,ls in member(blob,memb).items():
     for w,l,sp in ls:
      q=joined[v,w,l]
      for a,b in sp:
       if q and q[-1][1]==a:q[-1]=(q[-1][0],b)
       else:q.append((a,b))
   expected={(v,w,l):sp for v,ls in old.items()for w,l,sp in ls};assert dict(joined)==expected
  keys=sorted(groups);reads=0;count=0
  for (di,g,v),want in queries.items():
   if di!=d:continue
   k=keys[bisect.bisect_right(keys,v)-1];r=next(r for r in groups[k]if r[2]<=g<r[3])
   actual=[(w,l)for w,l,sp in member(blob,r).get(v,[])if any(a<=g<b for a,b in sp)]
   assert actual==want;reads+=r[6];count+=1
  assert reads==choice['held']
  bad=bytearray(blob);bad[40]^=1;refused(lambda:openCarrier(bytes(bad),d));bad=bytearray(blob);bad[48+len(meta)]^=1;refused(lambda:openCarrier(bytes(bad),d))
  refused(lambda:openCarrier(blob[:-1],d))
  r=next(iter(groups.values()))[0];bad=bytearray(blob);bad[r[4]]^=1;refused(lambda:member(bytes(bad),r))
  # Re-check table checksum alone cannot authorize invalid time interval; recompute checksum after malformed edit.
  bad=bytearray(blob);p=48+len(meta);n=struct.unpack_from('<I',blob,12)[0];struct.pack_into('<H',bad,p+8,1)
  bad[p+64*n:p+64*n+32]=hashlib.sha256(bad[p:p+64*n]).digest();refused(lambda:openCarrier(bytes(bad),d))
  path=out/f'd{d}-budget{int(share*100)}.carrier';path.write_bytes(blob)
  z={'direction':d,'share':share,'bytes':len(blob),'held':reads,'samples':count,'sha256':hashlib.sha256(blob).hexdigest(),'baseline':choice['baseline_held']}
  rows.append(z);print(z,flush=True)
(out/'carrier.json').write_text(json.dumps(rows,indent=2)+'\n')
