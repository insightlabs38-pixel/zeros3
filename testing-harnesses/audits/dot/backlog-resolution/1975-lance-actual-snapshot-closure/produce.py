import lance,pyarrow as pa,pyarrow.parquet as pq,pathlib,hashlib,json,struct,uuid
d=pathlib.Path(__file__).parent/"data";base=pathlib.Path('/tmp/zs-resume/studies/1936/data')
def make(p,start):
 a=pq.read_table(p);lines=a['line'].to_pylist();n=len(lines)
 v=[[(x-127.5)/127.5 for x in hashlib.sha256(x).digest()[:8]] for x in lines]
 return pa.table({'id':pa.array(range(start,start+n),type=pa.int64()),'line':a['line'],'size':a['size'],'vec':pa.array(v,type=pa.list_(pa.float32(),8))})
a=make(base/'actual-near-old.parquet',0);b=make(base/'actual-near-new.parquet',len(a))
def digest(t):
 t=t.sort_by([('id','ascending')]).combine_chunks()
 h=hashlib.sha256();h.update(str(t.schema).encode())
 for x in t.to_batches(max_chunksize=1024):
  for c in x.columns:
   for v in c.to_pylist():
    if isinstance(v,bytes):h.update(b'b'+struct.pack('<Q',len(v))+v)
    elif isinstance(v,list):h.update(b'v'+struct.pack('<Q',len(v))+struct.pack('<'+'f'*len(v),*v))
    elif isinstance(v,int):h.update(b'i'+struct.pack('<q',v))
    elif v is None:h.update(b'n')
    else:raise ValueError(type(v))
 return h.hexdigest()
def info(x):
 if isinstance(x,dict):return x
 return dict(x)
def record(ds,case,op,root):
 t=ds.to_table(with_row_id=True)
 f=[]
 for fr in ds.get_fragments():
  m=fr.metadata;de=m.deletion_file
  f.append(dict(id=fr.fragment_id,physical_rows=fr.physical_rows,rows=fr.count_rows(),files=[dict(path=x.path,fields=x.fields,column_indices=x.column_indices,size=x.file_size_bytes) for x in fr.data_files()],deletion=str(de) if de else None,overlays=[str(o) for o in m.overlays]))
 ix=[str(x) for x in ds.list_indices()]
 files=[dict(path=str(p.relative_to(root)),bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest()) for p in sorted(root.rglob('*')) if p.is_file()]
 print(case,op,ds.version,len(t),len(f),len(ix),flush=True)
 return dict(case=case,operation=op,version=ds.version,rows=len(t),digest=digest(t),fragments=f,indices=ix,files=files)
rows=[]
for case,stable,fmt,naming in [('stable-v2',True,'2.2',True),('classic-v1',False,'2.0',False)]:
 root=d/case
 ds=lance.write_dataset(a,root,max_rows_per_file=1100,data_storage_version=fmt,enable_stable_row_ids=stable,enable_v2_manifest_paths=naming)
 rows.append(record(ds,case,'create',root))
 ds=lance.write_dataset(b,root,mode='append',max_rows_per_file=1100)
 rows.append(record(ds,case,'append',root))
 ds.add_columns({'size_plus':'size + 7'});rows.append(record(ds,case,'add-field',root))
 ds.delete('id IN (1, 1110, 2220, 3330)');rows.append(record(ds,case,'sparse-delete',root))
 ds.delete('id % 5 = 0');rows.append(record(ds,case,'dense-delete',root))
 ds.create_scalar_index('size','BTREE',name='size_index');rows.append(record(ds,case,'scalar-index',root))
 if stable:
  ds.create_index('vec','IVF_FLAT',name='vec_index',num_partitions=4,metric='L2');rows.append(record(ds,case,'vector-index',root))
 ds.update({'size_plus':'size_plus + 100'},where='id % 97 = 3');rows.append(record(ds,case,'update',root))
 ds.optimize.compact_files(target_rows_per_fragment=3000,materialize_deletions=True,materialize_deletions_threshold=0.05);rows.append(record(ds,case,'compact',root))
(d/'producer-receipts.json').write_text(json.dumps({'lance':lance.__version__,'arrow':pa.__version__,'snapshots':rows},indent=2)+'\n')
