"""Original DuckDB ART unique integer key traversal from table index allocator receipts."""
import pathlib,sys,json,struct,hashlib,duckdb,collections
sha=lambda b:hashlib.sha256(b).hexdigest();MASK=(1<<56)-1
def capacity(block,size):
 used=words=slots=0
 while used<block:
  if not words or (words*64)%slots==0:words+=1;used+=8
  rem=min((block-used)//size,64)
  if rem<=0:break
  slots+=rem;used+=rem*size
 return slots,words*8
def resolve(z,bs,index):
 maps=[]
 for a in index['allocators']:
  size=a['segmentSize'];slots,bitmap=capacity(bs-8,size);bmap={}
  for i,b in enumerate(a['blocks']):
   bid=a['ids'][i];pos=12288+b['block']*bs+8+b['offset'];sz=a['sizes'][i];p=z[pos:pos+sz];assert len(p)==sz>=bitmap and (sz-bitmap)%size==0;used=(sz-bitmap)//size;assert used<=slots;active=[j for j in range(used) if not(p[j//8]>>(j%8)&1)];assert len(active)==a['counts'][i];assert bid not in bmap;bmap[bid]=(p,active,b['block'],b['offset'])
  maps.append((size,bitmap,bmap))
 def get(ptr):
  kind=(ptr>>56)&127;gate=bool(ptr>>63);assert kind in (1,2,3,4,5,6,8,9,10);aidx={1:0,2:1,3:2,4:3,5:4,6:5,8:6,9:7,10:8}[kind];size,bitmap,bmap=maps[aidx];bid=ptr&0xffffffff;offset=(ptr>>32)&0xffffff;p,active,block,bo=bmap[bid];assert offset in active;at=bitmap+offset*size;return p[at:at+size],kind,gate,block,bo+at
 return maps,get
def walk(z,bs,index):
 maps,get=resolve(z,bs,index);root=index['root'];stack=[(root,b'')];seen=set();rows=[];kinds=collections.Counter();blocks=set()
 while stack:
  ptr,prefix=stack.pop();kind=(ptr>>56)&127;gate=bool(ptr>>63);kinds[(kind,gate)]+=1
  if kind==7:
   assert not gate and len(prefix)==8;key=int.from_bytes(prefix,'big')^(1<<63);key=key-(1<<64) if key>>63 else key;rows.append((key,ptr&MASK));continue
  assert ptr not in seen;seen.add(ptr);p,kind,gate,b,off=get(ptr);blocks.add(b);assert not gate,(kind,gate,prefix.hex())
  if kind==1:
   cap=len(p)-9;n=p[cap];assert 0<n<=cap and len(prefix)+n<=8;child=struct.unpack_from('<Q',p,cap+1)[0];stack.append((child,prefix+p[:n]));continue
  assert kind in (3,4,5,6),(kind,prefix.hex());assert len(prefix)<8
  if kind in (3,4):
   cap=4 if kind==3 else 16;n=p[0];at=(1+cap+7)//8*8;children=[(p[1+j],struct.unpack_from('<Q',p,at+8*j)[0]) for j in range(n)];assert 0<n<=cap
  elif kind==5:
   n=p[0];children=[(j,struct.unpack_from('<Q',p,264+8*p[1+j])[0]) for j in range(256) if p[1+j]!=48];assert n==len(children) and 0<n<=48
  else:
   n=struct.unpack_from('<H',p)[0];children=[(j,struct.unpack_from('<Q',p,8+8*j)[0]) for j in range(256) if struct.unpack_from('<Q',p,8+8*j)[0]>>56];assert n==len(children) and 0<n<=256
  assert len({a for a,b in children})==len(children) and all(b>>56 for a,b in children)
  for k,child in reversed(sorted(children)):stack.append((child,prefix+bytes([k])))
 assert rows==sorted(rows) and len({k for k,v in rows})==len(rows);return rows,kinds,blocks,maps
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];cat=json.load(open('studies/4737/out/reference.json'))['rows'];out=[]
for a,c in zip(src,cat):
 z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];x=next(x for x in c['entries'] if x['kind']==1 and x['name']=='fact');index=x['indexes'][0];rows,kinds,blocks,maps=walk(z,a['blockSize'],index);db=duckdb.connect(str(root/a['file']),read_only=True);ext=db.execute('select id,rowid from fact order by id').fetchall();db.close();assert rows==ext,(a['profile'],len(rows),len(ext),next((i for i,(x,y) in enumerate(zip(rows,ext)) if x!=y),None));out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],index=index['name'],root=index['root'],entries=len(rows),rowsSHA=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rows)),kinds=[dict(kind=k,gate=g,count=n) for (k,g),n in sorted(kinds.items())],physicalBlocks=sorted(blocks),allocatorBuffers=sum(len(x[2]) for x in maps),allocatedSlots=sum(len(y[1]) for x in maps for y in x[2].values())))
print(json.dumps(out,separators=(',',':')))
