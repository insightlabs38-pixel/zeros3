import json,pathlib
out={}
for n,f in [(4096,pathlib.Path('studies/4198/out/result.json'))]+[(n,pathlib.Path(f'studies/4199/out/page-{n}.json')) for n in (16384,65536,262144)]:
 a=json.loads(f.read_text())['files'];out[n]=dict(files=len(a),pages=sum(q['pages'] for q in a),pageZstd=sum(q['pageZstd'] for q in a),directoryZstd=sum(q['dirZstd'] for q in a),total=sum(q['pageZstd']+q['dirZstd'] for q in a),queries=sum(q['sampled'] for q in a),decodedQueryBytes=sum(q['decodedQueryBytes'] for q in a))
print(json.dumps(out,indent=2))
