from pathlib import Path
import re
root=Path(__file__).parent
raw={}
m={}
for l in (root/'raw/fixtures.log').read_text().splitlines():
 if not l.startswith('LRGIT fixture='):continue
 q=dict(x.split('=',1) for x in l.split()[1:])
 f,v,a=q['fixture'].split('-',2);raw[f,int(v),a]=int(q['bytes'])
assert len(raw)==18
for f in ('curl','nginx','jq'):
 for l in (root/'raw'/f'{f}.log').read_text().splitlines():
  if 'LRGIT family=' not in l: continue
  q=dict(x.split('=',1) for x in l.split('LRGIT ',1)[1].split())
  m[f,int(q['keep']),q['arm']]={k:int(q[k]) for k in ('cas','root','total','unique')}
assert len(m)==18
for f in ('curl','nginx','jq'):
 for n in range(1,4):
  a,b=(m[f,n,x] for x in ('ordinary','path-walk'))
  p,q=(sum(raw[f,j,x] for j in range(3-n,3)) for x in ('ordinary','path-walk'))
  print(f, n, f'raw {p}->{q} ({(q/p-1)*100:+.3f}%)',
       f'priced {a["total"]}->{b["total"]} ({(b["total"]/a["total"]-1)*100:+.3f}%)',
       f'objects {a["unique"]}->{b["unique"]}')
