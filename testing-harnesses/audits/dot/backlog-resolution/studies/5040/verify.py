import pathlib,sys,json,hashlib
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
def ident(tab):
 # IPC may preserve unspecified bytes below nulls and use different alignment
 # padding. Hash validity and only live physical values with deterministic lengths.
 tab=tab.combine_chunks();h=hashlib.sha256();h.update(tab.schema.serialize().to_pybytes())
 for name in tab.column_names:
  a=tab[name].combine_chunks();valid=a.is_valid().to_numpy(zero_copy_only=False)
  h.update(valid.astype(np.uint8).tobytes());typ=a.type
  if pa.types.is_floating(typ) or pa.types.is_integer(typ):
   v=a.fill_null(0).to_numpy(zero_copy_only=False)
   dt=np.dtype(v.dtype).newbyteorder('<');h.update(v.astype(dt,copy=False).tobytes())
  elif pa.types.is_boolean(typ):
   h.update(a.fill_null(False).to_numpy(zero_copy_only=False).astype(np.uint8).tobytes())
  else:
   for v in a.to_pylist():
    b=b'' if v is None else v.encode() if isinstance(v,str) else v
    h.update(len(b).to_bytes(8,'little'));h.update(b)
 return h.hexdigest()
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
files=sorted(out.glob('*.parquet'));assert len(files)==96,len(files)
for p in files:
 stem,mode,codec=p.stem.rsplit('-',2);source=src/(stem+'.parquet');a=pq.ParquetFile(source);parts=[]
 for g in range(a.num_row_groups):
  t=a.read_row_group(g);idx=np.arange(t.num_rows);mask={'scatter':idx%100!=0,'sparse':idx%10==0,'tiny':idx==0}[mode];parts.append(t.filter(pa.array(mask)))
 expected=pa.concat_tables(parts).combine_chunks();actual=pq.read_table(p).combine_chunks()
 assert actual.schema.equals(expected.schema) and actual.num_rows==expected.num_rows and ident(actual)==ident(expected),(p.name,actual.schema,expected.schema)
 print(json.dumps(dict(file=p.name,source=source.name,rows=actual.num_rows,bytes=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha=ident(actual)),sort_keys=True),flush=True)
