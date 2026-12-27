import pathlib,json,hashlib,shutil,zipfile
import pyarrow as pa
from hudi import HudiTable,HudiTableBuilder,HudiReadOptions
from importlib import metadata
D=pathlib.Path(__file__).resolve().parent
def sha(p):return hashlib.file_digest(open(p,'rb'),'sha256').hexdigest()
def safe(root,n):
 p=pathlib.PurePosixPath(n)
 if p.is_absolute() or '..' in p.parts:raise ValueError('outside relative table scope')
 q=(root/pathlib.Path(*p.parts)).resolve();q.relative_to(root.resolve());return q
source=[]
for p in sorted(pathlib.Path('/tmp/zs-resume/studies/2042/data').glob('*/manifest.json')):
 x=json.loads(p.read_text())
 for arm in ('parent','target'):
  for f in x[arm]['files']:
   raw=pathlib.Path(f['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==f['sha256']
   source.append(dict(id=f'p{len(source):04d}',cohort=x['pair'],arm=arm,path=f['path'],sha256=f['sha256'],size=len(raw),rev=1,state='original'))
assert len(source)==1070
source=source[::3][:340]
fields=list(source[0])
def reader(root):return HudiTableBuilder.from_base_uri(str(root)).build()
def opts(ts=None,ro=False):
 o=HudiReadOptions(projection=fields,hudi_options={'hoodie.read.use.read_optimized.mode':'true'} if ro else None)
 return o.with_as_of_timestamp(ts) if ts else o
def read(root,ts=None,ro=False):return pa.Table.from_batches(reader(root).read(opts(ts,ro))).select(fields).sort_by('id').to_pylist()
def files(root,ts=None):
 slices=reader(root).get_file_slices(opts(ts));data={};desc=[]
 for sl in slices:
  b=sl.base_file_relative_path() if sl.base_file_name else None
  logs=sl.log_files_relative_paths()
  if b:
   p=safe(root,b);assert p.is_file()
   data[b]=dict(bytes=p.stat().st_size,sha256=sha(p),kind='base')
  for n in logs:
   p=safe(root,n);assert p.is_file()
   data[n]=dict(bytes=p.stat().st_size,sha256=sha(p),kind='log')
  desc.append(dict(file_id=sl.file_id,partition=sl.partition_path,instant=sl.creation_instant_time,base=b,logs=logs))
 return data,desc
def copy_scope(root,dest,data):
 if dest.exists():shutil.rmtree(dest)
 dest.mkdir()
 # Conservative metadata closure: copy every actual .hoodie file.
 # It includes future metadata for historical as-of experiments.
 shutil.copytree(root/'.hoodie',dest/'.hoodie')
 for n,v in data.items():
  p=safe(root,n);assert sha(p)==v['sha256']
  q=safe(dest,n);q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(p,q)
  assert sha(q)==v['sha256']
results={}
for kind in ('cow','mor'):
 root=D/f'table-{kind}';restored=D/f'restored-{kind}';captured=D/f'captured-{kind}'
 if root.exists():shutil.rmtree(root)
 if restored.exists():shutil.rmtree(restored)
 restored.mkdir()
 if captured.exists():shutil.rmtree(captured)
 captured.mkdir()
 table=HudiTable.create(str(root),record_key='id',partition_by='cohort',ordering_fields='rev',table_type=kind,table_name='source_inventory')
 expected={};phases=[]
 def record(name,result):
  ts=result.requested_time
  assert ts
  want=sorted(expected.values(),key=lambda r:r['id'])
  got=read(root)
  assert got==want,(kind,name,len(got),len(want))
  data,slices=files(root)
  capture=captured/name;copy_scope(root,capture,data)
  caprows=read(capture,ts);assert caprows==want,(kind,name,'captured exact snapshot')
  phases.append(dict(name=name,requested=ts,completion=result.completion_time,rows=want,files=data,slices=slices,captured_equal=True))
  print('actual',kind,name,'requested',ts,'complete',result.completion_time,'rows',len(got),'base',sum(v['kind']=='base' for v in data.values()),'log',sum(v['kind']=='log' for v in data.values()),'bytes',sum(v['bytes'] for v in data.values()))
 first=source[:170];result=table.append(pa.Table.from_pylist(first));expected.update((r['id'],r) for r in first);record('append1',result)
 second=source[170:];result=table.append(pa.Table.from_pylist(second));expected.update((r['id'],r) for r in second);record('append2',result)
 updates=[dict(r,rev=2,state='updated') for r in first[:30]]
 result=table.upsert(pa.Table.from_pylist(updates));expected.update((r['id'],r) for r in updates);record('update',result)
 gone=[r['id'] for r in first[30:43]]
 predicate='id IN ('+','.join("'"+x+"'" for x in gone)+')'
 result=table.delete(predicate)
 for k in gone:del expected[k]
 record('delete',result)
 pre=phases[-1]
 if kind=='mor':
  assert any(v['kind']=='log' for v in pre['files'].values()),'actual MOR log slice absent'
  # Read-optimized is explicitly base-only: do not equate with snapshot.
  ro=read(root,ro=True);print('actual MOR read-optimized rows',len(ro),'equals snapshot',ro==pre['rows'])
  pre['read_optimized_rows']=len(ro);pre['read_optimized_equal']=ro==pre['rows']
  result=table.compact();assert result.requested_time;record('compact',result)
  assert phases[-1]['rows']==pre['rows']
 # Re-open final original and cross-check historical as-of rows and physical slices.
 t=reader(root);timeline=t.get_timeline()
 commits=timeline.get_completed_commits()+timeline.get_completed_deltacommits()+timeline.get_completed_replacecommits()
 completed=[dict(requested=x.timestamp,action=x.action,state=x.state) for x in sorted(commits,key=lambda x:x.timestamp)]
 assert {p['requested'] for p in phases}<=set(x['requested'] for x in completed)
 meta_files=[p for p in (root/'.hoodie').rglob('*') if p.is_file()]
 metadata_bytes=sum(p.stat().st_size for p in meta_files)
 print('actual',kind,'metadata files',len(meta_files),'bytes',metadata_bytes,'completed',completed)
 for phase in phases:
  ts=phase['requested'];assert read(root,ts)==phase['rows']
  data,slices=files(root,ts)
  old=phase['files']
  changed=[dict(path=n,at_capture=old[n],later=data[n]) for n in sorted(old.keys()&data.keys()) if old[n]!=data[n]]
  phase['later_as_of_files']=data
  phase['later_as_of_slices']=slices
  phase['physical_drift']=dict(changed=changed,added=sorted(data.keys()-old.keys()),removed=sorted(old.keys()-data.keys()))
  print('actual as-of physical drift',kind,phase['name'],'same-path-changed',len(changed),'added',len(phase['physical_drift']['added']),'removed',len(phase['physical_drift']['removed']))
  # Old MOR logical snapshot can refer to a log file whose bytes appended
  # after the original capture. Do not confuse current as-of closure
  # with the immutable physical capture or assert equal file hashes.
  cap=captured/phase['name'];assert read(cap,ts)==phase['rows']

  dest=restored/phase['name'];copy_scope(root,dest,data)
  try:
   got=read(dest,ts)
   phase['restore_equal']=got==phase['rows']
   phase['restore_rows']=len(got)
  except Exception as e:
   phase['restore_equal']=False;phase['restore_error']=type(e).__name__+': '+str(e)
  print('actual restore',kind,phase['name'],phase['restore_equal'],phase.get('restore_rows'),phase.get('restore_error','')[:180])
 assert phases[-1]['restore_equal'],'latest conservative metadata + selected slice closure failed'
 if kind=='mor':
  p=restored/'delete-base-only'
  base={n:v for n,v in pre['files'].items() if v['kind']=='base'}
  copy_scope(captured/'delete',p,base)
  try:equal=read(p,pre['requested'])==pre['rows'];error=None
  except Exception as e:equal=False;error=type(e).__name__+': '+str(e)
  print('actual MOR omit logs normal snapshot equal',equal,'error',str(error)[:160])
  pre['omitted_logs_equal']=equal;pre['omitted_logs_error']=error
  assert not equal,'MOR negative control did not distinguish log closure'
 results[kind]=dict(phases=phases,completed=completed,metadata_files=len(meta_files),metadata_bytes=metadata_bytes)
 archive=D/f'actual-hudi-{kind}.zip'
 with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED) as z:
  for p in sorted(root.rglob('*')):
   if p.is_file():z.write(p,p.relative_to(root).as_posix())
 results[kind]['archive']=dict(bytes=archive.stat().st_size,sha256=sha(archive))
 # Preserve the original in-time captured metadata/data bytes across
 # phases in a content-addressed fixture archive; no production format.
 capmap={};unique={};logical=0
 for phase in phases:
  cap=captured/phase['name'];captured_files={}
  for q in sorted(cap.rglob('*')):
   if q.is_file():
    dig=sha(q);n=q.stat().st_size;logical+=n
    captured_files[q.relative_to(cap).as_posix()]=dict(sha256=dig,bytes=n)
    unique.setdefault(dig,q)
  capmap[phase['name']]=dict(requested=phase['requested'],files=captured_files)
 caparc=D/f'actual-hudi-captured-{kind}.zip'
 with zipfile.ZipFile(caparc,'w',zipfile.ZIP_DEFLATED) as z:
  z.writestr('manifest.json',json.dumps(capmap,sort_keys=True,separators=(',',':')))
  for dig,q in sorted(unique.items()):z.write(q,'blob/'+dig)
 results[kind]['captured_archive']=dict(bytes=caparc.stat().st_size,sha256=sha(caparc),logical_file_bytes=logical,unique_blob_bytes=sum(q.stat().st_size for q in unique.values()),paths=sum(len(x['files']) for x in capmap.values()),unique_blobs=len(unique))
 for phase in phases:
  original=phase.pop('rows');phase['row_count']=len(original)
  phase['row_sha256']=hashlib.sha256(json.dumps(original,sort_keys=True,separators=(',',':')).encode()).hexdigest()
 print('actual captured archive',kind,results[kind]['captured_archive'])

 print('actual archive',kind,results[kind]['archive'])
(D/'RESULTS.json').write_text(json.dumps(dict(producer=metadata.version('hudi'),pyarrow=pa.__version__,tables=results),indent=2,sort_keys=True))
