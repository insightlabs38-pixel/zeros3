import pathlib,json,hashlib,shutil,urllib.parse,os,zipfile
import pyarrow as pa
import pyarrow.parquet as pq
from deltalake import DeltaTable,write_deltalake
import deltalake
D=pathlib.Path(__file__).resolve().parent
root=D/'table';exports=D/'exports'
for p in [root,exports]:
 if p.exists():shutil.rmtree(p)
exports.mkdir()
rows=[]
for p in sorted(pathlib.Path('/tmp/zs-resume/studies/2042/data').glob('*/manifest.json')):
 m=json.loads(p.read_text())
 # Genuine previously Git-verified upstream file identities; partition
 # spelling contains slash/space/percent as an explicit path control.
 cohort={'curl-curl-22d979400a':'curl/vquic','curl-curl-69a224d6b4':'curl vdns%data','golang-tools-ce308a945d':'golang tools'}.get(m['pair'],m['pair'])
 for arm in ('parent','target'):
  for f in m[arm]['files']:
   b=pathlib.Path(f['file']).read_bytes()
   assert hashlib.sha256(b).hexdigest()==f['sha256']
   rows.append(dict(row_id=len(rows),cohort=cohort,arm=arm,path=f['path'],blob=f['blob'],sha256=f['sha256'],size=len(b)))
assert len(rows)==1070
def arrow(a,extra=False):
 t=pa.Table.from_pylist(a)
 if extra:t=t.append_column('extension',pa.array([pathlib.PurePosixPath(x['path']).suffix for x in a],type=pa.string()))
 return t
write_deltalake(str(root),arrow(rows[:400]),mode='overwrite',partition_by=['cohort'])
write_deltalake(str(root),arrow(rows[400:800]),mode='append')
write_deltalake(str(root),arrow(rows[800:],True),mode='append',schema_mode='merge')
dt=DeltaTable(str(root));assert dt.version()==2
dt.create_checkpoint()
dt.delete('row_id < 50')
dt=DeltaTable(str(root));before=dt.version()
metrics=dt.optimize.compact()
dt=DeltaTable(str(root));latest=dt.version()
assert latest>before,(before,latest,metrics)
dt.create_checkpoint()
log=root/'_delta_log'
def sha(p):return hashlib.file_digest(open(p,'rb'),'sha256').hexdigest()
def local_name(raw):
 u=urllib.parse.urlsplit(raw)
 # This reference only supports relative URI paths inside the table.
 if u.scheme or u.netloc or u.query or u.fragment:raise ValueError('external/file URI outside local closure scope')
 x=urllib.parse.unquote(u.path,errors='strict')
 p=pathlib.PurePosixPath(x)
 if not x or p.is_absolute() or any(k in ('..','.') for k in p.parts) or '\\' in x:raise ValueError('path outside relative closure scope')
 q=(root/pathlib.Path(*p.parts)).resolve()
 q.relative_to(root.resolve())
 return q.relative_to(root.resolve()).as_posix()
def actual_names(t,base):
 r=[]
 for raw in t.file_uris():
  u=urllib.parse.urlsplit(raw)
  p=pathlib.Path(urllib.parse.unquote(u.path) if u.scheme=='file' else raw).resolve()
  r.append(p.relative_to(base.resolve()).as_posix())
 return sorted(r)
