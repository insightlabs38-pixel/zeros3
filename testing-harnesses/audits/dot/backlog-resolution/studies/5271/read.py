from pathlib import Path
import json,importlib.util
spec=importlib.util.spec_from_file_location('c',Path('studies/5269/read.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
root=Path('/tmp/zs-cifti5271-restored');rows=[]
for x in json.load(open('studies/5271/out/producer.json')):
 r=m.read(root/x['label'],x);assert r['intent']==x['intent'];rows.append(r)
print(json.dumps(rows,indent=2,sort_keys=True))
