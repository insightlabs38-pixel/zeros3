import pathlib,json,sys,hashlib
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
r=pathlib.Path(__file__).resolve().parents[2];src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);positions=pathlib.Path(sys.argv[3])
refs={(x['family'],x['label']):x for x in (json.loads(l) for l in (r/'studies/5043/out/reference.jsonl').read_text().splitlines()) if x['kind']=='actual'}
for family,labels,cols in [('owid',['country-in','not-in'],['iso_code','new_cases']),('go',['range','boolean-and'],['path','bytes','todo','lines'])]:
 source=pq.read_table(src/(family+'-zstd.parquet'),columns=cols);seen=set()
 for phase,label in enumerate(labels):
  x=refs[(family,label)];p=positions/x['delete_file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['delete_sha']
  seen.update(pq.read_table(p,columns=['pos'])['pos'].to_pylist())
  keep=np.ones(source.num_rows,dtype=np.bool_);keep[list(seen)]=False
  expected=source.filter(pa.array(keep)).combine_chunks()
  path=out/f'{family}-{phase}.parquet';actual=pq.read_table(path).combine_chunks().select(cols)
  assert expected.column_names==actual.column_names and expected.num_rows==actual.num_rows
  for name in cols:
   a=expected[name].combine_chunks();b=actual[name].combine_chunks()
   assert a.type==b.type and a.is_valid().equals(b.is_valid()),name
   if pa.types.is_floating(a.type):
    assert a.fill_null(0).to_numpy(zero_copy_only=False).view(np.uint64).tobytes()==b.fill_null(0).to_numpy(zero_copy_only=False).view(np.uint64).tobytes(),name
   else:assert a.equals(b),name
  print(json.dumps(dict(family=family,phase=phase,rows=actual.num_rows,deleted=len(seen),sha=hashlib.sha256(path.read_bytes()).hexdigest(),exact=True),sort_keys=True))
