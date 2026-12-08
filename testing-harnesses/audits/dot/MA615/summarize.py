from pathlib import Path
import re,sys,statistics
print('pin\tobjects\tarm\tmetric\tbase\talias\tnative\talias/base\tnative/base\tnative/alias')
for p in sorted(Path(sys.argv[1]).glob('pin-*')):
 if not p.is_dir():continue
 vals={}
 for arm in ('base','alias','native'):
  t=(p/(arm+'.log')).read_text()
  assert t.count('\nPASS\n')==1
  vals[arm]=[dict(re.findall(r'(\w+)=(\w+)',l.split('MA615 ',1)[1])) for l in t.splitlines() if 'MA615 n=' in l]
  assert len(vals[arm])==18
 for n in [512,4096]:
  for kind in ('loose','arrival','stripe'):
   for k in ('cpuNS','allocB'):
    a=[]
    for arm in ('base','alias','native'):
     y=[int(d[k]) for d in vals[arm] if d['n']==str(n) and d['kind']==kind and int(d['reads'])==n*int(d['marks'])/8]
     assert len(y)==3
     a.append(statistics.median(y))
    b,s,c=a
    print(f'{p.name}\t{n}\t{kind}\t{k}\t{b}\t{s}\t{c}\t{s/b:.4f}\t{c/b:.4f}\t{c/s:.4f}')