state={};metadata=protocol=None;history=[];false_actions=0
for version in range(latest+1):
 p=log/f'{version:020d}.json'
 if not p.is_file():raise ValueError('missing JSON prefix: checkpoint replay is separate scope')
 actions=[json.loads(l) for l in p.read_text().splitlines() if l.strip()]
 adds={};removes=set()
 for a in actions:
  if 'protocol' in a:
   protocol=a['protocol']
   if protocol['minReaderVersion']!=1 or protocol.get('readerFeatures'):raise ValueError('unsupported reader feature in initial reference')
  if 'metaData' in a:
   metadata=a['metaData']
   if metadata.get('configuration',{}).get('delta.columnMapping.mode','none')!='none':raise ValueError('column mapping requires another reader')
  if 'add' in a:
   q=a['add'];name=local_name(q['path'])
   if q.get('deletionVector') is not None:raise ValueError('DV identity requires separate reconciliation')
   if not q['dataChange']:false_actions+=1
   if name in adds:raise ValueError('duplicate logical add key')
   adds[name]=q
  elif 'remove' in a:
   q=a['remove'];name=local_name(q['path'])
   if q.get('deletionVector') is not None:raise ValueError('DV identity requires separate reconciliation')
   if not q['dataChange']:false_actions+=1
   if name in removes:raise ValueError('duplicate logical remove key')
   removes.add(name)
 # For simple scope we reject ambiguous same-key add/remove in one
 # version rather than infer ordering from newline order.
 if adds.keys()&removes:raise ValueError('same-key remove/add outside initial reference')
 if metadata is None or protocol is None:raise ValueError('missing state')
 for n in removes:state.pop(n,None)
 state.update(adds)
 independent=DeltaTable(str(root),version=version)
 assert sorted(state)==actual_names(independent,root),(version,sorted(state),actual_names(independent,root))
 selected={}
 for n,a in state.items():
  f=root/n
  assert f.is_file() and f.stat().st_size==a['size']
  selected[n]={'sha256':sha(f),'bytes':f.stat().st_size,'raw_path':a['path']}
 # Copy exact selected version closure, not arbitrary old history.
 dest=exports/f'v{version}';(dest/'_delta_log').mkdir(parents=True)
 for n in range(version+1):shutil.copyfile(log/f'{n:020d}.json',dest/'_delta_log'/f'{n:020d}.json')
 for n in selected:
  out=dest/n;out.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(root/n,out)
 restored=DeltaTable(str(dest),version=version)
 assert actual_names(restored,dest)==sorted(state)
 a=independent.to_pyarrow_table().sort_by('row_id');b=restored.to_pyarrow_table().sort_by('row_id')
 assert a.equals(b,check_metadata=True)
 history.append(dict(version=version,live_files=selected,log_sha256=sha(p),rows=a.num_rows,columns=a.column_names,adds=len(adds),removes=len(removes),metadata=metadata,protocol=protocol))
 print('version',version,'files',len(selected),'rows',a.num_rows,'adds',len(adds),'removes',len(removes),'data-bytes',sum(x['bytes'] for x in selected.values()),'log-bytes',sum((log/f'{n:020d}.json').stat().st_size for n in range(version+1)))
assert false_actions>0,'actual optimize did not produce dataChange=false'
# Actual producer checkpoints independently reproduce each checkpoint's live add closure.
checkpoints=[]
for p in sorted(log.glob('*.checkpoint.parquet')):
 version=int(p.name.split('.')[0]);a=pq.ParquetFile(p).read().to_pylist()
 names={local_name(q['add']['path']) for q in a if q.get('add') is not None}
 assert names==set(history[version]['live_files']), (version,len(names),len(history[version]['live_files']))
 checkpoints.append(dict(version=version,bytes=p.stat().st_size,sha256=sha(p),live_files=len(names)))
print('checkpoints',checkpoints,'false_dataChange_actions',false_actions)
# Multi-base incremental physical-content comparison, distinct from namespace path updates.
target=history[-1]
comparisons=[]
for b in history[:-1]:
 old=b['live_files'];new=target['live_files']
 diff={k:v for k,v in new.items() if k not in old or old[k]['sha256']!=v['sha256']}
 existing={v['sha256'] for v in old.values()}
 required={v['sha256']:v['bytes'] for v in diff.values() if v['sha256'] not in existing}
 tail=sum((log/f'{n:020d}.json').stat().st_size for n in range(b['version']+1,latest+1))
 comparisons.append(dict(base=b['version'],target=latest,new_paths=len(diff),removed_paths=len(set(old)-set(new)),new_unique_blobs=len(required),new_unique_bytes=sum(required.values()),log_tail_bytes=tail))
print('multi_base',comparisons)
res=dict(producer=deltalake.__version__,pyarrow=pa.__version__,rows_original=len(rows),latest=latest,history=history,checkpoints=checkpoints,false_actions=false_actions,multi_base=comparisons)
(D/'RESULTS.json').write_text(json.dumps(res,indent=2,sort_keys=True))
# Preserve actual producer log/data bytes including historical removed files.
with zipfile.ZipFile(D/'actual-delta-table.zip','w',zipfile.ZIP_DEFLATED) as z:
 for p in sorted(root.rglob('*')):
  if p.is_file():z.write(p,p.relative_to(root).as_posix())
print('actual archive bytes', (D/'actual-delta-table.zip').stat().st_size,'sha256',sha(D/'actual-delta-table.zip'))
