from pathlib import Path
import pyarrow.parquet as pq,pyarrow as pa,hashlib,json,sys,numpy as np
src=Path(sys.argv[1]);out=Path(sys.argv[2]);changed=Path(sys.argv[3])
for phase in range(3):
 for name in ('owid.parquet','owid-mirror.parquet','go.parquet'):
  isgo=name.startswith('go')
  file=src/('go-zstd.parquet' if isgo else 'owid-zstd.parquet')
  if name=='owid.parquet' and phase>0:file=changed
  cols=['path','bytes'] if isgo else ['iso_code','positive_rate' if phase==2 else 'new_cases']
  p=pq.ParquetFile(file)
  expected=(p.read(columns=cols) if isgo else p.read_row_groups([0,1],columns=cols)).combine_chunks()
  target=out/f'{phase}-{name}';actual=pq.read_table(target).combine_chunks()
  expected=expected.select(cols);actual=actual.select(cols)
  assert expected.num_rows==actual.num_rows
  for c in cols:
   a,b=expected[c].combine_chunks(),actual[c].combine_chunks()
   assert a.type==b.type and a.is_valid().equals(b.is_valid())
   if pa.types.is_floating(a.type):
    assert a.fill_null(0).to_numpy(zero_copy_only=False).view(np.uint64).tobytes()==b.fill_null(0).to_numpy(zero_copy_only=False).view(np.uint64).tobytes()
   else:assert a.equals(b)
  print(json.dumps(dict(phase=phase,file=name,source_sha=hashlib.sha256(file.read_bytes()).hexdigest(),rows=actual.num_rows,bytes=target.stat().st_size,sha=hashlib.sha256(target.read_bytes()).hexdigest(),exact=True),sort_keys=True))
