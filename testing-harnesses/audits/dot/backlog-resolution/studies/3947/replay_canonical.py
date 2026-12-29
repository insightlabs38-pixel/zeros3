"""Reproduce exact writer outputs from the frozen derived NOAA observation table."""
import sys,pathlib,json,hashlib
import pyarrow.parquet as pq
import experiment
p=pathlib.Path(__file__).resolve().parent
r=json.loads((p/'out/result.json').read_text())
f=p/'out/observations-derived.parquet'
expected=next(v for v in r['files']if v['group']==32768 and v['encoding']=='plain'and v['codec']=='zstd(3)')
assert hashlib.sha256(f.read_bytes()).hexdigest()==expected['sha']
t=pq.read_table(f);assert experiment.exact(t)==r['semantic']
experiment.input_table=lambda _: (t,r['pins'],r['station_rows'],r['date_order_sha'])
print(json.dumps(experiment.run(p,pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
