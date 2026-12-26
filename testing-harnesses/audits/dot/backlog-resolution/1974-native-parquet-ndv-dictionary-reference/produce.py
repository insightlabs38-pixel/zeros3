import pyarrow as pa,pyarrow.parquet as pq,pathlib,json,hashlib,struct
d=pathlib.Path(__file__).parent/"data";base=pathlib.Path('/tmp/zs-resume/studies');rows=[]
for n in ['stable-edit','actual-major']:
 p=base/'1936/data'/f'{n}-old.parquet';t=pq.read_table(p)
 for codec in ['snappy','zstd','gzip']:
  for dictionary in [False,True]:
   name=f'{n}-{codec}-dict{int(dictionary)}';out=d/(name+'.parquet')
   pq.write_table(t,out,compression=codec,use_dictionary=dictionary,data_page_version='2.0' if dictionary else '1.0',row_group_size=1270,data_page_size=4096)
   for c in ['line','size']:
    vals=t[c].to_pylist();vals=[struct.pack('<i',x) if isinstance(x,int) else x for x in vals];b=b''.join(struct.pack('<I',len(x))+x for x in vals if x is not None)
    q=d/(name+'-'+c+'.bin');q.write_bytes(b);rows.append(dict(name=name,field=c,kind='int' if c=='size' else 'binary',rows=len(vals),nulls=sum(x is None for x in vals),empty=sum(x==b'' for x in vals),sha=hashlib.sha256(out.read_bytes()).hexdigest(),stream_sha=hashlib.sha256(b).hexdigest()))
p=base/'1926/data/paths-sha16-shuffled-v2.parquet';t=pq.read_table(p)
for dictionary in [False,True]:
 name=f'fixed16-dict{int(dictionary)}';out=d/(name+'.parquet');pq.write_table(t,out,compression='zstd',use_dictionary=dictionary,data_page_version='2.0',row_group_size=1024)
 vals=t['value'].to_pylist();b=b''.join(struct.pack('<I',len(x))+x for x in vals if x is not None);(d/(name+'-value.bin')).write_bytes(b)
 rows.append(dict(name=name,field='value',kind='fixed',rows=len(vals),nulls=sum(x is None for x in vals),empty=0,sha=hashlib.sha256(out.read_bytes()).hexdigest(),stream_sha=hashlib.sha256(b).hexdigest()))
# A real Arrow DictionaryArray with intentionally unused binary values, nulls and empty bytes.
arr=pa.DictionaryArray.from_arrays(pa.array([0,2,None,0,2,4,4,None]*512,type=pa.int32()),pa.array([b'alpha',b'unused1',b'\x00\xff',b'unused2',b'']))
t=pa.Table.from_arrays([arr],names=['value']);name='unused-dictionary';out=d/(name+'.parquet');pq.write_table(t,out,compression='snappy',use_dictionary=True,data_page_version='2.0')
vals=arr.to_pylist();b=b''.join(struct.pack('<I',len(x))+x for x in vals if x is not None);(d/(name+'-value.bin')).write_bytes(b);rows.append(dict(name=name,field='value',kind='binary',rows=len(vals),nulls=sum(x is None for x in vals),empty=sum(x==b'' for x in vals),sha=hashlib.sha256(out.read_bytes()).hexdigest(),stream_sha=hashlib.sha256(b).hexdigest()))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n');print(len(rows),"independent actual derived Parquet cells")
