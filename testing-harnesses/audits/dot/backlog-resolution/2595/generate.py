import pathlib,json,struct,hashlib,blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-blosc-vl2595');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for sparse in [False,True]:
 path=d/('empty-sparse' if sparse else 'empty-contiguous')
 a=blosc2.BatchArray(items_per_block=17,serializer='msgpack',urlpath=str(path),mode='w',contiguous=not sparse,cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6))
 assert len(a)==0;del a
 a=blosc2.open(str(path),mode='r',deserialize='safe');assert len(a)==0
 meta=path/'chunks.b2frame' if sparse else path;b=meta.read_bytes();h=struct.unpack_from('>I',b,11)[0];data=struct.unpack_from('>Q',b,39)[0];tr=struct.unpack_from('>I',b,len(b)-22)[0]
 files={}
 if sparse:
  for x in path.rglob('*'):
   if x.is_file():raw=x.read_bytes();files[x.relative_to(path).as_posix()]=dict(bytes=len(raw),sha=sha(raw))
 else:files[path.name]=dict(bytes=len(b),sha=sha(b))
 print(path.name,'frame flag',hex(b[25]),'layout',b[26],'header',h,'data',data,'size',len(b),'trailer',tr,'meta',a.schunk.meta['batcharray'])
 rows.append(dict(name=path.name,path=str(path),sparse=sparse,files=files,flag=b[25],chunks=len(a)))
(p/'fixtures.json').write_text(json.dumps(rows,indent=2)+'\n')
