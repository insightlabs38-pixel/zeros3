import pathlib,json,numpy as np,hashlib,re
p=pathlib.Path(__file__).parent;n=0
for lane in ('panel','race'):
 logs=(p/'out'/f'{lane}.txt').read_text()
 paths=re.findall(r'actual public native B2ND external output run (\S+) \((\d+) representative arrays\)',logs)
 assert len(paths)==1,paths
 for path,count in paths:
  r=json.loads((pathlib.Path(path)/'external.json').read_text());assert len(r)==int(count)
  for q in r:
   a=np.load(q['Path'],allow_pickle=False)
   assert list(a.shape)==q['Shape'] and a.dtype.str==q['Dtype'] and hashlib.sha256(a.tobytes()).hexdigest()==q['SHA'],(lane,q,a.shape,a.dtype)
   n+=1
print('actual native API and CLI output independently reopened',n)
