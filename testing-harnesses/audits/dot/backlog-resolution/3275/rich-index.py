import pathlib,sys,struct,json,hashlib,base64,tempfile
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1])
s=pathlib.Path('studies/3270/delta-index.py').read_text();exec(s[s.index("s=pathlib.Path('studies/3250"):s.index('res=[]')])
res=[]
with tempfile.TemporaryDirectory(prefix='zs-pandasrich3275-',dir='/tmp')as t:
 t=pathlib.Path(t)
 for mode in ['collision','numeric']:
  p=root/(mode+'.parquet');f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();n=len(d);m=f.metadata.metadata;old=m[b'pandas'];original=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])))
  desc=json.loads(old)['index_columns'][0]
  for sel in [[0,2,5],[3,1]]:
   q=t/'projected.parquet';project(p,sel,q);expected=d.iloc[[k for i in sel for k in range(i*256,min((i+1)*256,n))]]
   name=desc['name'] if isinstance(desc['name'],str)and desc['name']and desc['name'] not in original.names else '__index_level_0__'
   assert name not in original.names
   obj=json.loads(old);obj['index_columns']=[name];obj['columns'].append(dict(name=desc['name'],field_name=name,pandas_type='int64',numpy_type='int64',metadata=None));new=json.dumps(obj,sort_keys=True,separators=(',',':')).encode()
   arrow=rewrite(extend_arrow(m[b'ARROW:schema'],name),old,new)
   observed,added,prefix,npages=addindex(q,name,[desc['start']+i*256*desc['step']for i in sel],desc['step'],{b'pandas':new,b'ARROW:schema':arrow})
   p2=t/'out.parquet';p2.write_bytes(observed);f2=pq.ParquetFile(p2,page_checksum_verification=True);got=f2.read().to_pandas();pd.testing.assert_frame_equal(got,expected,check_dtype=True)
   schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(arrow)));assert schema.equals(original.append(pa.field(name,pa.int64(),nullable=False)).with_metadata({**original.metadata,b'pandas':new}),check_metadata=True)
   res.append(dict(mode=mode,selected=sel,rows=len(expected),index_name=desc['name'],physical_name=name,original_fields=len(original),added_index_bytes=added,preserved_prefix=prefix,bytes=len(observed),sha=sha(observed),full_pandas_dtype_exact=True,original_arrow_schema_exact=True))
print(json.dumps(res,indent=2))
