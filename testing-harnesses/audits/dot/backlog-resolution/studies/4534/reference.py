"""Exact HDF5 VLEN semantic promotion into Arrow and Parquet; physical nil provenance retained."""
import pathlib,sys,json,hashlib,struct,io,math
import pyarrow as pa,pyarrow.ipc as ipc,pyarrow.parquet as pq
roots={4529:pathlib.Path(sys.argv[1]),4532:pathlib.Path(sys.argv[2])};out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for study,root in roots.items():
 physical=4530 if study==4529 else 4533
 refs=json.load(open(f'studies/{physical}/out/result.json'))['rows']
 for q,r in zip(json.load(open(f'studies/{study}/out/result.json'))['rows'],refs):
  original=(root/q['file']).read_bytes();assert sha(original)==q['fileSHA'];assert q['file']==r['file'];offsets=[0];values=[];nil=[];raw=b''
  for v,p in zip(q['values'],r['records']):
   z=bytes.fromhex(v['hex']);assert sha(z)==p['sha']==v['sha'];assert not z or original[p['offset']:p['offset']+len(z)]==z
   if q['mode']=='numeric':
    val=list(struct.unpack(('<' if q['endian']=='LE' else '>')+'H'*(len(z)//2),z));raw+=struct.pack('<'+'H'*len(val),*val);offsets.append(offsets[-1]+len(val));values.append(val)
   else:
    val=z.decode('utf-8');raw+=z;offsets.append(offsets[-1]+len(z));values.append(val)
   nil.append(p['heap']==0)
  offbuf=struct.pack('<'+'q'*len(offsets),*offsets)
  if q['mode']=='numeric':
   flat=pa.Array.from_buffers(pa.uint16(),offsets[-1],[None,pa.py_buffer(raw)])
   a=pa.LargeListArray.from_arrays(pa.array(offsets,pa.int64()),flat)
  else:a=pa.Array.from_buffers(pa.large_string(),len(values),[None,pa.py_buffer(offbuf),pa.py_buffer(raw)])
  assert a.to_pylist()==values and a.null_count==0
  # Distinguish original nil vs stored empty without silently changing either into an Arrow null.
  table=pa.table({'value':a,'hdf_nil_descriptor':pa.array(nil,pa.bool_())})
  name=f'{study}-{q["file"]}';files=[]
  for codec in ('none','zstd'):
   p=out/(name+f'-{codec}.arrow')
   with pa.OSFile(str(p),'wb') as f:
    with ipc.new_file(f,table.schema,options=ipc.IpcWriteOptions(compression=None if codec=='none' else codec)) as w:w.write_table(table,max_chunksize=128)
   with pa.memory_map(str(p),'r') as f:read=ipc.open_file(f).read_all()
   assert read.to_pydict()==table.to_pydict();files.append(dict(format='arrow-'+codec,bytes=p.stat().st_size,sha=sha(p.read_bytes())))
  for codec in ('NONE','zstd'):
   p=out/(name+f'-{codec}.parquet');pq.write_table(table,p,compression=codec,row_group_size=128,use_dictionary=False);pf=pq.ParquetFile(p);assert pf.read().to_pydict()==table.to_pydict()
   for j in range(pf.num_row_groups):
    got=pf.read_row_group(j).to_pydict();assert got==table.slice(j*128,128).to_pydict()
   files.append(dict(format='parquet-'+codec,bytes=p.stat().st_size,sha=sha(p.read_bytes()),rowGroups=pf.num_row_groups))
  # Deterministic semantic buffers, physically distinguish empty descriptors.
  nbitmap=bytes(sum((1<<(i%8)) for i in range(j,min(j+8,len(nil))) if nil[i]) for j in range(0,len(nil),8))
  rows.append(dict(study=study,file=q['file'],fileSHA=q['fileSHA'],mode=q['mode'],endian=q['endian'],rows=len(values),originalBytes=q['fileBytes'],descriptorBytes=q['descriptorBytes'],logicalBytes=len(raw),offsetBytes=len(offbuf),nilBitmapBytes=len(nbitmap),offsetSHA=sha(offbuf),valuesSHA=sha(raw),nilSHA=sha(nbitmap),nilCount=sum(nil),files=files))
print(json.dumps(dict(rows=rows,arrowVersion=pa.__version__,files=len(rows),rowCount=sum(r['rows'] for r in rows)),separators=(',',':')))
