import pathlib,hashlib
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5479/refine.py'
ns={'__file__':str(p)}
exec(compile(p.read_text().split('rows=[];selected=[]',1)[0],str(p),'exec'),ns)
import collections, gzip, json, numpy as np, struct
out=base/'5481/out';src=ns['ns'];n=ns['n'];X=src['X'].astype(np.uint8)
tr,_,_=src['trace'](src['train'],128);va,_,_=src['trace'](src['valid'],128);ho,_,_=src['trace'](src['held'],128);te,rec,trace=src['trace'](src['Q'],128)
assert trace=='a7d88f95be13859d7373e117464fdb7c5042974db78906dcb66cb3b6cea468c6'
sp=ns['sp'];m,stats=ns['refine'](tr,0,set());assert stats=={'training_before':4151,'training_after':3761,'swaps':206,'moved':343}
ids=src['pages'](list(range(n)))
def carrier(m,x):
 order=np.concatenate([np.flatnonzero(m==i) for i in range(n//64)])
 assert len(set(order))==n
 directory=np.empty(n,dtype='<u4');directory[order]=np.arange(n,dtype=np.uint32)
 blocks=[];digests=[]
 for i in range(n//64):
  idx=order[i*64:(i+1)*64];raw=b''.join(struct.pack('<I',int(j))+x[j].tobytes() for j in idx)
  b=gzip.compress(raw,compresslevel=6,mtime=0);blocks.append(b);digests.append(hashlib.sha256(b).digest())
  assert len(raw)==64*132
 # Exact self-contained fixed header, directory, offset/size/digest table.
 header=struct.pack('<4sIII',b'ZSR1',n,128,len(blocks))+directory.tobytes()
 offset=len(header)+44*len(blocks);table=[]
 for b,h in zip(blocks,digests):table.append(struct.pack('<QI',offset,len(b))+h);offset+=len(b)
 blob=header+b''.join(table)+b''.join(blocks)
 assert len(blob)==offset
 # Decode independent from original layout mapping.
 got=np.empty_like(x);seen=set();pages=[]
 for i in range(len(blocks)):
  at=len(header)+44*i;off,sz=struct.unpack_from('<QI',blob,at);b=blob[off:off+sz];assert hashlib.sha256(b).digest()==blob[at+12:at+44]
  raw=gzip.decompress(b);page=[]
  for j in range(64):
   a=j*132;v=struct.unpack_from('<I',raw,a)[0];assert v not in seen and directory[v]==i*64+j
   seen.add(v);got[v]=np.frombuffer(raw[a+4:a+132],dtype=np.uint8);page.append(v)
  pages.append(page)
 assert np.array_equal(got,x)
 return dict(blob=blob,blocks=blocks,digests=digests,pages=pages,directory=directory,header=len(header)+len(table)*44)
def run(ts,c):
 cache=collections.OrderedDict();read=0;miss=0
 for t in ts:
  for v in t[0]:
   page=int(c['directory'][v])//64
   if page in cache:cache.move_to_end(page)
   else:
    b=c['blocks'][page];raw=gzip.decompress(b);assert len(raw)==64*132
    cache[page]=raw;miss+=1;read+=len(b)
    if len(cache)>32:cache.popitem(last=False)
   raw=cache[page];a=int(c['directory'][v])%64*132
   assert struct.unpack_from('<I',raw,a)[0]==v and raw[a+4:a+132]==X[v].tobytes()
 return {'compressed_bytes':read,'page_misses':miss,'first_open_metadata_bytes':c['header']}
cs={name:carrier(mp,X) for name,mp in [('id',ids),('spatial',sp),('refined',m)]}
res={}
for name,c in cs.items():
 (out/(name+'.carrier')).write_bytes(c['blob'])
 res[name]={'serialized_bytes':len(c['blob']),'metadata_bytes':c['header'],'payload_bytes':sum(map(len,c['blocks'])),'sha256':hashlib.sha256(c['blob']).hexdigest(),'validation':run(va,c),'held':run(ho,c),'official':run(te,c)}
 print(name,res[name],flush=True)
assert res['spatial']['official']['page_misses']==1769 and res['refined']['official']['page_misses']==1547
# Genuine withheld payload values; fixed permutation, topology unchanged.
unused=np.setdiff1d(np.arange(len(src['L'])),src['split'])
rng=np.random.default_rng(5481)
changes=[]
for count in (1,16,64,256):
 for pattern in ('logical','spatial','scattered'):
  if pattern=='logical':idx=np.arange(1024,1024+count)
  elif pattern=='spatial':idx=np.argsort(sp,kind='stable')[1024:1024+count]
  else:idx=rng.choice(n,count,replace=False)
  y=X.copy();y[idx]=src['L'][unused[:count]].astype(np.uint8)
  actual=int(np.sum(np.any(y!=X,axis=1)));assert actual==count
  for name,mp in [('id',ids),('spatial',sp),('refined',m)]:
   c=carrier(mp,y);prior=set(cs[name]['digests']);new=[len(b) for b,h in zip(c['blocks'],c['digests']) if h not in prior]
   changes.append(dict(layout=name,pattern=pattern,changed=count,new_members=len(new),new_payload_bytes=sum(new),metadata_bytes=c['header']))
for a,b in [('id','spatial'),('spatial','refined')]:
 prior=set(cs[a]['digests']);new=[len(x) for x,h in zip(cs[b]['blocks'],cs[b]['digests']) if h not in prior]
 print('migration',a,b,len(new),sum(new),cs[b]['header'],flush=True)
 res[b]['migration_from_'+a]={'new_members':len(new),'new_payload_bytes':sum(new),'metadata_bytes':cs[b]['header']}
(out/'carrier.json').write_text(json.dumps({'results':res,'updates':changes,'trace':trace,'recall':rec,'stats':stats},indent=2)+'\n')
