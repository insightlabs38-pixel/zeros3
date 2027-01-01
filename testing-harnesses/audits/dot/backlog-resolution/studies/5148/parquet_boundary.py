"""Actual Parquet page materialization of Arrow ListView child sharing."""
import gzip,hashlib,json,pathlib,random
import pyarrow as pa,pyarrow.parquet as pq
R=pathlib.Path(__file__).resolve().parents[2];source=R/'studies/4979/out/events.jsonl.gz'
assert hashlib.sha256(source.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
events=[json.loads(l) for l in gzip.open(source,'rt')];events.sort(key=lambda x:(x['key'],x['t'],x['id']));assert len(events)==21559
T=pa.struct([('id',pa.binary(32)),('t',pa.int64()),('v',pa.int64()),('filename',pa.string())])
vals=[dict(id=bytes.fromhex(e['id']),t=e['t'],v=e['v'],filename=e['filename']) for e in events];child=pa.array(vals,type=T)
groups=[];i=0
while i<len(events):
 j=i+1
 while j<len(events) and events[j]['key']==events[i]['key']:j+=1
 groups.append((i,j));i=j
for w,stride,profile in [(64,64,'ordered'),(64,16,'overlapping'),(64,8,'shuffled')]:
 rows=[(i,min(w,b-i)) for a,b in groups for i in range(a,b,stride)]
 if profile=='shuffled':random.Random(5148+w+stride).shuffle(rows)
 expected=[vals[lo:lo+n] for lo,n in rows]
 a=pa.ListViewArray.from_arrays(pa.array([lo for lo,n in rows],type=pa.int32()),pa.array([n for lo,n in rows],type=pa.int32()),child)
 b=pa.array(expected,type=pa.list_(T))
 assert a.to_pylist()==b.to_pylist()==expected
 N=sum(n for lo,n in rows)
 for name,c in [('ordinary',b),('view',a)]:
  for schema in (True,False):
   dst=pa.BufferOutputStream()
   pq.write_table(pa.table({'x':c}),dst,compression='zstd',row_group_size=1024,store_schema=schema)
   buf=dst.getvalue();p=pq.ParquetFile(pa.BufferReader(buf));arr=p.read()['x']
   assert arr.to_pylist()==expected
   counts=[sum(p.metadata.row_group(j).column(k).num_values for j in range(p.metadata.num_row_groups)) for k in range(p.metadata.num_columns)]
   assert counts==[N]*4
   physical_children=sum(len(x.values) for x in arr.chunks)
   assert physical_children==N
   print(json.dumps(dict(profile=profile,layout=name,store_arrow_schema=schema,parents=len(rows),logical_children=N,input_child_values=len(c.values),decoded_child_values=physical_children,physical_leaf_values=counts,decoded_type=str(arr.type),parquet_bytes=len(buf)),sort_keys=True),flush=True)
