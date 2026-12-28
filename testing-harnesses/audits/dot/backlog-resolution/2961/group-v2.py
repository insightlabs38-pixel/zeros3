import pathlib,struct,zlib,json,sys,hashlib,tiledb
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
def tile(b):
 v,w,n,dt,c,e,ps=struct.unpack_from('<IQQBQB I',b);assert v==22 and e==0 and ps==18
 count=struct.unpack_from('<Q',b,34+ps)[0];off=42+ps;parts=[]
 for i in range(count):
  o,s,m=struct.unpack_from('<III',b,off);off+=12;meta=b[off:off+m];off+=m;x=b[off:off+s];off+=s
  assert struct.unpack_from('<II',meta)==(0,1);d=zlib.decompress(x);assert len(d)==o;parts.append(d)
 assert off==len(b) and sum(map(len,parts))==n;return b''.join(parts)
def parse(b):
 v,n=struct.unpack_from('<IQ',b);assert v==2;off=12;out=[]
 for _ in range(n):
  mv,typ,rel,size=struct.unpack_from('<IBBQ',b,off);off+=14;assert mv==2 and typ in (1,2) and rel in (0,1)
  uri=b[off:off+size].decode();off+=size;has=b[off];off+=1;assert has in (0,1)
  name=None
  if has:
   size=struct.unpack_from('<Q',b,off)[0];off+=8;name=b[off:off+size].decode();off+=size
  deleted=b[off];off+=1;assert deleted in (0,1)
  out.append(dict(name=name,raw_uri=uri,relative=bool(rel),kind='Group' if typ==1 else 'Array',deleted=bool(deleted)))
 assert off==len(b);return out
def sha(b):return hashlib.sha256(b).hexdigest()
def check(p,times):
 files=[]
 for f in sorted((p/'__group').iterdir()):
  b=f.read_bytes();d=tile(b);rows=parse(d)
  t=int(f.name.split('_')[2]);files.append(dict(name=f.name,ts=t,wire_sha=sha(b),decoded_sha=sha(d),rows=rows))
 results=[]
 for ts in times:
  live={}
  for f in files:
   if f['ts']>ts:continue
   for row in f['rows']:
    key=row['name'] if row['name'] is not None else row['raw_uri']
    if row['deleted']:live.pop(key,None)
    else:live[key]=row
  with tiledb.Group(str(p),'r',config=tiledb.Config({'sm.group.timestamp_end':str(ts)}),ctx=ctx) as g:
   actual=sorted([(x.name,x.uri,x.type.__name__) for x in g],key=lambda x:x[0] or x[1])
  expected=sorted([(x['name'],(p/x['raw_uri']).as_uri() if x['relative'] else x['raw_uri'],x['kind']) for x in live.values()],key=lambda x:x[0] or x[1])
  assert actual==expected,(p,ts,actual,expected)
  results.append(dict(ts=ts,rows=sorted(live.values(),key=lambda x:x['name'] or x['raw_uri'])))
 return dict(array=str(p.relative_to(root)),files=files,results=results)
out=[check(root/'zs-tiledb-group2959',(999,1000,2000,3000,4000,5000)),check(root/'zs-tiledb-group2960',(5000,6000,7000)),check(root/'zs-tiledb-group2959'/'nested',(999,1000,5000))]
print(json.dumps(out,indent=2))
