import pathlib,statistics,re,sys
p=pathlib.Path(sys.argv[1])
print('cpu\tshape\tarm\tmedian_cpu_ns\tmedian_wall_ns\tmedian_alloc_b\treport\tfiles')
par={}
for pin in sorted(p.glob('pin-*')):
 assert set(f.stem for f in pin.glob('*.log'))=={'base','alias','native'}
 for f in sorted(pin.glob('*.log')):
  data=f.read_text()
  assert data.strip().endswith('PASS'),f
  rows={}
  for s,j,c,w,a,r,k in re.findall(r'MA631 shape=(\S+) sample=(\d+) cpuNS=(\d+) wallNS=(\d+) allocB=(\d+) report=(\w+) fileSet=(\w+)',data):
   assert (r,k)==par.setdefault(s,(r,k)),(pin,f,s)
   rows.setdefault(s,[]).append(tuple(map(int,(j,c,w,a))))
  for s,vs in sorted(rows.items()):
   assert sorted(x[0] for x in vs)==list(range(2 if s=='authority' else 5)),(f,s)
   print(pin.name,s,f.stem,*(int(statistics.median(x[i] for x in vs)) for i in (1,2,3)),*par[s],sep='\t')
