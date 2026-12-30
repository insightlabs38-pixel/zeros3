import pathlib,sys,json,struct,csv,hashlib,collections
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\ndef tuplehead')],g);header=g['header'];items=g['items'];checksum=g['checksum'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def tid(p,at):
 hi,lo,off=struct.unpack_from('<HHH',p,at);return ((hi<<16)|lo,off)
def wire(p,at,dim):
 n=struct.unpack_from('<I',p,at)[0];assert n&3==0 and n>>2==8+4*dim;assert struct.unpack_from('<HH',p,at+4)==(dim,0)
 return struct.pack('>HH',dim,0)+b''.join(p[i:i+4][::-1] for i in range(at+8,at+8+dim*4,4))
for a in json.load(open('studies/4881/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 vr={}
 for x in csv.DictReader(open(d/'visible.csv')):
  b,l=map(int,x['ctid'][1:-1].split(','));vr[b,l]=bytes.fromhex(x['wire'])
 for kind in ('hnsw','ivf'):
  p=(d/(kind+'.bin')).read_bytes();n=len(p)//8192;oracle=list(csv.DictReader(open(d/(kind+'-pages.csv'))));assert len(oracle)==n;pages=[];tuples={};links={}
  for b in range(n):
   q=p[b*8192:(b+1)*8192];h=header(q,b);assert h and h['special']==8184 and (int(oracle[b]['computed'])&65535)==checksum(q,b);nxt,unused,pid=struct.unpack_from('<IHH',q,8184);assert pid==(0xff90 if kind=='hnsw' else 0xff84);links[b]=nxt;pages.append(dict(block=b,sha=sha(q),next=nxt))
   if b:
    for x in items(q,h):
     if x['lp_flags']!=1:continue
     r=q[x['lp_off']:x['lp_off']+x['lp_len']];tuples[b,x['lp']]=r
  got={};records=[]
  if kind=='hnsw':
   magic,version,dim,mv,ef,entryB,entryO,entryLevel,insert=struct.unpack_from('<IIIHHIHhI',p,24);assert magic==0xa953a953 and version==1;nodes={};neighbors={}
   for key,r in tuples.items():
    if r[0]==1:
     typ,level,deleted,ver=struct.unpack_from('<BBBB',r);vec=None if deleted else wire(r,72,dim);ht=[tid(r,4+j*6) for j in range(10)];ht=[x for x in ht if x!=(0xffffffff,0)];neigh=tid(r,64);nodes[key]=(level,deleted,ver,ht,neigh,vec);records.append(dict(block=key[0],lp=key[1],kind='element',level=level,deleted=deleted,version=ver,heap=[list(x) for x in ht],neighbor=list(neigh),wireSHA=sha(vec) if vec is not None else ""))
     if deleted:assert not ht and not any(r[72:])
     for x in ht:assert x in vr and vr[x]==vec;got[x]=vec
    elif r[0]==2:
     _,ver,count=struct.unpack_from('<BBH',r);assert 4+count*6<=len(r);edges=[tid(r,4+i*6) for i in range(count)];neighbors[key]=(ver,edges);records.append(dict(block=key[0],lp=key[1],kind='neighbor',version=ver,edges=[list(e) for e in edges]))
    else:raise ValueError(r[0])
   assert (entryB,entryO) in nodes
   for key,(level,deleted,ver,ht,neigh,vec) in nodes.items():
    assert neigh in neighbors;nv,edges=neighbors[neigh];assert len(edges)==(level+2)*mv
    for e in edges:
     if e!=(0xffffffff,0):assert e in nodes
   meta=dict(dim=dim,m=mv,ef=ef,entryBlock=entryB,entryLP=entryO,entryLevel=entryLevel,insert=insert)
  else:
   magic,version,dim,nlists=struct.unpack_from('<IIHH',p,24);assert magic==0x14ff1a7 and version==1;listPages=set();at=1
   while at!=0xffffffff:
    assert at not in listPages and 0<at<n;listPages.add(at);at=links[at]
   lists=[];entryPages=set();owners={}
   for key,r in tuples.items():
    if key[0] not in listPages:continue
    start,insert=struct.unpack_from('<II',r);center=wire(r,8,dim);lists.append(key);records.append(dict(block=key[0],lp=key[1],kind='list',start=start,insert=insert,wireSHA=sha(center)))
    at=start
    while at!=0xffffffff:
     assert 0<at<n and at not in entryPages and at not in listPages;entryPages.add(at);owners[at]=key;at=links[at]
   assert len(lists)==nlists
   for key,r in tuples.items():
    if key[0] not in entryPages:continue
    x=tid(r,0);vec=wire(r,8,dim);assert x in vr and vr[x]==vec;got[x]=vec;records.append(dict(block=key[0],lp=key[1],kind='entry',heap=list(x),owner=list(owners[key[0]]),wireSHA=sha(vec) if vec is not None else ""))
   meta=dict(dim=dim,lists=nlists)
  assert got==vr,(a['stage'],kind,len(got),len(vr),set(vr)-set(got));out.append(dict(stage=a['stage'],kind=kind,sourceSHA=sha(p),sourceBytes=len(p),meta=meta,pages=pages,records=records,visible=len(got)))
print(json.dumps(out,separators=(',',':')))
