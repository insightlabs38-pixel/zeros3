import pathlib,json,hashlib,lance,pyarrow as pa
from lance import blob_array,blob_field
d=pathlib.Path(__file__).parent/'data';base=pathlib.Path('/tmp/zs-resume/studies/1980/data')
# Actual genuine source encoded file slices; repeated payload controls, no external credentials or network references.
p=next(base.glob('actual-major-old-2.2-16384-rev0.lance'));a=p.read_bytes()
q=next(base.glob('actual-near-old-2.2-16384-rev0.lance'));b=q.read_bytes()
payloads=[None,b'',a[:27],a[:101],a[:5000],a[3000:50000],b[:102400],a[200000:450000],a[:5000],b[:102400]]
schema=pa.schema([pa.field('id',pa.int64()),pa.field('tag',pa.int32()),blob_field('blob',inline_size_threshold=128,dedicated_size_threshold=32768,pack_file_size_threshold=65536)])
def make(ids,vals):
 return pa.table({'id':pa.array(ids,type=pa.int64()),'tag':pa.array([i%5 for i in ids],type=pa.int32()),'blob':blob_array(vals)},schema=schema)
root=d/'table';rows=[]
def record(ds,op):
 t=ds.scanner(columns=['id','tag','blob'],blob_handling='all_descriptions',with_row_address=True).to_table()
 out=[]
 for i,x in enumerate(t.to_pylist()):
  blob=ds.take_blobs('blob',addresses=[x['_rowaddr']])[0]
  if blob is None:data=None
  else:
   try:
    data=blob.read();blob.seek(min(17,len(data)));partial=blob.read(37);assert partial==data[min(17,len(data)):min(17,len(data))+37]
   finally:blob.close()
  out.append(dict(id=x['id'],tag=x['tag'],rowaddr=x['_rowaddr'],descriptor=x['blob'],bytes=len(data) if data is not None else None,sha256=hashlib.sha256(data).hexdigest() if data is not None else None))
 # Blob metadata output may have bytes fields; stringify only nontext descriptors in receipt.
 files=[dict(path=str(p.relative_to(root)),bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest()) for p in sorted(root.rglob('*')) if p.is_file()]
 rows.append(dict(version=ds.version,operation=op,rows=out,fragments=[dict(id=f.fragment_id,files=[dict(path=x.path,fields=x.fields,column_indices=x.column_indices) for x in f.data_files()]) for f in ds.get_fragments()],files=files))
 print(op,ds.version,len(out),[(x['id'],x['descriptor'],x['bytes'])for x in out],flush=True)
ds=lance.write_dataset(make(list(range(6)),payloads[:6]),root,max_rows_per_file=3,data_storage_version='2.2',enable_stable_row_ids=True);record(ds,'create')
ds=lance.write_dataset(make(list(range(6,10)),payloads[6:]),root,mode='append',max_rows_per_file=3);record(ds,'append')
ds.update({'tag':'tag+10'},where='id IN (2, 4, 7)');record(ds,'unrelated-update')
ds.delete('id=5 OR id=6');record(ds,'delete')
ds.optimize.compact_files(target_rows_per_fragment=12,materialize_deletions=True,materialize_deletions_threshold=0.01);record(ds,'compact')
(d/'producer-receipts.json').write_text(json.dumps(dict(lance=lance.__version__,arrow=pa.__version__,sources=[dict(path=p.name,sha=hashlib.sha256(a).hexdigest()),dict(path=q.name,sha=hashlib.sha256(b).hexdigest())],snapshots=rows),indent=2,default=str)+'\n')
