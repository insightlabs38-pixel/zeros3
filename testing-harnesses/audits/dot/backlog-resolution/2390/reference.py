import json,pathlib,sys,struct,hashlib,zlib,random,collections,bisect
w=pathlib.Path(sys.argv[1]);f=pathlib.Path(sys.argv[2])
def sha(x):return hashlib.sha256(x).hexdigest()
def c(x):return zlib.compress(x,6)
def dc(x):return zlib.decompress(x)
def vi(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def uv(b):
 a=[];v=s=0
 for x in b:
  v|=(x&127)<<s
  if x<128:a.append(v);v=s=0
  else:s+=7
 assert s==0;return a
raw=(f/'manifest.json').read_bytes();assert sha(raw)=="572f05f08ca609dad94dd258dbbbf69f557309df5df32b7716ff0250d946593f";mf=json.loads(raw)
nrow,ncol=mf['Rows'],mf['Cols'];slots=[];seen=set();cost=collections.defaultdict(collections.Counter);frames=collections.defaultdict(set);writes=collections.Counter();last={};proof=hashlib.sha256();nq=collections.Counter();versions=[]
for v in mf['Versions']:
 raw=b''
 for i,p in enumerate(v['Layouts']['independent']):
  b=(f/'independent'/str(v['Version'])/f'{i:04d}.bin').read_bytes();assert len(b)==p['Bytes'] and sha(b)==p['SHA'];raw+=b
 assert sha(raw)==v['SemanticSHA']
 entries={k:(s,val) for k,s,val in struct.iter_unpack('<QBQ',raw)};assert len(entries)==v['Numeric']+v['Zeros']
 for k in entries:
  if k not in seen:slots.append(k);seen.add(k)
 pages=[slots[i:i+1024] for i in range(0,len(slots),1024)];coord=[b''.join(struct.pack('<Q',k) for k in page) for page in pages]
 payload=[]
 for page in pages:
  bits=bytearray((len(page)+3)//4);values=bytearray()
  for j,k in enumerate(page):
   s,val=entries.get(k,(0,0));bits[j//4]|=s<<(2*(j%4))
   if s==2:values.extend(struct.pack('<Q',val))
  payload.append(bytes(bits+values))
 # Native reference stores raw pages; routing frame is separately zlib compressed. Full directory also offered compressed control.
 boxes=[]
 for page in pages:
  rs=[k//ncol for k in page];cs=[k%ncol for k in page];boxes.extend((min(rs),max(rs),min(cs),max(cs)))
 boxwire=c(b''.join(vi(x) for x in boxes));assert uv(dc(boxwire))==boxes
 masks={};dirs={'box':boxwire}
 for band in (1,16,64):
  rr=[0]*((nrow+band-1)//band);cc=[0]*((ncol+band-1)//band)
  for i,page in enumerate(pages):
   for k in page:rr[(k//ncol)//band]|=1<<i;cc[(k%ncol)//band]|=1<<i
  width=(len(pages)+7)//8;wire=c(b''.join(x.to_bytes(width,'little') for x in rr+cc));qs=dc(wire);dec=[int.from_bytes(qs[i:i+width],'little') for i in range(0,len(qs),width)];assert dec==rr+cc
  dirs[f'band{band}']=wire;masks[f'band{band}']=(band,rr,cc)
 fullwire=c(b''.join(coord));assert dc(fullwire)==b''.join(coord);dirs['full-compressed']=fullwire
 for k,z in dirs.items():
  h=sha(z)
  if last.get(k)!=h:writes[k]+=len(z);last[k]=h
  frames[k].add((h,len(z)))
 rng=random.Random(2390+v['Version']);queries=[(q['R0'],q['R1'],q['C0'],q['C1'],'native-original',q['SHA']) for q in v['Queries']]
 for extent in (1,16,256):
  for mode in ('row','col','rect'):
   for _ in range(4):
    r=rng.randrange(nrow-extent+1);col=rng.randrange(ncol-extent+1)
    q=(r,r+extent,0,ncol) if mode=='row' else (0,nrow,col,col+extent) if mode=='col' else (r,r+extent,col,col+extent)
    queries.append((*q,f'{mode}{extent}',None))
 for r0,r1,c0,c1,lane,expectedsha in queries:
  ok=lambda k:r0<=k//ncol<r1 and c0<=k%ncol<c1
  expected=b''.join(struct.pack('<QBQ',k,*entries[k]) for k in sorted(entries) if ok(k))
  if expectedsha:assert sha(expected)==expectedsha
  exact={i for i,page in enumerate(pages) if any(ok(k) for k in page)}
  options={'full-raw':exact,'full-compressed':exact,'box':{i for i in range(len(pages)) if boxes[4*i]<r1 and boxes[4*i+1]>=r0 and boxes[4*i+2]<c1 and boxes[4*i+3]>=c0}}
  for name,(band,rr,cc) in masks.items():
   a=b=0
   for z in rr[r0//band:(r1-1)//band+1]:a|=z
   for z in cc[c0//band:(c1-1)//band+1]:b|=z
   options[name]={i for i in range(len(pages)) if (a&b)>>i&1}
  for name,indices in options.items():
   assert exact<=indices
   got=[]
   for i in indices:
    pp=payload[i];page=pages[i];pos=(len(page)+3)//4
    for j,k in enumerate(page):
     state=(pp[j//4]>>(2*(j%4)))&3;val=0
     if state==2:val=struct.unpack_from('<Q',pp,pos)[0];pos+=8
     if state and ok(k):got.append((k,state,val))
    assert pos==len(pp)
   assert b''.join(struct.pack('<QBQ',*x) for x in sorted(got))==expected
   routing=sum(map(len,coord)) if name=='full-raw' else len(dirs[name])
   # Full directory already holds coordinates; coarser route must also fetch selected coordinate pages.
   cb=0 if name.startswith('full') else sum(len(coord[i]) for i in indices)
   pb=sum(len(payload[i]) for i in indices)
   cost[name].update({lane+'_routing':routing,lane+'_coord':cb,lane+'_payload':pb,lane+'_total':routing+cb+pb,lane+'_pages':len(indices)})
  proof.update(expected);nq[lane]+=1
 versions.append(dict(version=v['Version'],slots=len(slots),pages=len(pages),routing={k:len(z) for k,z in dirs.items()}))
assert len(slots)==mf['Slots']
print(json.dumps(dict(source_sha=sha((f/'manifest.json').read_bytes()),versions=versions,queries=dict(nq),proof=proof.hexdigest(),unique_routing_bytes={k:sum(n for _,n in v) for k,v in frames.items()},routing_writes=dict(writes),cost={k:{j:round(n/nq[j.rsplit('_',1)[0]],2) for j,n in v.items()} for k,v in cost.items()}),sort_keys=True,indent=2))
