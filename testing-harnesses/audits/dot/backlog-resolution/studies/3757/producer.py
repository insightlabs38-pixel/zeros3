"""PyArrow physical v4-shaped subset, not an official Iceberg writer."""
import sys,pathlib,hashlib,json,difflib,struct
import pyarrow as pa,pyarrow.parquet as pq
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3751'))
from reference import encode,decode
pa.set_cpu_count(2);pa.set_io_thread_count(2)
root=pathlib.Path(sys.argv[1]);base=root/'zs-go126-3572/go/src';new=root/'zs-dot.xdz0Ui/toolchain/go/src'
case=sys.argv[2];assert case in ('sparse','dense');out=root/('zs-v4-scale3757-'+case+('-replay' if len(sys.argv)>3 and sys.argv[3]=='replay' else ''))
for p in ['data','columns','manifest']: (out/p).mkdir(parents=True,exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
def inventory(r):return {p.relative_to(r).as_posix():p for p in r.rglob('*.go') if p.is_file() and not p.is_symlink()}
a,b=inventory(base),inventory(new)
common=json.load(open('/tmp/zs-resume/studies/3744/out/manifest.json'))['documents']
old={d['path']:d['sha256'] for d in common if d['release'].startswith('go1.26.0')}
now={d['path']:d['sha256'] for d in common if d['release'].startswith('go1.27.0')}
actual_changed=sorted((p for p in old if old[p]!=now[p]),key=lambda p:sha(p.encode()))
assert len(actual_changed)==253
changed=actual_changed[:8] if case=='sparse' else actual_changed
all_removed=sorted((p for p in a.keys()-b.keys() if 512<=a[p].stat().st_size<=65536),key=lambda p:sha(p.encode()))[:32]
assert len(all_removed)==32
removed=all_removed[:4] if case=='sparse' else all_removed
paths=sorted(list(old)+all_removed,key=lambda p:sha(p.encode()))
assert len(paths)==1056
def field(name,typ,id,nullable=True):return pa.field(name,typ,nullable=nullable,metadata={b'PARQUET:field_id':str(id).encode()})
def schema(fields,meta=None):return pa.schema(fields,metadata=meta)
def tbl(rows,sch):return pa.Table.from_pylist(rows,schema=sch)
def write(path,rows,sch):
 full=out/path
 pq.write_table(tbl(rows,sch),full,compression='zstd',row_group_size=128,version='2.6',write_statistics=True)
 assert pq.read_table(full).to_pylist()==rows
 return dict(location=path,size=full.stat().st_size,sha=sha(full.read_bytes()))
data_schema=schema([field('source_path',pa.string(),1,False),field('line_no',pa.int64(),2,False),field('line_sha',pa.binary(32),3,False),field('changed',pa.bool_(),4,False)])
column_schema=schema([field('changed',pa.bool_(),4,False)])
T=pa.struct([field('status',pa.int32(),0,False),field('snapshot_id',pa.int64(),1),field('modified_snapshot_id',pa.int64(),5),field('sequence_number',pa.int64(),3),field('file_sequence_number',pa.int64(),4),field('first_row_id',pa.int64(),142),field('deleted_positions',pa.binary(),6),field('replaced_positions',pa.binary(),7)])
MI=pa.struct([field('format_version',pa.int32(),521,False),field('dv',pa.binary(),522)]+[field(k+'_files_count',pa.int32(),i,False)for k,i in [('added',504),('existing',505),('modified',525),('deleted',506),('replaced',523)]]+[field(k+'_rows_count',pa.int64(),i,False)for k,i in [('added',512),('existing',513),('modified',526),('deleted',514),('replaced',524)]]+[field('min_sequence_number',pa.int64(),516,False)])
CF=pa.struct([field('location',pa.string(),160,False),field('field_ids',pa.list_(field('element',pa.int32(),162,False)),161,False),field('file_format',pa.string(),163,False),field('file_size_in_bytes',pa.int64(),164,False)])
M=schema([field('content_type',pa.int32(),134,False),field('tracking',T,147,False),field('location',pa.string(),100,False),field('file_format',pa.string(),101,False),field('file_size_in_bytes',pa.int64(),104,False),field('record_count',pa.int64(),103,False),field('manifest_info',MI,150),field('column_files',pa.list_(field('element',CF,159,False)),158)],{b'schema-id':b'0',b'format-version':b'4'})
def tr(status,snap,modified,seq,file_seq,rowid,deleted=None,replaced=None):return dict(status=status,snapshot_id=snap,modified_snapshot_id=modified,sequence_number=seq,file_sequence_number=file_seq,first_row_id=rowid,deleted_positions=deleted,replaced_positions=replaced)
def file_entry(f,n,tracking,cols=None):return dict(content_type=0,tracking=tracking,location=f['location'],file_format='parquet',file_size_in_bytes=f['size'],record_count=n,manifest_info=None,column_files=cols)
base_entries=[];new_entries=[];refs=[];deletes=[];replaces=[];first=0;orig=[];expected=[]
for i,p in enumerate(paths):
 data=a[p].read_bytes();x=data.splitlines(keepends=True);n=len(x);assert n>0
 marks=[False]*n
 if p in changed:
  assert sha(data)==old[p] and sha(b[p].read_bytes())==now[p]
  y=b[p].read_bytes().splitlines(keepends=True)
  for op,start,end,_,_ in difflib.SequenceMatcher(None,x,y,autojunk=False).get_opcodes():
   if op in ('delete','replace'):marks[start:end]=[True]*(end-start)
   elif op=='insert':marks[min(n-1,start)]=True # actual old-line anchor for insertion, not deleted position
  assert any(marks)
 rows=[dict(source_path=p,line_no=j,line_sha=hashlib.sha256(v).digest(),changed=False) for j,v in enumerate(x)]
 f=write(f'data/{i:03}.parquet',rows,data_schema);refs.append(f)
 base_entries.append(file_entry(f,n,tr(1,1001,None,None,None,None)))
 for j,r in enumerate(rows):orig.append([first+j,p,j,r['line_sha'].hex(),False])
 if p in removed:deletes.append(i)
 else:
  if p in changed:
   replaces.append(i);c=write(f'columns/{i:03}.parquet',[dict(changed=v)for v in marks],column_schema);refs.append(c)
   new_entries.append(file_entry(f,n,tr(4,1001,1002,2,1,first),[dict(location=c['location'],field_ids=[4],file_format='parquet',file_size_in_bytes=c['size'])]))
  for j,r in enumerate(rows):expected.append([first+j,p,j,r['line_sha'].hex(),marks[j]])
 first+=n
assert len(deletes)==len(removed) and len(replaces)==len(changed) and not set(deletes)&set(replaces)
leaf=write('manifest/base-leaf.parquet',base_entries,M);refs.append(leaf)
def info(dv,delrows=0,reprows=0):
 # Keep explicit physical record count and logical tracking counts in this
 # reference; full upstream writer qualification is intentionally not claimed.
 counts=dict(added_files_count=len(base_entries)-len(deletes)-len(replaces) if dv else len(base_entries),existing_files_count=0,modified_files_count=0,deleted_files_count=len(deletes) if dv else 0,replaced_files_count=len(replaces) if dv else 0)
 rows=dict(added_rows_count=first-delrows-reprows,existing_rows_count=0,modified_rows_count=0,deleted_rows_count=delrows,replaced_rows_count=reprows)
 return dict(format_version=4,dv=dv,min_sequence_number=1,**counts,**rows)
def leaf_entry(track,mi):return dict(content_type=3,tracking=track,location=leaf['location'],file_format='parquet',file_size_in_bytes=leaf['size'],record_count=len(base_entries),manifest_info=mi,column_files=None)
r1=write('manifest/root-1.parquet',[leaf_entry(tr(1,1001,None,1,1,0),info(None))],M);refs.append(r1)
dv=encode(sorted(deletes+replaces));d=encode(sorted(deletes));r=encode(sorted(replaces))
r2=write('manifest/root-2.parquet',[leaf_entry(tr(4,1001,1002,1,1,0,d,r),info(dv,sum(base_entries[i]['record_count']for i in deletes),sum(base_entries[i]['record_count']for i in replaces)))]+new_entries,M);refs.append(r2)
# Independently plan from the physical Parquet root and leaf, not retained Python row objects.
def scan(rootname):
 results={};changes=[]
 for entry in pq.read_table(out/rootname).to_pylist():
  assert entry['file_size_in_bytes']==(out/entry['location']).stat().st_size
  if entry['content_type']==3:
   trk=entry['tracking'];dv=entry['manifest_info']['dv'];hidden=set(decode(dv)) if dv else set()
   ds=set(decode(trk['deleted_positions']))if trk['deleted_positions']else set();rs=set(decode(trk['replaced_positions']))if trk['replaced_positions']else set()
   assert not ds&rs and ds|rs==hidden
   leafs=pq.read_table(out/entry['location']).to_pylist();assert len(leafs)==entry['record_count']
   rid=trk['first_row_id']
   for pos,f in enumerate(leafs):
    n=f['record_count']
    if pos in hidden:changes.append((pos,'deleted'if pos in ds else 'replaced'));rid+=n;continue
    assert f['location'] not in results;results[f['location']]=(rid,f);rid+=n
  else:
   assert entry['content_type']==0 and entry['tracking']['status']==4 and entry['location'] not in results
   results[entry['location']]=(entry['tracking']['first_row_id'],entry)
 rows=[]
 for loc,(offset,e) in sorted(results.items()):
  data=pq.read_table(out/loc).to_pylist();assert len(data)==e['record_count']
  if e['column_files']:
   c=e['column_files'][0];assert c['field_ids']==[4] and c['file_size_in_bytes']==(out/c['location']).stat().st_size
   t=pq.read_table(out/c['location']);assert t.num_rows==len(data) and t.schema.field('changed').metadata[b'PARQUET:field_id']==b'4'
   for a,v in zip(data,t['changed'].to_pylist()):a['changed']=v
  rows.extend([offset+i,x['source_path'],x['line_no'],x['line_sha'].hex(),x['changed']]for i,x in enumerate(data))
 return sorted(rows),sorted(changes)
oldrows,c1=scan(r1['location']);newrows,c2=scan(r2['location']);assert oldrows==orig and newrows==expected and not c1 and c2==sorted([(i,'deleted')for i in deletes]+[(i,'replaced')for i in replaces])
result=dict(case=case,version=pa.__version__,physical=refs,old_rows=len(orig),live_rows=len(expected),changed_rows=sum(x[4]for x in expected),old_sha=sha(json.dumps(orig,separators=(',',':')).encode()),new_sha=sha(json.dumps(expected,separators=(',',':')).encode()),deleted=deletes,replaced=replaces,root1=r1,root2=r2,leaf=leaf,source_paths=paths,old_manifest_unchanged=sha((out/leaf['location']).read_bytes())==leaf['sha'])
print(json.dumps(result,sort_keys=True,indent=2))
