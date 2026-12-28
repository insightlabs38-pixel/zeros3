import pathlib,json,hashlib
base=pathlib.Path('/tmp/zs-resume/studies')
old=json.loads((base/'2562/fixtures.json').read_text())
for f in sorted(pathlib.Path('/workspace/scratch/59970b1bf780/zs-java-n5-native2581').glob('lane-*/external.json')):
 new=json.loads(f.read_text());assert len(old)==len(new)
 equal=sum(hashlib.sha256(pathlib.Path(b['Path']).read_bytes()).hexdigest()==a['sha'] for a,b in zip(old,new))
 print(f.parent.name,'byte identical complete original Java stream and original N5 header',equal,'/',len(old))
