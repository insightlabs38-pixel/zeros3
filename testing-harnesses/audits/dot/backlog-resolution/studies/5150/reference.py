"""Actual Arrow IPC parent batch boundary: loss of cross-batch child sharing."""
import gzip,hashlib,json,pathlib,random
import pyarrow as pa,pyarrow.ipc as ipc
R=pathlib.Path(__file__).resolve().parents[2];source=R/'studies/4979/out/events.jsonl.gz'
assert hashlib.sha256(source.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
events=[json.loads(l) for l in gzip.open(source,'rt')];events.sort(key=lambda e:(e['key'],e['t'],e['id']));assert len(events)==21559
T=pa.struct([('id',pa.binary(32)),('t',pa.int64()),('v',pa.int64()),('filename',pa.string())])
vals=[dict(id=bytes.fromhex(e['id']),t=e['t'],v=e['v'],filename=e['filename']) for e in events];child=pa.array(vals,type=T)
groups=[];i=0
while i<len(events):
 j=i+1
 while j<len(events) and events[j]['key']==events[i]['key']:j+=1
 groups.append((i,j));i=j
assert len(groups)==16
for stride,profile in [(64,'disjoint'),(16,'ordered_overlap'),(8,'shuffled_overlap')]:
 rows=[(i,min(64,b-i)) for a,b in groups for i in range(a,b,stride)]
 if profile=='shuffled_overlap':random.Random(5148+64+stride).shuffle(rows)
 total=sum(n for lo,n in rows)
 union=len({i for lo,n in rows for i in range(lo,lo+n)})
 for batchsize in (16,64,256,1024,len(rows)):
  for sharing in (False,True):
   typ=pa.list_view(T) if sharing else pa.list_(T);schema=pa.schema([('x',typ)])
   buf=pa.BufferOutputStream();stored=0;counts=[];batch_ranges=[]
   with ipc.new_file(buf,schema,options=ipc.IpcWriteOptions(compression='zstd')) as w:
    for j in range(0,len(rows),batchsize):
     part=rows[j:j+batchsize]
     if sharing:
      used=sorted({k for lo,n in part for k in range(lo,lo+n)})
      pos={k:i for i,k in enumerate(used)}
      assert all(all(pos[lo+k]==pos[lo]+k for k in range(n)) for lo,n in part)
      arr=pa.ListViewArray.from_arrays(pa.array([pos[lo] for lo,n in part],type=pa.int32()),pa.array([n for lo,n in part],type=pa.int32()),child.take(pa.array(used,type=pa.int32())))
     else:
      flat=[k for lo,n in part for k in range(lo,lo+n)]
      offs=[0]
      for lo,n in part:offs.append(offs[-1]+n)
      arr=pa.ListArray.from_arrays(pa.array(offs,type=pa.int32()),child.take(pa.array(flat,type=pa.int32())))
     arr.validate(full=True);stored+=len(arr.values);counts.append(len(arr.values));batch_ranges.append((j,j+len(part)))
     w.write_batch(pa.record_batch([arr],schema=schema))
   b=buf.getvalue();f=ipc.open_file(b);assert f.num_record_batches==len(counts)
   got=0
   for j,(lo,hi) in enumerate(batch_ranges):
    arr=f.get_batch(j).column(0);assert arr.to_pylist()==[vals[a:a+n] for a,n in rows[lo:hi]]
    assert len(arr.values)==counts[j];got+=len(arr.values)
   assert got==stored
   if not sharing:assert stored==total
   if batchsize==len(rows) and sharing:assert stored==union
   # Selected parent windows require whole batch child array in an ordinary IPC page.
   selected=sorted(random.Random(901+stride).sample(range(len(rows)),min(32,len(rows))))
   touched=sorted({i//batchsize for i in selected})
   exact_selected=len({k for i in selected for k in range(rows[i][0],sum(rows[i]))})
   for i in selected:
    arr=f.get_batch(i//batchsize).column(0)
    assert arr[i%batchsize].as_py()==vals[rows[i][0]:sum(rows[i])]
   print(json.dumps(dict(profile=profile,batchsize=batchsize,sharing=sharing,parents=len(rows),batches=f.num_record_batches,logical_children=total,global_unique=union,stored_children=stored,ipc_zstd=len(b),selected_parents=len(selected),selected_unique_children=exact_selected,touched_batches=len(touched),touched_batch_children=sum(counts[i] for i in touched)),sort_keys=True),flush=True)
