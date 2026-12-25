import pathlib,sys,hashlib,json,importlib.util
p=pathlib.Path(__file__).resolve().parent;src=p.parent/'tagged1027-study';spec=importlib.util.spec_from_file_location('opaque_oracle',src/'oracle.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
result=[]
for f in sorted((src/'corpus').glob('*.ulg')):
 b=f.read_bytes();g=m.groups(b);assert g
 raw,order,keys,streams,*_=g
 paths=[]
 for i,x in enumerate([raw,order]+streams):
  f1=p/'streams'/f'{f.name}-{i:03d}.bin';f1.write_bytes(x);paths.append(dict(file=f1.name,sha256=hashlib.sha256(x).hexdigest(),length=len(x)))
 result.append(dict(source=f.name,sha256=hashlib.sha256(b).hexdigest(),length=len(b),keys=keys,streams=paths))
(p/'geometry.json').write_text(json.dumps(result,indent=2)+'\n')
print(len(result),'complete source fixtures; arrays',sum(len(r['streams']) for r in result))
