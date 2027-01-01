import hashlib,importlib.util,json,pathlib,random,subprocess,sys
spec=importlib.util.spec_from_file_location('m',pathlib.Path('studies/5282/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
out=pathlib.Path(sys.argv[1]);sources=pathlib.Path(sys.argv[2]);rows=json.loads((out/'reuse.json').read_bytes())
for r in rows:
 raw=(sources/(r['Label']+'.raw')).read_bytes();path=out/(r['Label']+'-file-reuse.zst');wire=path.read_bytes()
 assert hashlib.sha256(wire).hexdigest()==r['EncodedSHA']
 at,frames=m.parse(wire,raw,True);assert len(frames)==r["Frames"]
 rng=random.Random(5302);queries=[]
 for k in range(32):
  n=min(len(raw),(4096,65536,17,8192)[k%4]);o=rng.randrange(len(raw)-n+1);queries.append((o,n))
 p=out/'query.txt';q=out/'query.out';p.write_text(''.join(f'{o} {n}\n' for o,n in queries))
 subprocess.run(['/tmp/zs-seekable5282','queries',str(path),str(p),str(q)],check=True)
 assert q.read_bytes()==b''.join(raw[o:o+n] for o,n in queries);r['official_queries']=len(queries);r['official_concat_sha']=hashlib.sha256(q.read_bytes()).hexdigest()
print(json.dumps(rows,indent=2))
