"""Compare metadata marginal bytes for equivalent full explicit tracking vs reused immutable leaf."""
import sys,pathlib,json,hashlib,copy
import pyarrow as pa,pyarrow.parquet as pq
pa.set_cpu_count(2);pa.set_io_thread_count(2)
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3751'))
from reference import decode
root=pathlib.Path(sys.argv[1]);output=pathlib.Path(sys.argv[2])
def sha(x):return hashlib.sha256(x).hexdigest()
receipt=json.load(open(sys.argv[3]))
for r in receipt['physical']:
 b=(root/r['location']).read_bytes();assert len(b)==r['size'] and sha(b)==r['sha']
leaf=pq.read_table(root/receipt['leaf']['location']);oldroot=pq.read_table(root/receipt['root1']['location']);newroot=pq.read_table(root/receipt['root2']['location'])
physical=leaf.to_pylist();r=newroot.to_pylist();ref=r[0]
deleted=set(decode(ref['tracking']['deleted_positions']));replaced=set(decode(ref['tracking']['replaced_positions']));hidden=set(decode(ref['manifest_info']['dv']));assert deleted.isdisjoint(replaced) and deleted|replaced==hidden
explicit=[];rid=ref['tracking']['first_row_id']
for i,f in enumerate(physical):
 x=copy.deepcopy(f);t=x['tracking'];t['first_row_id']=rid;t['sequence_number']=1;t['file_sequence_number']=1
 t['status']=2 if i in deleted else 3 if i in replaced else 0
 if i in hidden:t['snapshot_id']=1002
 explicit.append(x);rid+=x['record_count']
explicit.extend(copy.deepcopy(r[1:]))
table=pa.Table.from_pylist(explicit,schema=newroot.schema);pq.write_table(table,output,compression='zstd',row_group_size=128,version='2.6',write_statistics=True)
def scan_explicit(rows):
 live={};dead={};repl={}
 for e in rows:
  k=e['location'];t=e['tracking'];status=t['status']
  assert t['first_row_id'] is not None and t['sequence_number'] is not None and t['file_sequence_number'] is not None
  if status in (2,3):
   dest=dead if status==2 else repl;assert k not in dest;dest[k]=t['first_row_id'];continue
  assert k not in live;live[k]=e
 return live,dead,repl
l,d,p=scan_explicit(pq.read_table(output).to_pylist())
# Compare live root reconstructed by original selected-leaf plan plus modified rows.
expected={};rd={};rp={};rid=ref['tracking']['first_row_id']
for i,e in enumerate(physical):
 if i in deleted:rd[e['location']]=rid
 elif i in replaced:rp[e['location']]=rid
 else:expected[e['location']]=(rid,e['record_count'],None,1,1)
 rid+=e['record_count']
for e in r[1:]:
 t=e['tracking'];expected[e['location']]=(t['first_row_id'],e['record_count'],e['column_files'],t['sequence_number'],t['file_sequence_number'])
assert d==rd and p==rp
assert {k:(e['tracking']['first_row_id'],e['record_count'],e['column_files'],e['tracking']['sequence_number'],e['tracking']['file_sequence_number']) for k,e in l.items()}==expected
rows=[]
for k,e in l.items():
 vals=pq.read_table(root/k).to_pylist();assert len(vals)==e['record_count']
 if e['column_files']:
  col=e['column_files'][0];assert col['field_ids']==[4];marks=pq.read_table(root/col['location'])['changed'].to_pylist()
  assert len(marks)==len(vals)
  for v,mark in zip(vals,marks):v['changed']=mark
 first=e['tracking']['first_row_id'];rows.extend([first+i,v['source_path'],v['line_no'],v['line_sha'].hex(),v['changed']]for i,v in enumerate(vals))
rows.sort();semantic=sha(json.dumps(rows,separators=(',',':')).encode());assert semantic==receipt['new_sha']
print(json.dumps(dict(physical_entries=len(physical),old_root_bytes=receipt['root1']['size'],selected_reused_root_bytes=receipt['root2']['size'],explicit_root_bytes=output.stat().st_size,explicit_root_sha=sha(output.read_bytes()),explicit_entries=len(explicit),selected_root_entries=len(r),leaf_bytes=receipt['leaf']['size'],live_files=len(l),deleted_files=len(d),replaced_files=len(p),live_rows=len(rows),semantic_sha=semantic),sort_keys=True,indent=2))
