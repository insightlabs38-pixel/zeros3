import hashlib,json,pathlib,sys,time,os
import numpy as np,pyarrow as pa,pyarrow.csv as csv,pyarrow.parquet as pq
r=pathlib.Path(__file__).resolve().parents[2];tmp=pathlib.Path(sys.argv[1]);goroot=pathlib.Path(sys.argv[2])
meta=json.loads((r/'studies/5039/out/source.json').read_text())
p=tmp/'owid.csv';h=hashlib.sha256()
with p.open('rb') as f:
 while b:=f.read(1<<20):h.update(b)
assert h.hexdigest()==meta['sha256']
cols=['iso_code','continent','location','date','total_cases','new_cases','new_deaths','reproduction_rate','icu_patients','new_tests','positive_rate','total_vaccinations','population','excess_mortality']
types={x:pa.string() for x in cols[:4]};types.update({x:pa.float64() for x in cols[4:]})
owid=csv.read_csv(p,convert_options=csv.ConvertOptions(include_columns=cols,column_types=types,strings_can_be_null=True))
rows=[]
for path in sorted((goroot/'src').rglob('*.go')):
 if not path.is_file():continue
 b=path.read_bytes()
 first=next(iter(b.splitlines()),b'')
 rows.append((str(path.relative_to(goroot/'src')),len(b),b.count(b'\n'),hashlib.sha256(b).digest(),b'TODO' in b,first.decode('utf8','replace') if first else None))
go=pa.table({'path':pa.array([x[0] for x in rows],pa.string()),'bytes':pa.array([x[1] for x in rows],pa.int64()),'lines':pa.array([x[2] for x in rows],pa.int64()),'sha256':pa.array([x[3] for x in rows],pa.binary(32)),'todo':pa.array([x[4] for x in rows],pa.bool_()),'first_line':pa.array([x[5] for x in rows],pa.string())})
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
for family,table in [('owid',owid),('go',go)]:
 group=8192 if family=='owid' else 1024
 print(json.dumps(dict(kind='source_table',family=family,rows=table.num_rows,columns=table.num_columns,sha=ident(table),producer=pa.__version__,group=group),sort_keys=True),flush=True)
 # Native holdout uses first four groups and entire Go inventory, explicit source codec.
 native=table.slice(0,min(table.num_rows,group*4)) if family=='owid' else table
 for codec in ('SNAPPY','GZIP','ZSTD','NONE'):
  dest=tmp/(family+'-'+codec.lower()+'.parquet')
  pq.write_table(native,dest,row_group_size=group,use_dictionary=True,compression=codec,data_page_version='1.0',write_statistics=True,write_page_checksum=True)
  print(json.dumps(dict(kind='native_fixture',family=family,codec=codec,rows=native.num_rows,bytes=dest.stat().st_size,file=dest.name,sha=hashlib.sha256(dest.read_bytes()).hexdigest(),logical_sha=ident(native)),sort_keys=True),flush=True)
 for mode in ('one-percent-scatter','ten-percent-cluster','ten-percent-keep','one-per-group'):
  arr=np.arange(table.num_rows,dtype=np.int64);within=arr%group
  mask={'one-percent-scatter':arr%100!=0,'ten-percent-cluster':within>=group//10,'ten-percent-keep':arr%10==0,'one-per-group':within==0}[mode]
  selected=[]
  # Match original rewritten row-group boundaries, not coalesce output groups across old groups.
  for start in range(0,table.num_rows,group):
   t=table.slice(start,group);m=pa.array(mask[start:start+t.num_rows]);selected.append(t.filter(m))
  expected=pa.concat_tables(selected).combine_chunks();digest=ident(expected)
  for codec in ('NONE','SNAPPY','GZIP','ZSTD'):
   b=pa.BufferOutputStream();start=time.monotonic()
   with pq.ParquetWriter(b,table.schema,compression=codec,use_dictionary=False,data_page_version='1.0',write_statistics=False,write_page_checksum=False) as w:
    for t in selected:
     if t.num_rows:w.write_table(t)
   raw=b.getvalue();enc=time.monotonic()-start;start=time.monotonic();actual=pq.read_table(pa.BufferReader(raw)).combine_chunks();dec=time.monotonic()-start
   assert actual.schema.equals(expected.schema) and actual.num_rows==expected.num_rows and ident(actual)==digest,(family,mode,codec)
   print(json.dumps(dict(kind='rewrite_ref',family=family,mode=mode,codec=codec,rows=expected.num_rows,bytes=len(raw),sha=digest,encode_ms=round(enc*1000,3),decode_ms=round(dec*1000,3),groups=pq.ParquetFile(pa.BufferReader(raw)).metadata.num_row_groups),sort_keys=True),flush=True)
