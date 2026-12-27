import pathlib,json,hashlib,time,collections,os,numpy as np,h5py,kerchunk,kerchunk.hdf,kerchunk.df,fsspec,zarr,pyarrow.parquet as pq
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;source=p.parent/'2093/air_temperature.nc';assert hashlib.sha256(source.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(source,'r',mmap=False) as f: original=np.ascontiguousarray(f.variables['air'].data,dtype='<i2')
def sha(x):return hashlib.sha256(x).hexdigest()
h5=p/'fine.h5';t=time.process_time()
with h5py.File(h5,'w',libver='latest') as f:f.create_dataset('air',data=original,chunks=(8,5,5),compression='gzip',compression_opts=3,shuffle=True)
print('actual real weather HDF5',h5.stat().st_size,'producer CPU',time.process_time()-t,flush=True)
t=time.process_time();cat=kerchunk.hdf.SingleHdf5ToZarr(str(h5),inline_threshold=0,error='raise').translate();refs=cat['refs'];jsonpath=p/'refs.json';jsonpath.write_text(json.dumps(cat,sort_keys=True,separators=(',',':')))
with h5py.File(h5,'r') as f:
 a=f['air'];assert a.id.get_num_chunks()==20075
 for i in range(a.id.get_num_chunks()):
  q=a.id.get_chunk_info(i);key='air/'+'.'.join(str(x//n) for x,n in zip(q.chunk_offset,a.chunks));v=refs[key];assert v[1:]==[q.byte_offset,q.size]
print('actual refs',len(refs),'JSON bytes',jsonpath.stat().st_size,'translation CPU',time.process_time()-t,flush=True)
assert len([v for v in refs.values() if isinstance(v,list)])==20075
selections=[(slice(0,1),slice(None),slice(None)),(slice(32,48),slice(0,5),slice(0,5)),(slice(1900,1910),slice(10,22),slice(15,51)),(slice(2919,2920),slice(24,25),slice(52,53))]
rows=[]
def verify(fo,label,full=False):
 start=time.perf_counter();g=zarr.open_group(fsspec.filesystem('reference',fo=fo,remote_protocol='file').get_mapper(''),mode='r',zarr_format=2);opening=time.perf_counter()-start
 a=g['air'];sel_times=[]
 for sl in selections:
  start=time.perf_counter();v=a[sl];sel_times.append(time.perf_counter()-start);assert np.array_equal(v,original[sl])
 result={'label':label,'open_wall':opening,'selected_wall':sel_times}
 if full:
  start=time.perf_counter();v=a[...];result['full_wall']=time.perf_counter()-start;assert np.array_equal(v,original);result['logical_sha256']=sha(np.ascontiguousarray(v).tobytes())
 return result
base=verify(cat,'json',True);base['bytes']=jsonpath.stat().st_size;base['files']=1;rows.append(base);print('json external exact',base,flush=True)
for n in [256,4096,100000]:
 out=p/f'parquet-{n}'
 if out.exists():
  import shutil;shutil.rmtree(out)
 start=time.process_time();kerchunk.df.refs_to_dataframe(cat,str(out),record_size=n);cpu=time.process_time()-start
 files=sorted(x for x in out.rglob('*') if x.is_file());parquet=[x for x in files if x.suffix in ('.parq','.parquet')]
 schemas=collections.Counter();row_count=0;schema_example=None
 for x in parquet:
  pf=pq.ParquetFile(x);row_count+=pf.metadata.num_rows;schemas[str(pf.schema_arrow)]+=1
  if schema_example is None:schema_example={'schema':str(pf.schema_arrow),'row_groups':pf.metadata.num_row_groups,'sample_rows':pf.read().slice(0,3).to_pylist()}
 r=verify(str(out),f'parquet-{n}',n==4096);r.update({'bytes':sum(x.stat().st_size for x in files),'files':len(files),'parquet_files':len(parquet),'parquet_rows':row_count,'write_cpu':cpu,'schema':schema_example,'metadata_sha256':sha((out/'.zmetadata').read_bytes())})
 rows.append(r);print(r['label'],'bytes',r['bytes'],'files',r['files'],'rows',row_count,'CPU',cpu,'external exact',flush=True)
rec={'source_sha256':sha(source.read_bytes()),'hdf5_sha256':sha(h5.read_bytes()),'hdf5_bytes':h5.stat().st_size,'refs':len(refs),'range_refs':20075,'range_bytes':sum(v[2] for v in refs.values() if isinstance(v,list)),'json_sha256':sha(jsonpath.read_bytes()),'logical_sha256':sha(original.tobytes()),'shape':original.shape,'h5py':h5py.__version__,'kerchunk':kerchunk.__version__,'zarr':zarr.__version__,'results':rows}
(p/'results.json').write_text(json.dumps(rec,indent=2,default=str)+'\n')
