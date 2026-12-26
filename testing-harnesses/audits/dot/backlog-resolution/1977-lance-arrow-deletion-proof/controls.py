import pyarrow as pa,pathlib,json
d=pathlib.Path(__file__).parent/'data'
for codec in [None,'lz4','zstd']:
 for n in [1,512,15000]:
  a=pa.array([i*2 for i in range(n)][::-1],type=pa.uint32())
  b=pa.record_batch([a],names=['position']);f=d/f'{codec}-{n}.arrow'
  with pa.ipc.new_file(str(f),b.schema,options=pa.ipc.IpcWriteOptions(compression=codec)) as w:w.write_batch(b)
  print(f.name,f.stat().st_size,n)
# Negative typed controls: duplicates, wrong type, null, multiple batches.
for name,a,multi in [('duplicate',pa.array([1,1],type=pa.uint32()),False),('wrongtype',pa.array([1,2],type=pa.int32()),False),('null',pa.array([1,None],type=pa.uint32()),False),('multi',pa.array([1,2],type=pa.uint32()),True)]:
 b=pa.record_batch([a],names=['position'])
 with pa.ipc.new_file(str(d/(name+'.arrow')),b.schema) as w:
  w.write_batch(b)
  if multi:w.write_batch(b)
