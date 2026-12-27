import pathlib,struct,json,hashlib,tempfile,itertools,math,shutil
import zarr,numpy as np
d=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-resume/studies/1937/data')
sources={x.name:x for x in base.iterdir()if (x/'zarr.json').is_file()}
for n in ['t5-zstd-edit','bert-gzip-big']:
 x=np.asarray(zarr.open_array(str(sources[n]),mode='r')[:]);name=n+'-multiaxis';p=d/'data'/name
 zarr.create_array(store=str(p),data=x,chunks=(256,8),shards=(1024,16) if n.startswith('t5') else None,compressors=[zarr.codecs.ZstdCodec(level=3)],serializer=zarr.codecs.BytesCodec(endian='little'),fill_value=0.0,overwrite=True)
 assert np.asarray(zarr.open_array(str(p),mode='r')[:]).tobytes()==x.tobytes()
 sources[name]=p
def project(src,dst,lo,hi):
 m=json.loads((src/'zarr.json').read_text());shape=m['shape'];grid=m['chunk_grid']['configuration']['chunk_shape'];assert m['zarr_format']==3 and m['node_type']=='array' and m['chunk_grid']['name']=='regular' and m['chunk_key_encoding']=={'name':'default','configuration':{'separator':'/'}}
 assert len(lo)==len(hi)==len(shape)==len(grid)
 if not all(0<=a<b<=z and a%g==0 and (b%g==0 or b==z) for a,b,z,g in zip(lo,hi,shape,grid)):raise ValueError('unaligned view')
 out=dict(m);out['shape']=[b-a for a,b in zip(lo,hi)]
 dst.mkdir();metadata=(json.dumps(out,indent=2)+'\n').encode();(dst/'zarr.json').write_bytes(metadata);entries=[];miss=0
 for k in itertools.product(*(range(math.ceil((b-a)/g)) for a,b,g in zip(lo,hi,grid))):
  s=tuple(a//g+i for a,g,i in zip(lo,grid,k));ss='c/'+'/'.join(map(str,s));tt='c/'+'/'.join(map(str,k));p=src/ss;q=dst/tt
  if not p.exists():miss+=1;continue
  q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(p,q);b=p.read_bytes();assert q.read_bytes()==b;entries.append(dict(source=ss,target=tt,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
 return metadata,entries,miss
results=[];controls=[]
for name,src in sources.items():
 data=np.asarray(zarr.open_array(str(src),mode='r')[:]);m=json.loads((src/'zarr.json').read_text());s=m['shape'];g=m['chunk_grid']['configuration']['chunk_shape']
 cases=[([0,0],[min(s[0],g[0]*2),s[1]]),([g[0],0],[s[0],s[1]]),([0,0],s)]
 if s[1]>g[1]:cases.append(([0,g[1]],[s[0],s[1]]));cases.append(([0,0],[min(s[0],2*g[0]),g[1]]))
 for i,(lo,hi) in enumerate(cases):
  if any(a>=b for a,b in zip(lo,hi)):continue
  with tempfile.TemporaryDirectory() as tmp:
   dst=pathlib.Path(tmp)/'view';meta,entries,miss=project(src,dst,lo,hi)
   got=np.asarray(zarr.open_array(str(dst),mode='r')[:]);expected=data[tuple(slice(a,b)for a,b in zip(lo,hi))];assert got.shape==expected.shape and got.tobytes()==expected.tobytes(),(name,lo,hi)
   orig=sum(p.stat().st_size for p in src.rglob('*')if p.is_file());x=dict(name=name,source=str(src),lo=lo,hi=hi,shape=list(got.shape),original=orig,selected=sum(e['bytes']for e in entries),metadata=meta.decode(),metadata_bytes=len(meta),missing=miss,entries=entries,logical_sha256=hashlib.sha256(got.tobytes()).hexdigest());results.append(x);print(name,lo,hi,len(entries),miss,orig,x['selected'],flush=True)
 with tempfile.TemporaryDirectory() as tmp:
  for lo,hi in [([1,0],s),([0,0],[min(s[0],g[0]-1),s[1]])]:
   try:project(src,pathlib.Path(tmp)/'bad',lo,hi)
   except ValueError:controls.append((name,lo,hi))
   else:raise AssertionError('unaligned accepted')
(d/'results.json').write_text(json.dumps(dict(results=results,controls=controls),indent=2)+'\n')
