import pathlib,struct,zlib,sys,json,re,hashlib,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
pat=re.compile(r'^__(\d+)_(\d+)_([0-9a-f]{32})$')
width={0:4,1:8,2:4,3:8,4:1,5:1,6:1,7:2,8:2,9:4,10:8,11:1,12:1,13:2,14:4,15:2,16:4,40:1,41:1}
def sha(b):return hashlib.sha256(b).hexdigest()
def rows(f):
 b=f.read_bytes();v,persist,logical,dt,cell,enc,ps=struct.unpack_from('<IQQB QB I',b);assert v==22 and enc==0 and ps==18
 count=struct.unpack_from('<Q',b,34+ps)[0];pos=42+ps;parts=[]
 for i in range(count):
  n,w,m=struct.unpack_from('<III',b,pos);pos+=12;meta=b[pos:pos+m];pos+=m;d=b[pos:pos+w];pos+=w
  nm,nd=struct.unpack_from('<II',meta);assert nm==0 and nd==1
  p=zlib.decompress(d);assert len(p)==n;parts.append(p)
 assert pos==len(b);b=b''.join(parts);assert len(b)==logical;pos=0
 while pos<len(b):
  n=struct.unpack_from('<I',b,pos)[0];pos+=4;k=b[pos:pos+n].decode();pos+=n;d=b[pos];pos+=1
  if d==1:yield k,None;continue
  assert d==0;t,n=struct.unpack_from('<BI',b,pos);pos+=5;size=width[t]*n;v=b[pos:pos+size];pos+=size;assert len(v)==size
  yield k,(t,n,v)
def select(base,ts):
 files={};markers={}
 for f in (base/'__meta').iterdir():
  m=pat.fullmatch(f.stem if f.suffix=='.vac' else f.name);assert m
  a,b=int(m[1]),int(m[2]);assert a<=b
  if f.suffix=='.vac':markers[f.stem]=(a,b,f)
  else:files[f.name]=(a,b,f)
 eligible={n for n,(a,b,f) in files.items() if b<=ts}
 skip=set()
 for n,(a,b,f) in markers.items():
  if n in eligible:
   for line in f.read_text().splitlines():
    assert line.startswith('/__meta/');skip.add(line.split('/')[-1])
 chosen=sorted((files[n] for n in eligible-skip),key=lambda x:(x[0],x[1],x[2].name))
 state={}
 for _,_,f in chosen:
  for k,v in rows(f):
   if v is None:state.pop(k,None)
   else:state[k]=v
 return [f.name for _,_,f in chosen],state
out=[]
for base in (root,pathlib.Path(str(root)+'-pre-vacuum')):
 for t in (3999,4000,4500,5000,6000):
  names,physical=select(base,t)
  logical={}
  for k,(dtype,n,data) in physical.items():
   if k=='__np_flat_large':logical['large']=sha(data)
   elif k=='rows':logical[k]=struct.unpack('<i',data)[0]
   elif k=='station':logical[k]=data.decode()
  with tiledb.open(str(base),'r',timestamp=t,ctx=ctx) as a:
   actual={k:(sha(np.asarray(v,dtype='<i4').tobytes()) if k=='large' else int(v) if isinstance(v,np.integer) else v) for k,v in a.meta.items()}
  assert actual==logical,(base,t,actual,logical,names)
  out.append(dict(array=base.name,ts=t,files=names,physical={k:dict(dtype=v[0],count=v[1],sha=sha(v[2])) for k,v in physical.items()},logical=actual))
print(json.dumps(out,indent=2))
