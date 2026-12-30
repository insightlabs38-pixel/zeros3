import pathlib,sys,json,struct,hashlib,duckdb,random,collections
p=pathlib.Path('studies/4772/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);walk=g['walk'];resolve=g['resolve'];sha=g['sha'];MASK=g['MASK'];p=pathlib.Path('studies/4737/reference.py').read_text();h={};exec(p[:p.index('\nout=[]')],h);R=h['R'];root_bytes=h['root_bytes']
def catalog(z):
 r=R(root_bytes(z));n=r.prop(100,r.u);tables=[]
 for _ in range(n):
  k=r.prop(99,r.u)
  if k not in (1,2):break
  x=r.prop(100,lambda:r.create(k))
  if k==1:
   x['tablePointer']=r.prop(101,r.meta);x['totalRows']=r.prop(102,r.u);r.opt(103,lambda:r.list(r.block),[]);x['indexes']=r.opt(104,lambda:r.list(r.indexinfo),[]);r.opt(105,r.u,x['totalRows']);tables.append(x)
  r.end()
 return tables
def point(get,root,key):
 k=((key^(1<<63))&((1<<64)-1)).to_bytes(8,'big');ptr=root;depth=0;seen=set();blocks=set()
 while ptr:
  kind=(ptr>>56)&127;assert not ptr>>63
  if kind==7:return (ptr&MASK if depth==8 else None),len(seen)+1,len(blocks)
  assert ptr not in seen;seen.add(ptr);p,kind,gate,b,off=get(ptr);blocks.add(b);assert not gate
  if kind==1:
   cap=len(p)-9;n=p[cap];assert 0<n<=cap and depth+n<=8
   if k[depth:depth+n]!=p[:n]:return None,len(seen),len(blocks)
   depth+=n;ptr=struct.unpack_from('<Q',p,cap+1)[0];continue
  assert depth<8;byte=k[depth];depth+=1
  if kind in (3,4):
   cap=4 if kind==3 else 16;n=p[0];assert n<=cap;idx=next((i for i in range(n) if p[1+i]==byte),None);ptr=0 if idx is None else struct.unpack_from('<Q',p,((1+cap+7)//8*8)+idx*8)[0]
  elif kind==5:
   idx=p[1+byte];assert idx<=48;ptr=0 if idx==48 else struct.unpack_from('<Q',p,264+8*idx)[0]
  elif kind==6:ptr=struct.unpack_from('<Q',p,8+8*byte)[0]
  else:raise ValueError(kind)
 return None,len(seen),len(blocks)
root=pathlib.Path(sys.argv[1]);sparse=pathlib.Path(sys.argv[2]);src=json.load(open('studies/4717/out/source.json'))['rows'];new=json.load(open('studies/4773/out/source.json'));out=[];rng=random.Random(4774)
for a,loc,table,col in [(x,root,'fact','id') for x in src]+[(x,sparse,'t','k') for x in new]:
 z=(loc/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];t=next(x for x in catalog(z) if x['name']==table);index=t['indexes'][0];bs=a.get('blockSize',65536);rows,kinds,blocks,maps=walk(z,bs,index);db=duckdb.connect(str(loc/a['file']),read_only=True);ext=db.execute(f'select {col},rowid from {table} order by {col}').fetchall();db.close();assert rows==ext;ref=dict(ext);m,get=resolve(z,bs,index);keys=sorted(ref);positive=rng.sample(keys,min(192,len(keys)));negative=[x for x in [-(1<<63),(1<<63)-1,-1,0,1]+[rng.randrange(-(1<<63),(1<<63)) for _ in range(128)]+[v+1 for v in positive[:32] if v<(1<<63)-1] if x not in ref][:128];qs=[]
 for k in positive+negative:
  found,n,nb=point(get,index['root'],k);assert found==ref.get(k);qs.append(dict(key=k,row=found,nodes=n,blocks=nb))
 out.append(dict(profile=a['profile'],file=a['file'],lane=table,sourceSHA=a['sourceSHA'],index=index['name'],root=index['root'],entries=len(rows),rowsSHA=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rows)),kinds=[dict(kind=k,gate=g,count=n) for (k,g),n in sorted(kinds.items())],physicalBlocks=sorted(blocks),allocatorBuffers=sum(len(x[2]) for x in maps),allocatedSlots=sum(len(y[1]) for x in maps for y in x[2].values()),queries=qs,allocators=index['allocators'],options=index['options']))
print(json.dumps(out,separators=(',',':')))
