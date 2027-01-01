import pathlib,json,gzip,sys,hashlib
import pyarrow.ipc as ipc
root=pathlib.Path(sys.argv[1]);source=pathlib.Path(sys.argv[2]);lines=[]
with gzip.open(source,'rb') as f:
 for i in range(128):lines.append(f.readline().rstrip(b'\n').decode())
for name,start in [('first',0),('second',17),('cli',0)]:
 p=root/(name+'.arrow');r=ipc.open_stream(p);schema=r.schema;assert len(schema.metadata[b'zeros3.commitment'])==64;rows=[]
 for b in r:b.validate(full=True);rows+=b.to_pylist()
 assert len(rows)==17
 for i,x in enumerate(rows,start):
  assert x['id']==i and x['payload']==lines[i]
  assert x['__zs_state_3']==i%3
  assert x['note']==('note' if i%3==2 else None)
 print(json.dumps(dict(name=name,start=start,rows=17,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),root=schema.metadata[b'zeros3.commitment'].decode(),exact=True)))
assert (root/'first.arrow').read_bytes()==(root/'cli.arrow').read_bytes()
