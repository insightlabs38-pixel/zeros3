import pathlib,sys,hashlib,json,lance,shutil,tempfile,struct
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import parse,wire,section,one,manifest_path
d=pathlib.Path(__file__).parent;root=d/'data/table'
r=json.loads((d/'data/producer-receipts.json').read_text())['snapshots'];truth={x['id']:(x['bytes'],x['sha256'])for v in r for x in v['rows']}
# Include independently readable compaction intermediate snapshots.
have={x['version'] for x in r};latest=lance.dataset(str(root))
for x in latest.versions():
 v=x['version']
 if v not in have:r.append(dict(version=v,operation='compaction-intermediate'))
r.sort(key=lambda x:x['version'])
results=[]
def scan(ds):
 t=ds.scanner(columns=['id','tag','blob'],blob_handling='all_descriptions',with_row_address=True,with_row_id=True).to_table()
 out=[]
 for x in t.to_pylist():
  b=ds.take_blobs('blob',addresses=[x['_rowaddr']])[0]
  if b is None:v=None
  else:
   try:v=b.read()
   finally:b.close()
  expect=truth[x['id']]
  assert (len(v) if v is not None else None,hashlib.sha256(v).hexdigest() if v is not None else None)==expect
  out.append((x['id'],x['tag'],x['_rowid'],expect))
 return sorted(out)
def name_for(id):return f'{id:032b}'[::-1]+'.blob'
for v in r:
 target=v['version'];ds=lance.dataset(str(root),version=target);expected=scan(ds);a=parse(root,target)
 mpath=manifest_path(root,target);b=mpath.read_bytes();off=struct.unpack('<Q',b[-16:-8])[0];m=section(b,off,len(b)-16)
 fid=next(one(wire(x),3,0) for x in m[1] if one(wire(x),2)==b'blob')
 base=set(a['paths']);safe=set(base);live=set(base);counts={};stale=0
 for fr in ds.get_fragments():
  meta=fr.metadata;files=[f for f in fr.data_files() if fid in f.fields]
  assert len(files)==1,(target,fr.fragment_id,fid,files)
  fname=files[0].path;source=root/'data'/fname
  physical=ds.scanner(columns=['id','blob'],fragments=[fr],include_deleted_rows=True,with_row_id=True,with_row_address=True,blob_handling='all_descriptions').to_table()
  assert len(physical)==fr.physical_rows
  for x in physical.to_pylist():
   q=x['blob'];deleted=x['_rowid'] is None;stale+=deleted
   if q is None:assert truth[x['id']]==(None,None);continue
   kind,pos,size,blob_id,uri=[q[k] for k in ('kind','position','size','blob_id','blob_uri')]
   counts[kind]=counts.get(kind,0)+1
   if kind==0:
    assert blob_id==0 and not uri
    f=source
   elif kind in (1,2):
    assert blob_id>0 and not uri
    f=source.with_suffix('')/name_for(blob_id)
    if kind==2:assert pos==0 and f.stat().st_size==size
    q=str(f.relative_to(root));safe.add(q)
    if not deleted:live.add(q)
   else:raise ValueError('new managed/external descriptor not emitted on this local fixture')
   with f.open('rb') as z:
    z.seek(pos);payload=z.read(size)
   assert len(payload)==size and (size,hashlib.sha256(payload).hexdigest())==truth[x['id']],(target,fr.fragment_id,x)
 for mode,paths in [('physical',safe),('live-only',live)]:
  with tempfile.TemporaryDirectory(prefix='zs-blob-closure-') as tmp:
   dst=pathlib.Path(tmp)
   for p in paths:
    q=dst/p;q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(root/p,q)
   e=lance.dataset(str(dst),version=target)
   assert scan(e)==expected
 n=sum((root/p).stat().st_size for p in safe);z=sum((root/p).stat().st_size for p in live)
 results.append(dict(version=target,operation=v['operation'],rows=len(expected),physical_slots=sum(f.physical_rows for f in ds.get_fragments()),tombstones=stale,descriptor_kinds=counts,safe_paths=sorted(safe),live_paths=sorted(live),safe_bytes=n,live_bytes=z,receipt={p:dict(bytes=(root/p).stat().st_size,sha256=hashlib.sha256((root/p).read_bytes()).hexdigest())for p in safe}))
 print(target,v['operation'],len(expected),stale,counts,n,z,flush=True)
u={x['sha256']:x['bytes'] for r in results for x in r['receipt'].values()}
print('safe history',sum(x['safe_bytes']for x in results),sum(u.values()))
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
