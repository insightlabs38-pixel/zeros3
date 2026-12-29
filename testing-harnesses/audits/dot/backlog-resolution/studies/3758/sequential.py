"""Independent physical root progression: cumulative DV vs current-snapshot masks."""
import sys,pathlib,json,copy,hashlib
import pyarrow as pa,pyarrow.parquet as pq
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3751'))
from reference import encode,decode
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
is_replay=len(sys.argv)>3 and sys.argv[3]=='replay';suffix='-replay' if is_replay else ''
paths=[base/('zs-v4-scale3757-'+x+suffix) for x in ('sparse','dense')]
receipts=[json.load(open('/tmp/zs-resume/studies/3757/out/'+x+suffix+'.json'))for x in ('sparse','dense')]
sha=lambda x:hashlib.sha256(x).hexdigest()
assert receipts[0]['leaf']==receipts[1]['leaf']
for path,m in zip(paths,receipts):
 for f in m['physical']:
  wire=(path/f['location']).read_bytes();assert len(wire)==f['size'] and sha(wire)==f['sha']
sparse=pq.read_table(paths[0]/receipts[0]['root2']['location']).to_pylist();dense_table=pq.read_table(paths[1]/receipts[1]['root2']['location']);dense=dense_table.to_pylist()
leaf=pq.read_table(paths[1]/receipts[1]['leaf']['location']).to_pylist()
def roles(row):
 t=row['tracking'];ds=set(decode(t['deleted_positions']));rs=set(decode(t['replaced_positions']));dv=set(decode(row['manifest_info']['dv']));assert ds.isdisjoint(rs);return ds,rs,dv
old_d,old_r,old_dv=roles(sparse[0]);new_d,new_r,new_dv=roles(dense[0]);assert old_d|old_r==old_dv and new_d|new_r==new_dv and old_d<=new_d and old_r<=new_r
d2=new_d-old_d;r2=new_r-old_r
assert len(d2)==28 and len(r2)==245 and len(old_dv)==12 and len(new_dv)==285
next_rows=copy.deepcopy(dense)
t=next_rows[0]['tracking'];t['modified_snapshot_id']=1003;t['deleted_positions']=encode(sorted(d2));t['replaced_positions']=encode(sorted(r2))
old_mod={e['location']:e for e in sparse[1:]}
for e in next_rows[1:]:
 k=e['location'];t=e['tracking']
 if k in old_mod:
  assert e==old_mod[k] # identical old column-file attachment/lineage
 else:t['modified_snapshot_id']=1003;t['sequence_number']=3
p=pa.Table.from_pylist(next_rows,schema=dense_table.schema)
pq.write_table(p,out,compression='zstd',row_group_size=128,version='2.6',write_statistics=True)
actual=pq.read_table(out).to_pylist()
D,R,DV=roles(actual[0]);assert D==d2 and R==r2 and DV==new_dv and (D|R).isdisjoint(old_dv)
assert len(D|R)==273
# Build live physical plan solely from final cumulative DV and distinct current events.
live={};first=0;events=[]
for i,e in enumerate(leaf):
 n=e['record_count']
 if i in D:events.append((i,'deleted'))
 if i in R:events.append((i,'replaced'))
 if i not in DV:live[e['location']]=(first,e)
 first+=n
old_modified=new_modified=0
for e in actual[1:]:
 t=e['tracking'];assert e['location'] not in live;live[e['location']]=(t['first_row_id'],e)
 if t['modified_snapshot_id']==1002:old_modified+=1;assert t['sequence_number']==2
 else:new_modified+=1;assert t['modified_snapshot_id']==1003 and t['sequence_number']==3
assert old_modified==8 and new_modified==245
# Last-change-only masking would resurrect old hidden positions; no payload materialization needed to show conflict.
bad_hidden=D|R;stale=set(range(len(leaf)))-bad_hidden
stale=stale & DV
assert stale==old_dv
reappearing=[leaf[i]['location']for i in stale]
assert len(set(reappearing)&set(old_mod))==8
rows=[]
for k,(rid,e) in live.items():
 data=pq.read_table(paths[1]/k).to_pylist();assert len(data)==e['record_count']
 if e['column_files']:
  c=e['column_files'][0];a=pq.read_table(paths[1]/c['location'])['changed'].to_pylist();assert len(a)==len(data)
  for q,mark in zip(data,a):q['changed']=mark
 rows.extend([rid+i,v['source_path'],v['line_no'],v['line_sha'].hex(),v['changed']]for i,v in enumerate(data))
rows.sort();digest=sha(json.dumps(rows,separators=(',',':')).encode());assert digest==receipts[1]['new_sha']
print(json.dumps(dict(root_size=out.stat().st_size,root_sha=sha(out.read_bytes()),old_hidden=len(old_dv),total_hidden=len(DV),current_deleted=len(D),current_replaced=len(R),old_modified=old_modified,new_modified=new_modified,live_files=len(live),live_rows=len(rows),semantic_sha=digest,last_masks_only_stale=len(stale),last_masks_only_duplicate_locations=len(set(reappearing)&set(old_mod))),sort_keys=True,indent=2))
