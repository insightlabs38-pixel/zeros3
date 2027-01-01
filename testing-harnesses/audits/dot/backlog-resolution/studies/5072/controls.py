from pathlib import Path
import json,hashlib,datetime
import pyarrow as pa,pyarrow.parquet as pq
from importlib.util import spec_from_file_location,module_from_spec
# Load the pure reference functions without executing another full fixture scan.
p=Path(__file__).with_name('reference.py');src=p.read_text().split("for c in (sys.argv[1:]",1)[0];g={'__file__':str(p)};exec(compile(src,str(p),'exec'),g)
root=g['root'];project=g['project'];ids=g['schemaids']
out=Path('/tmp/zs-impala5072-controls');out.mkdir(exist_ok=True)
case=root/'test_complex_default'
meta=json.loads((case/'metadata/v4.metadata.json').read_text());f=meta['schemas'][-1]['fields'][1]
source=next(p for p in case.rglob('*.parquet') if 'e8bd1d55' in p.name)
t=pq.ParquetFile(source).read();j=t['j'].chunk(0);pf=t.schema.field('j');cf=pf.type.field('f2')
# Source-derived projection with a genuine nonnull parent and a control null
# parent; child f1 is physically omitted but still part of target schema.
a=pa.StructArray.from_arrays([pa.array([j[0].as_py()['f2'],j[0].as_py()['f2']],type=cf.type)],fields=[cf],mask=pa.array([False,True]))
schema=pa.schema([pa.field('j',a.type,metadata=pf.metadata)])
q=pa.Table.from_arrays([a],schema=schema);dest=out/'nested_missing.parquet';pq.write_table(q,dest,row_group_size=1)
r=pq.ParquetFile(dest).read();results=[project(f,ids(r.schema),row,{}) for row in r.to_pylist()]
assert results==[{'f1':-1,'f2':'hello'},None]
print(json.dumps(dict(case='source-derived nested child absent',source=str(source.relative_to(root)),physical_bytes=dest.stat().st_size,sha256=hashlib.sha256(dest.read_bytes()).hexdigest(),results=results),sort_keys=True))
case=root/'test_default_part';m=json.loads((case/'metadata/v6.metadata.json').read_text());f=m['schemas'][-1]['fields'][1]
for marker,expected in [('160d8949',None),('154f9db4',10)]:
 source=next(p for p in case.rglob('*.parquet') if marker in p.name and ('-00002' in p.name if expected is not None else True))
 t=pq.ParquetFile(source).read();assert t['j'][0].as_py()==expected
 dest=out/(marker+'.parquet');pq.write_table(t.select(['i']),dest)
 r=pq.ParquetFile(dest).read();row=r.to_pylist()[0]
 got=project(f,ids(r.schema),row,{2:expected})
 assert got==expected and project(f,ids(r.schema),row,{})==-1
 print(json.dumps(dict(case='source-derived partition value precedence',source=str(source.relative_to(root)),partition=expected,missing_partition_default=-1,actual=got,sha256=hashlib.sha256(dest.read_bytes()).hexdigest()),sort_keys=True))
# Preserved completed earlier exact output; enforce previously omitted explicit
# expected test for the already scanned default fixture, no rerun.
r=Path(__file__).with_name('out')/'reference.jsonl'
a=[json.loads(line) for line in r.read_text().splitlines()]
x=next(z for z in a if z['case']=='iceberg_v3_default_value' and z['schema']==1)
assert x['rows']==[{'i':1,'j':-1},{'i':2,'j':2}]
print('actual default fixture explicit expected assertion0')
