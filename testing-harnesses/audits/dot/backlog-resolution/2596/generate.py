import pathlib,json,hashlib,struct,blosc2,pyarrow as pa
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-batch-arrow2596');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
r=next(x for x in json.loads((p.parent/'2514/fresh.json').read_text()) if x['name']=='parquet-arrow')
sources=[('parquet-old',pathlib.Path(r['old']['path']),False),('parquet-new',pathlib.Path(r['new']['path']),False)]
lines=pathlib.Path('/tmp/zs-base235/zeros3.go').read_text().splitlines()[120000:120577]
vals=pa.StructArray.from_arrays([pa.array(list(range(len(lines)))),pa.array(lines),pa.array([[len(x),len(x.strip()),i%11] for i,x in enumerate(lines)],type=pa.list_(pa.int32()))],names=['ordinal','source','stats'])
dictvals=pa.StructArray.from_arrays([pa.array([x.strip()[:20] for x in lines]).dictionary_encode(),pa.array(list(range(len(lines))))],names=['symbol','ordinal'])
for name,arr,sparse in [('go-struct',vals,True),('go-dictionary',dictvals,False)]:
 path=d/name;a=blosc2.BatchArray(items_per_block=19,serializer='arrow',urlpath=str(path),mode='w',contiguous=not sparse,cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6))
 for i in range(0,len(arr),151):a.append(arr.slice(i,151))
 del a;sources.append((name,path,sparse))
rows=[]
for name,path,sparse in sources:
 a=blosc2.open(str(path),mode='r',deserialize='safe');schema=a.schunk.meta['batcharray']['arrow_schema'];eos=b'\xff'*4+b'\0'*4
 selected=[];expected=[];pieces=[];types=set();rowCount=0;sourceBytes=0
 for j in range(len(a)):
  ch=a.schunk.get_chunk(j);nb=struct.unpack_from('<I',ch,8)[0]
  for k in range(nb):
   b=a.schunk.get_vlblock(j,k);assert b.startswith(schema) and b.endswith(eos)
   reader=pa.ipc.MessageReader.open_stream(pa.py_buffer(b));ms=[str(m.type)for m in reader];types.update(ms)
   tab=pa.ipc.open_stream(pa.py_buffer(b)).read_all();expected.extend(tab.to_pylist());rowCount+=tab.num_rows
   selected.append(dict(chunk=j,block=k,sha=sha(b),bytes=len(b),rows=tab.num_rows));sourceBytes+=len(b);pieces.append(b[len(schema):-8])
 files={}
 if sparse:
  for f in path.rglob('*'):
   if f.is_file():raw=f.read_bytes();files[f.relative_to(path).as_posix()]=dict(bytes=len(raw),sha=sha(raw))
 else:raw=path.read_bytes();files[path.name]=dict(bytes=len(raw),sha=sha(raw))
 dest=d/(name+'.arrow');result=schema+b''.join(pieces)+eos
 # Only schema + record-batch streams are directly qualified. Dictionary
 # streams are legitimate external inputs but require independent state logic.
 supported=types=={'schema','record batch'}
 if supported:
  dest.write_bytes(result);tab=pa.ipc.open_stream(pa.py_buffer(result)).read_all();assert tab.to_pylist()==expected and tab.num_rows==rowCount
 print(name,'actual blocks',len(selected),'rows',rowCount,'schema',len(schema),'message types',sorted(types),'raw streams',sourceBytes,'merged',len(result),'qualified',supported)
 rows.append(dict(name=name,path=str(path),sparse=sparse,files=files,selected=selected,schemaSHA=sha(schema),schemaBytes=len(schema),rows=rowCount,sourceBytes=sourceBytes,mergedBytes=len(result),mergedSHA=sha(result),supported=supported,types=sorted(types)))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
