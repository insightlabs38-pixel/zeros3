import pathlib,json,hashlib,numpy as np,zarr,struct
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-zarr2571');d.mkdir(exist_ok=True)
sha=lambda x:hashlib.sha256(x).hexdigest()
rows=json.loads((p.parent/'2557/fixtures.json').read_text())+json.loads((p.parent/'2559/fixtures.json').read_text())
receipts=[]
for f in rows:
 src=pathlib.Path(f['path']);m=json.loads((src/'attributes.json').read_text());c=m['compression'];kind=c['type'];shape=m['dimensions'];chunks=m['blockSize'];dt=np.dtype(m['dataType'])
 extra={k:v for k,v in m.items() if k not in ['dimensions','blockSize','dataType','compression','n5']}
 for fmt in [2,3]:
  if fmt==3 and (kind not in ['raw','gzip','zstd'] or c.get('useZlib',False)):continue
  if fmt==2:
   comp=None
   if kind=='gzip':comp=dict(id='zlib' if c.get('useZlib') else 'gzip',level=c.get('level',-1))
   elif kind=='bzip2':comp=dict(id='bz2',level=c.get('blockSize',9))
   elif kind=='xz':comp=dict(id='lzma',format=1,preset=c.get('preset',6))
   elif kind=='zstd':comp=dict(id='zstd',level=c.get('level',3))
   elif kind=='blosc':comp=dict(id='blosc',cname=c.get('cname','blosclz'),clevel=c.get('clevel',5),shuffle=c.get('shuffle',1),blocksize=c.get('blocksize',0))
   elif kind!='raw':continue
   meta=dict(zarr_format=2,shape=shape,chunks=chunks,dtype=dt.newbyteorder('>').str,compressor=comp,fill_value=0,order='F',filters=None,dimension_separator='/')
  else:
   codecs=[dict(name='transpose',configuration=dict(order=list(reversed(range(len(shape)))))),dict(name='bytes',configuration=dict(endian='big'))]
   if kind=='gzip':codecs.append(dict(name='gzip',configuration=dict(level=c.get('level',3))))
   if kind=='zstd':codecs.append(dict(name='zstd',configuration=dict(level=c.get('level',3),checksum=False)))
   meta=dict(zarr_format=3,node_type='array',shape=shape,data_type=m['dataType'],chunk_grid=dict(name='regular',configuration=dict(chunk_shape=chunks)),chunk_key_encoding=dict(name='default',configuration=dict(separator='/')),fill_value=0,codecs=codecs,attributes=extra)
  dst=d/f"{f['name']}-{f['stage']}-v{fmt}";dst.mkdir(exist_ok=True)
  metaPath='.zarray' if fmt==2 else 'zarr.json';(dst/metaPath).write_text(json.dumps(meta,separators=(',',':'))+'\n')
  if fmt==2:(dst/'.zattrs').write_text(json.dumps(extra)+'\n')
  files=[];trimmed=False
  for name,expected in f['files'].items():
   if name=='attributes.json':continue
   raw=(src/name).read_bytes();assert len(raw)==expected['bytes'] and sha(raw)==expected['sha']
   mode,rank=struct.unpack_from('>HH',raw);extent=struct.unpack_from('>'+'I'*rank,raw,4);assert mode==0 and rank==len(chunks)
   if list(extent)!=chunks:trimmed=True
   h=4+4*rank;body=raw[h:];target=name if fmt==2 else 'c/'+name
   out=dst/target;out.parent.mkdir(parents=True,exist_ok=True);out.write_bytes(body)
   files.append(dict(source=name,target=target,offset=h,bytes=len(body),sha=sha(body)))
  ok=0;error=''
  try:
   a=zarr.open_array(str(dst),mode='r')
   for q in f['queries']:
    sl=tuple(slice(*map(int,x.split(':'))) if ':' in x else int(x) for x in q['region'].split(','))
    actual=np.asarray(a[sl],dtype=dt.newbyteorder('<'));assert sha(np.ascontiguousarray(actual).tobytes())==q['sha'],(fmt,f['name'],q)
    ok+=1
  except Exception as e:
   error=f'{type(e).__name__}: {e}'
   if not trimmed:raise
  if not trimmed:assert ok==len(f['queries'])
  elif not error:print('trimmed producer unexpectedly compatible: verify',f['name'],fmt)
  print(f['name'],f['stage'],'v',fmt,'full padded',not trimmed,'files',len(files),'body bytes',sum(x['bytes'] for x in files),'queries',ok,'error',error[:150])
  receipts.append(dict(name=f['name'],stage=f['stage'],format=fmt,source=f['path'],sourceFiles=f['files'],target=str(dst),metadata=meta,metadataFile=metaPath,files=files,queries=f['queries'],trimmed=trimmed,exactQueries=ok,error=error))
(p/'fixtures.json').write_text(json.dumps(receipts,indent=1)+'\n')
print('stages',len(receipts),'exact queries',sum(r['exactQueries'] for r in receipts))
