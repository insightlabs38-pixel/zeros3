import pathlib,json,hashlib,pyarrow as pa,numpy as np
from lance.file import LanceFileWriter,LanceFileReader
d=pathlib.Path(__file__).parent/'data';src=pathlib.Path('/tmp/zs-resume/studies/1939/data');rows=json.loads((src/'manifest.json').read_text());buf=src/'vectors.bin';out=[]
for group,ver,cap,rev in [('t5-zstd-base','2.2',65536,False),('t5-zstd-base','2.2',1048576,True),('t5-zstd-edit','2.2',65536,False),('t5-shard-edit','2.1',65536,False),('llama-raw','2.2',65536,False),('llama-raw','2.2',1048576,True)]:
 pieces=[]
 with buf.open('rb') as f:
  for r in rows:
   if r['group']!=group:continue
   f.seek(r['offset']);b=f.read(r['bytes']);assert hashlib.sha256(b).hexdigest()==r['sha256'];pieces.append(b)
 b=b''.join(pieces);a=np.frombuffer(b,dtype='<f4');assert len(a)%32==0 and np.isfinite(a).all();a=a.reshape((-1,32))
 # Real tensor values exactly, auxiliary row IDs are controlled. No synthetic embeddings or model inference.
 t=pa.table({'id':pa.array(np.arange(len(a),dtype=np.int64)),'value':pa.FixedSizeListArray.from_arrays(pa.array(a.ravel(),type=pa.float32()),32)})
 if rev:t=t.select(['value','id'])
 name=f'{group}-{ver}-{cap}-rev{int(rev)}';p=d/(name+'.lance')
 with LanceFileWriter(str(p),schema=t.schema,version=ver,max_page_bytes=cap,data_cache_bytes=cap*4) as w:
  for v in t.to_batches(max_chunksize=2048):w.write_batch(v)
 r=LanceFileReader(str(p));got=r.read_all().to_table().combine_chunks();assert got.equals(t)
 raw=got['value'].chunk(0).values.to_numpy(zero_copy_only=False).astype('<f4',copy=False).tobytes();assert raw==b
 blob=p.read_bytes();out.append(dict(name=name,group='t5' if 't5' in group else 'llama',source_group=group,source_sha256=hashlib.sha256(b).hexdigest(),sha256=hashlib.sha256(blob).hexdigest(),bytes=len(blob),rows=len(a),version=ver));print(out[-1],flush=True)
(d/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
