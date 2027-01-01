import hashlib,json,pathlib,sys
import pyarrow.parquet as pq,numpy as np
ref=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
n=0
for l in ref.read_text().splitlines():
 x=json.loads(l)
 if x['kind']!='actual':continue
 p=out/x['delete_file'];q=pq.read_table(p)
 assert q.num_rows==x['deleted'] and set(q['file_path'].to_pylist())<= {x['file_path']}
 a=np.asarray(q['pos'].to_numpy(),dtype='<i8')
 assert hashlib.sha256(a.tobytes()).hexdigest()==x['pos_sha']
 print(json.dumps(dict(file=p.name,bytes=p.stat().st_size,sha=hashlib.sha256(p.read_bytes()).hexdigest(),pos_sha=x['pos_sha'],rows=q.num_rows),sort_keys=True),flush=True);n+=1
assert n==11
