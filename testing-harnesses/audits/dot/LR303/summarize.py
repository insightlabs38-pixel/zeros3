import pathlib,statistics,sys
root=pathlib.Path(sys.argv[1])
print('affinity\tshape\tlengths\tqueries\tarm\tmedian_cpu_ns\tsetup_alloc_B\tchecksum')
for p in sorted(root.glob('pin-*.log')):
 d={}; builds={}; rows=p.read_text().splitlines()
 assert rows[0].startswith('LR303 boundary exact'),p
 for l in rows[1:]:
  x=dict(w.split('=',1) for w in l.split()[1:])
  if 'build' in x:builds[x['shape'],x['lengths'],x['build']]=int(x['allocB']);continue
  k=x['shape'],x['lengths'],x['queries']
  d.setdefault(k,{}).setdefault(x['arm'],[]).append(x)
 assert len(d)==60
 for k,arms in sorted(d.items()):
  assert set(arms)=={'old','selected','stem','radix','interval'} and all(len(v)==2 for v in arms.values())
  exact={r['exact'] for v in arms.values() for r in v}
  assert len(exact)==1
  for a,v in sorted(arms.items()):
   print(p.stem,*k,a,int(statistics.median(int(r['cpuNS']) for r in v)),builds.get((*k[:2],a),'-'),next(iter(exact)),sep='\t')
