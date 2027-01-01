import pathlib,sys,json,hashlib
import pyarrow.parquet as pq
p=pathlib.Path(sys.argv[1])
for l in pathlib.Path(sys.argv[2]).read_text().splitlines():
 x=json.loads(l);a=pq.read_table(p/x['file']);b=pq.read_table(p/('native-'+x['file']))
 assert len(a)==len(b)==x['rows'] and a['pos'].to_pylist()==b['pos'].to_pylist()
 assert ['replica/'+v for v in a['file_path'].to_pylist()]==b['file_path'].to_pylist()
 print(json.dumps(dict(profile=x['profile'],rows=len(b),native_sha=hashlib.sha256((p/('native-'+x['file'])).read_bytes()).hexdigest(),exact=True),sort_keys=True))
