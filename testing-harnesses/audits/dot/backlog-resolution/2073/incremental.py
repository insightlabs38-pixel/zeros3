import pathlib,json,hashlib,shutil,zipfile,urllib.parse
from deltalake import DeltaTable
D=pathlib.Path(__file__).resolve().parent
root=D/'table';summary=json.loads((D/'RESULTS.json').read_text())
H=summary['history'];target=H[-1];latest=target['version'];archive=D/'multi-base-closure.zip'
def digest(b):return hashlib.sha256(b).hexdigest()
def checked(root,name):
 p=pathlib.PurePosixPath(name)
 if p.is_absolute() or any(k=='..' for k in p.parts):raise ValueError('invalid relative name')
 q=(root/pathlib.Path(*p.parts)).resolve();q.relative_to(root.resolve());return q
def actual_names(t,base):
 names=[]
 for raw in t.file_uris():
  u=urllib.parse.urlsplit(raw);p=pathlib.Path(urllib.parse.unquote(u.path) if u.scheme=='file' else raw).resolve()
  names.append(p.relative_to(base.resolve()).as_posix())
 return sorted(names)
plans=[];union={};logs={}
for base in H[:-1]:
 old=base['live_files'];new=target['live_files']
 existing={v['sha256']:k for k,v in old.items()}
 changes={k:v for k,v in new.items() if k not in old or v['sha256']!=old[k]['sha256']}
 missing={v['sha256']:v['bytes'] for v in changes.values() if v['sha256'] not in existing}
 for k,v in changes.items():
  if v['sha256'] in missing:union[v['sha256']]=k
 delta=[]
 for i in range(base['version']+1,latest+1):
  name=f'{i:020d}.json';b=(root/'_delta_log'/name).read_bytes();logs[name]=dict(sha256=digest(b),bytes=len(b))
  delta.append(name)
 plans.append(dict(base=base['version'],target=latest,removed=sorted(set(old)-set(new)),changed=changes,required_sha=missing,logs=delta,base_files=old,target_files=new))
manifest=dict(format='local-delta-multi-base-reference-v1',target=latest,plans=plans,logs=logs,blobs={sha:target['live_files'][path]['bytes'] for sha,path in union.items()})
wire=json.dumps(manifest,sort_keys=True,separators=(',',':')).encode()
with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED) as z:
 def put(name,b):
  i=zipfile.ZipInfo(name,date_time=(1980,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 put('manifest.json',wire)
 for sha,path in sorted(union.items()):
  b=checked(root,path).read_bytes();assert digest(b)==sha;put('blob/'+sha,b)
 for name,meta in sorted(logs.items()):
  b=(root/'_delta_log'/name).read_bytes();assert digest(b)==meta['sha256'];put('log/'+name,b)
out=D/'incremental-restored'
if out.exists():shutil.rmtree(out)
out.mkdir();rows=[]
want=DeltaTable(str(root),version=latest).to_pyarrow_table().sort_by('row_id')
with zipfile.ZipFile(archive) as z:
 m=json.loads(z.read('manifest.json'));assert m==manifest
 for p in m['plans']:
  base=p['base'];src=D/'exports'/f'v{base}';stage=out/f'v{base}'
  shutil.copytree(src,stage)
  present={v['sha256']:k for k,v in p['base_files'].items()}
  cache={};used=set();remote_bytes=0;reused=0
  for k,v in sorted(p['changed'].items()):
   sha=v['sha256']
   if sha in present:
    b=checked(src,present[sha]).read_bytes();reused+=len(b)
   elif sha in cache:b=cache[sha]
   else:
    b=z.read('blob/'+sha);cache[sha]=b;remote_bytes+=len(b);used.add(sha)
   assert digest(b)==sha and len(b)==v['bytes']
   q=checked(stage,k);q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(b)
  for k in p['removed']:checked(stage,k).unlink()
  log_bytes=0
  for name in p['logs']:
   b=z.read('log/'+name);meta=m['logs'][name];assert digest(b)==meta['sha256'] and len(b)==meta['bytes'];log_bytes+=len(b)
   (stage/'_delta_log'/name).write_bytes(b)
  assert used==set(p['required_sha']) and remote_bytes==sum(p['required_sha'].values())
  for k,v in p['target_files'].items():
   b=checked(stage,k).read_bytes();assert digest(b)==v['sha256'] and len(b)==v['bytes']
  table=DeltaTable(str(stage),version=latest)
  assert actual_names(table,stage)==sorted(p['target_files'])
  got=table.to_pyarrow_table().sort_by('row_id');assert got.equals(want,check_metadata=True)
  rows.append(dict(base=base,target=latest,bytes_data=remote_bytes,bytes_log=log_bytes,reused_old_data_bytes=reused,rows=got.num_rows))
  print('actual incremental restored',rows[-1])
total_separate=sum(r['bytes_data']+r['bytes_log'] for r in rows)
shared_uncompressed=sum(m['blobs'].values())+sum(x['bytes'] for x in m['logs'].values())
report=dict(rows=rows,separate_data_log_bytes=total_separate,shared_unique_data_log_bytes=shared_uncompressed,manifest_bytes=len(wire),zip_bytes=archive.stat().st_size,zip_sha256=hashlib.file_digest(open(archive,'rb'),'sha256').hexdigest())
(D/'INCREMENTAL.json').write_text(json.dumps(report,indent=2,sort_keys=True));print(report)
