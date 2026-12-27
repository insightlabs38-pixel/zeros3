import pathlib,json,hashlib
import pyarrow as pa
from hudi import HudiTableBuilder,HudiReadOptions
D=pathlib.Path(__file__).resolve().parent
r=json.loads((D.parent/'2076'/'RESULTS.json').read_text())
fields=['id','cohort','arm','path','sha256','size','rev','state']
for kind,t in r['tables'].items():
 target=t['phases'][-1]
 for i,p in enumerate(t['phases'][:-1]):
  dest=D/'restored'/kind/f'base-{i}'
  op=HudiReadOptions(projection=fields).with_as_of_timestamp(target['requested'])
  rows=pa.Table.from_batches(HudiTableBuilder.from_base_uri(str(dest)).build().read(op)).select(fields).sort_by('id').to_pylist()
  dig=hashlib.sha256(json.dumps(rows,sort_keys=True,separators=(',',':')).encode()).hexdigest()
  assert len(rows)==target['row_count'] and dig==target['row_sha256']
  print('actual native imported Hudi',kind,p['name'],'target',target['name'],'rows',len(rows))
