import pathlib,sys
d=pathlib.Path(sys.argv[1])
def parse(arm):
 p=d/f'spill-{arm}.log'
 s=p.read_text()
 assert s.strip().endswith('PASS'),p
 rows={}
 for l in s.splitlines():
  if 'MA628 work=' not in l: continue
  x=dict(kv.split('=',1) for kv in l.split('MA628 ',1)[1].split())
  t=x['work'],x['target']
  assert t not in rows,(p,t)
  assert x['skip']=='0',(p,t)
  if t[0] != 'compliant':
   assert int(x['fixed'])>0,(p,t)
  rows[t]=x
 assert len(rows)==9,p
 return rows
names=('report','fileSet','before','after','moveDirty','final','whole','removed','writtenB')
base,alias,candidate=[parse(arm) for arm in ('base','alias','native')]
print('work\ttarget\t'+'\t'.join(names))
for k,x in sorted(base.items()):
 if any(y[k][f]!=x[f] for y in (alias,candidate) for f in names):
  for f in names:print(k,f,x[f],alias[k][f],candidate[k][f],file=sys.stderr)
  raise AssertionError(f'physical parity failed at {k}')
 print(*k,*(x[f] for f in names),sep='\t')
