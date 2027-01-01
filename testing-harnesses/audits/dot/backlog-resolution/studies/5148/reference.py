"""Exact source-derived overlapping nested lists versus shared child ListView.
No production change; memory/IPC bytes are not native CAS/physical I/O."""
import gzip, hashlib, json, random, time, pathlib, struct
import pyarrow as pa, pyarrow.ipc as ipc, pyarrow.compute as pc, pyarrow.parquet as pq
R=pathlib.Path(__file__).resolve().parents[2]
source=R/'studies/4979/out/events.jsonl.gz'
assert hashlib.sha256(source.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
events=[json.loads(s) for s in gzip.open(source,'rt')]; assert len(events)==21559
events.sort(key=lambda e:(e['key'],e['t'],e['id']))
T=pa.struct([('id',pa.binary(32)),('t',pa.int64()),('v',pa.int64()),('filename',pa.string())])
vals=[dict(id=bytes.fromhex(e['id']),t=e['t'],v=e['v'],filename=e['filename']) for e in events]
groups=[]
i=0
while i<len(events):
 j=i+1
 while j<len(events) and events[j]['key']==events[i]['key']:j+=1
 groups.append((i,j));i=j
child=pa.array(vals,type=T); assert child.validate(full=True) is None
def make_rows(width,stride,profile):
 rows=[]
 for a,b in groups:
  for lo in range(a,b,stride):
   rows.append((lo,min(width,b-lo),0))
   if profile=='sparse':break
 # Explicit controls separate absence, null and empty; null/missing may not expose physical payload.
 rows.extend([(0,0,1),(0,0,2),(len(vals),0,0)])
 if profile=='shuffled':
  random.Random(5148+width+stride).shuffle(rows)
 return rows
def normalized(rows):
 # compact union of covered source indices, independent from output order
 used=sorted({i for lo,n,s in rows if not s for i in range(lo,lo+n)})
 pos={i:k for k,i in enumerate(used)}
 assert all(not n or all(pos[lo+x]==pos[lo]+x for x in range(n)) for lo,n,s in rows)
 off=[pos[lo] if n else 0 for lo,n,s in rows]
 return used,off
def encode(a, states,codec):
 buf=pa.BufferOutputStream()
 schema=pa.schema([('list',a.type),('state',pa.int8())])
 with ipc.new_file(buf,schema,options=ipc.IpcWriteOptions(compression=codec)) as w:
  w.write_batch(pa.record_batch([a,states],schema=schema))
 return buf.getvalue()
def oracle(rows,a):
 state=a.to_pylist()
 assert len(state)==len(rows)
 h=hashlib.sha256(); n=0
 for (lo,k,s),got in zip(rows,state):
  want=None if s else vals[lo:lo+k]
  assert got==want
  h.update(struct.pack('<BI',s,k));n+=k
  if want:
   for e in want:
    f=e['filename'].encode();h.update(e['id']);h.update(struct.pack('<qqI',e['t'],e['v'],len(f)));h.update(f)
 return h.hexdigest(),n
def run(width,stride,profile):
 rows=make_rows(width,stride,profile)
 used,off=normalized(rows)
 lengths=[n for lo,n,s in rows]
 states=pa.array([s for lo,n,s in rows],type=pa.int8())
 mask=pa.array([bool(s) for lo,n,s in rows])
 idx=[]; offsets=[0]
 for lo,n,s in rows:
  if not s:idx.extend(range(lo,lo+n))
  offsets.append(len(idx))
 old=pa.ListArray.from_arrays(pa.array(offsets,type=pa.int32()),child.take(pa.array(idx,type=pa.int32())),mask=mask)
 view=pa.ListViewArray.from_arrays(pa.array(off,type=pa.int32()),pa.array(lengths,type=pa.int32()),child.take(pa.array(used,type=pa.int32())),mask=mask)
 old.validate(full=True);view.validate(full=True)
 oh,n=oracle(rows,old);vh,vn=oracle(rows,view);assert (oh,n)==(vh,vn)
 # Compare actual logical flatten, independent take and recast to conventional list.
 assert pc.list_flatten(old).equals(pc.list_flatten(view))
 out=dict(width=width,stride=stride,profile=profile,parents=len(rows),logical_children=n,unique_children=len(used),hash=oh,old_nbytes=old.nbytes,view_nbytes=view.nbytes)
 for codec in (None,'zstd'):
  for label,a in [('list',old),('view',view)]:
   ts=time.perf_counter_ns(); b=encode(a,states,codec); elapsed=time.perf_counter_ns()-ts
   read=ipc.open_file(b).get_batch(0)
   assert read.column(1).equals(states)
   got=read.column(0)
   got.validate(full=True);assert oracle(rows,got)==(oh,n)
   assert len(got.values)==len(a.values)
   out[f'{label}_{codec or "none"}']=dict(bytes=len(b),child_values=len(got.values),encode_ns=elapsed)
 print(json.dumps(out,sort_keys=True),flush=True)
for w in (16,64,256):
 for stride,profile in ((w,'ordered'),(max(1,w//4),'ordered'),(max(1,w//8),'shuffled'),(w,'sparse')):
  run(w,stride,profile)
# Explicit Arrow file boundary and canonical materialization. Parquet support must be
# established by actual writer/reader, not assumed from logical Arrow compatibility.
a=pa.ListViewArray.from_arrays(pa.array([2,0,3],type=pa.int32()),pa.array([2,2,0],type=pa.int32()),child.slice(0,4),mask=pa.array([False,False,True]))
try:
 b=pa.BufferOutputStream();pq.write_table(pa.table({'x':a}),b);got=pq.read_table(pa.BufferReader(b.getvalue()))['x'];assert got.to_pylist()==a.to_pylist()
 print(json.dumps(dict(parquet_listview='exact writer and reader',bytes=len(b.getvalue()))),flush=True)
except (pa.ArrowNotImplementedError,pa.ArrowInvalid) as e:
 print(json.dumps(dict(parquet_listview='not supported by this producer',error=str(e))),flush=True)
# Conventional list materialization provides exact compatibility fallback.
normal=pa.array(a.to_pylist(),type=pa.list_(T))
b=pa.BufferOutputStream();pq.write_table(pa.table({'x':normal}),b)
assert pq.read_table(pa.BufferReader(b.getvalue()))['x'].to_pylist()==a.to_pylist()
print(json.dumps(dict(parquet_materialized='exact',bytes=len(b.getvalue()),pyarrow=pa.__version__,source_rows=len(events),source_groups=len(groups))),flush=True)
