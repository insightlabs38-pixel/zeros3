import pathlib,json,hashlib,gzip,struct,numpy as np,zarr,tensorstore as ts,numcodecs
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-zarr2575');d.mkdir(exist_ok=True)
sha=lambda x:hashlib.sha256(x).hexdigest()
rows=json.loads((p.parent/'2559/fixtures.json').read_text())+[r for r in json.loads((p.parent/'2557/fixtures.json').read_text()) if r['name'] in ['zlib','bzip2','xz','blosc','sift-edge']]
out=[]
for f in rows:
 src=pathlib.Path(f['path']);m=json.loads((src/'attributes.json').read_text());c=m['compression'];kind=c['type'];shape=m['dimensions'];chunks=m['blockSize'];dt=np.dtype(m['dataType'])
 target_kind=kind if f['name'].endswith('trimmed') else 'zstd'
 codecs=[dict(name='transpose',configuration=dict(order=list(reversed(range(len(shape)))))),dict(name='bytes',configuration=dict(endian='big'))]
 if target_kind=='gzip':codecs.append(dict(name='gzip',configuration=dict(level=3)))
 elif target_kind=='zstd':codecs.append(dict(name='zstd',configuration=dict(level=3,checksum=True)))
 meta=dict(zarr_format=3,node_type='array',shape=shape,data_type=m['dataType'],chunk_grid=dict(name='regular',configuration=dict(chunk_shape=chunks)),chunk_key_encoding=dict(name='default',configuration=dict(separator='/')),fill_value=0,codecs=codecs,attributes={})
 dst=d/f"{f['name']}-{f['stage']}";dst.mkdir(exist_ok=True);(dst/'zarr.json').write_text(json.dumps(meta,separators=(',',':'))+'\n')
 a=ts.open(dict(driver='n5',kvstore=dict(driver='file',path=str(src)+'/'))).result()
 files=[];direct=rewritten=direct_bytes=rewritten_bytes=0
 for name,expected in f['files'].items():
  if name=='attributes.json':continue
  raw=(src/name).read_bytes();assert sha(raw)==expected['sha'] and len(raw)==expected['bytes']
  mode,rank=struct.unpack_from('>HH',raw);sh=struct.unpack_from('>'+'I'*rank,raw,4);assert mode==0 and rank==len(shape);h=4+4*rank
  if target_kind==kind and not c.get('useZlib') and list(sh)==chunks:
   result=raw[h:];direct+=1;direct_bytes+=len(result);method='body'
  else:
   coords=list(map(int,name.split('/')));origin=[x*y for x,y in zip(coords,chunks)];extent=[min(c,n-x)for c,n,x in zip(chunks,shape,origin)]
   arr=np.zeros(chunks,dtype=dt.newbyteorder('>'),order='F')
   if target_kind==kind and kind in ['raw','gzip']:
    plain=raw[h:] if kind=='raw' else gzip.decompress(raw[h:]);values=np.frombuffer(plain,dtype=dt.newbyteorder('>')).reshape(sh,order='F')
    arr[tuple(slice(0,n)for n in sh)]=values
   else:
    values=a[tuple(slice(x,x+n)for x,n in zip(origin,extent))].read().result();arr[tuple(slice(0,n)for n in extent)]=values
   plain=arr.tobytes(order='F')
   result=plain if target_kind=='raw' else gzip.compress(plain,compresslevel=3,mtime=0) if target_kind=='gzip' else bytes(numcodecs.Zstd(level=3,checksum=True).encode(plain))
   rewritten+=1;rewritten_bytes+=len(result);method='reencode'
  target='c/'+name;file=dst/target;file.parent.mkdir(parents=True,exist_ok=True);file.write_bytes(result)
  files.append(dict(source=name,target=target,method=method,offset=h,bytes=len(result),sha=sha(result)))
 arr=zarr.open_array(str(dst),mode='r')
 for q in f['queries']:
  sl=tuple(slice(*map(int,x.split(':')))for x in q['region'].split(','))
  actual=np.ascontiguousarray(arr[sl],dtype=dt.newbyteorder('<'));assert sha(actual.tobytes())==q['sha'],q
 print(f['name'],f['stage'],'direct',direct,direct_bytes,'rewrite',rewritten,rewritten_bytes,'exact',len(f['queries']))
 out.append(dict(name=f['name'],stage=f['stage'],source=f['path'],sourceFiles=f['files'],target=str(dst),metadata=meta,files=files,queries=f['queries'],direct=direct,rewritten=rewritten,directBytes=direct_bytes,rewrittenBytes=rewritten_bytes))
(p/'fixtures.json').write_text(json.dumps(out,indent=1)+'\n')
print('stages',len(out),'queries',sum(len(r['queries'])for r in out))
