import pathlib,json,numpy as np,hashlib,re
p=pathlib.Path(__file__).parent;count=0
for lane in ('panel','race'):
 paths=re.findall(r'actual streamed native NPY run (\S+)',(p/'out'/f'{lane}.txt').read_text());assert len(paths)==1
 for q in json.loads((pathlib.Path(paths[0])/'external.json').read_text()):
  a=np.load(q['Path'],allow_pickle=False)
  assert list(a.shape)==q['Shape'] and a.dtype.str==q['Dtype'] and hashlib.sha256(a.tobytes()).hexdigest()==q['SHA'];count+=1
print('actual streamed native NPY output independently reopened',count)
