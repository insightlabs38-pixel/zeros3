"""Compact authenticated sparse HDF5 physical directory using exact actual receipts."""
import json,hashlib,struct,math,bisect,random,collections,zlib
sha=lambda b:hashlib.sha256(b).digest()
def var(x):
 assert x>=0;out=bytearray()
 while x>=128:out.append((x&127)|128);x>>=7
 out.append(x);return bytes(out)
def read(b,i):
 v=0
 for n in range(10):
  x=b[i];i+=1;v|=(x&127)<<(7*n)
  if x<128:return v,i
 raise AssertionError('varint extent')
def zz(x):return 2*x if x>=0 else -2*x-1
def unzz(x):return x//2 if not x&1 else -(x//2)-1
def flat(c,shape,chunk):
 grid=[(a+b-1)//b for a,b in zip(shape,chunk)];v=0
 for x,k,g in zip(c,chunk,grid):assert x%k==0 and x//k<g;v=v*g+x//k
 return v
def make_page(entries):
 b=bytearray();prevO=prevA=0
 for o,a,n,m,h in entries:b.extend(var(o-prevO)+var(zz(a-prevA))+var(n)+var(m)+bytes.fromhex(h));prevO=o;prevA=a
 return bytes(b)
def parse_page(b,count):
 p=0;prevO=prevA=0;out=[]
 for _ in range(count):
  x,p=read(b,p);y,p=read(b,p);n,p=read(b,p);m,p=read(b,p);o=prevO+x;a=prevA+unzz(y);h=b[p:p+32];assert len(h)==32 and n>0 and a>=0;p+=32;out.append((o,a,n,m,h.hex()));prevO=o;prevA=a
 assert p==len(b);return out
rows=[];items=[]
for n in (4459,4462,4464,4466):
 for q in json.load(open(f'studies/{n}/out/result.json'))['rows']:
  if not q['chunks']:continue
  items.append((n,q['file'],q['fileSHA'],q['shape'],q['chunk'],q['chunks'],q.get('name','weather')))
for n in (4469,4472):
 for q in json.load(open(f'studies/{n}/out/result.json'))['rows']:
  p=json.load(open(f"studies/{q['sourceStudy']}/out/result.json"))['rows'];o=next(x for x in p if x['file']==q['file']);items.append((n,q['file'],q['fileSHA'],o['shape'],o['chunk'],q['chunks'],'weather'))
for q in json.load(open('studies/4475/out/result.json'))['rows']:
 seen=set()
 for d in q['datasets']:
  if d['objectHeader'] in seen:continue
  seen.add(d['objectHeader']);items.append((4475,q['file'],q['fileSHA'],d['shape'],d['chunk'],d['chunks'],str(d['objectHeader'])))
idx=struct.Struct('>QQQQI32s')
for n,file,source,shape,chunk,cs,obj in items:
 entries=[]
 for c in cs:
  xy=c.get('coordinates',[c.get('row'),c.get('col')]);o=flat(xy,shape,chunk);entries.append((o,c['offset'],c['wireBytes'],c['mask'],c['wireSHA']))
 entries.sort();assert len(set(e[0] for e in entries))==len(entries);truth={e[0]:e for e in entries};logical=math.prod((a+b-1)//b for a,b in zip(shape,chunk));r=random.Random(4482)
 queries=list(truth)+[r.randrange(logical) for _ in range(64)];variants=[]
 for group in (16,64,256):
  parts=[entries[i:i+group] for i in range(0,len(entries),group)];pages=[make_page(p) for p in parts];header=struct.pack('>4sIIQQ32s',b'HCD2',len(shape),group,len(entries),len(parts),bytes.fromhex(source))+b''.join(struct.pack('>QQ',a,b) for a,b in zip(shape,chunk));pos=len(header)+idx.size*len(parts);dir0=bytearray(header)
  for p,z in zip(parts,pages):dir0.extend(idx.pack(p[0][0],p[-1][0],pos,len(z),len(p),sha(z)));pos+=len(z)
  payload=bytes(dir0)+b''.join(pages);dirSHA=sha(dir0);assert sha(payload[:len(dir0)])==dirSHA
  first=[p[0][0] for p in parts];selectedRead=0;present=0
  for o in queries:
   j=bisect.bisect_right(first,o)-1;got=None
   if j>=0:
    a,b,off,ln,count,h=idx.unpack_from(payload,len(header)+j*idx.size)
    if o<=b:
     z=payload[off:off+ln];assert sha(z)==h;selectedRead+=ln;vals=parse_page(z,count);assert vals[0][0]==a and vals[-1][0]==b
     got=next((v for v in vals if v[0]==o),None)
   assert got==truth.get(o);present+=got is not None
  variants.append(dict(group=group,pages=len(parts),indexBytes=len(dir0),archiveBytes=len(payload),zlibBytes=len(zlib.compress(payload)),directorySHA=dirSHA.hex(),archiveSHA=sha(payload).hex(),selectedRead=selectedRead,fullDirectoryRead=len(payload)*len(queries),present=present))
 rows.append(dict(study=n,file=file,object=obj,chunks=len(entries),logical=logical,wireBytes=sum(e[2] for e in entries),fixedEntriesBytes=60*len(entries),queries=len(queries),variants=variants))
print(json.dumps(dict(rows=rows,summary=[dict(group=g,archiveBytes=sum(r['variants'][j]['archiveBytes'] for r in rows),indexBytes=sum(r['variants'][j]['indexBytes'] for r in rows),selectedRead=sum(r['variants'][j]['selectedRead'] for r in rows),fullRead=sum(r['variants'][j]['fullDirectoryRead'] for r in rows)) for j,g in enumerate((16,64,256))],datasets=len(rows),chunks=sum(r['chunks'] for r in rows),wireBytes=sum(r['wireBytes'] for r in rows),fixedBytes=sum(r['fixedEntriesBytes'] for r in rows)),separators=(',',':')))
