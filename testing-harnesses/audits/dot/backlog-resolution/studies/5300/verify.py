from pathlib import Path
import json,sys,importlib.util,subprocess,random
spec=importlib.util.spec_from_file_location('m',Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
root=Path(sys.argv[1]);sources=Path(sys.argv[2]);out=Path("studies/5300/out");rows=json.load(open(root/'native.json'));res=[];qp=root/'query.txt';qo=root/'query.out'
for x in rows:
 label=x['Label'];raw=(sources/(label+'.raw')).read_bytes();wire=Path(x['Path']).read_bytes();m.req(m.sha(raw)==x['PlainSHA']and m.sha(wire)==x['EncodedSHA'],'native identities');at,frames=m.parse(wire,raw,True);m.req(len(frames)==len(x['Frames'])and len(wire)-at==x['TableBytes'],'native frame table')
 for a,b in zip(frames,x['Frames']):m.req((a['csize'],a['usize'],a['sha256'])==(b['Compressed'],b['Decoded'],b['SHA']),'native frame exact')
 rng=random.Random(5288);queries=[]
 for k in range(32):
  n=min(len(raw),(4096,65536,17,8192)[k%4]);o=rng.randrange(len(raw)-n+1);queries.append((o,n))
 qp.write_text(''.join(f'{o} {n}\n'for o,n in queries));subprocess.run(['/tmp/zs-seekable5282','queries',x['Path'],str(qp),str(qo)],check=True);m.req(qo.read_bytes()==b''.join(raw[o:o+n]for o,n in queries),'official actual range')
 if label=='photo-r2'and x['Mode']=='cdc':(out/'representative-native-photo-r2-cdc.zst').write_bytes(wire)
 x['Path']=Path(x['Path']).name;x['official_queries']=len(queries);x['official_query_concat_sha']=m.sha(qo.read_bytes());res.append(x)
print(json.dumps(res,indent=2,sort_keys=True))
