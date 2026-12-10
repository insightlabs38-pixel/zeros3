import collections,re,statistics,sys
data=collections.defaultdict(dict)
for line in open(sys.argv[1]):
 m=re.search(r'MA1001 (fixture|parse)=(\S+) arm=(\d+) round=(\d+).* cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',line)
 if m:
  s,f,a,r,*nums=m.groups();data[s,f.split('/')[-1]][int(r),int(a)]=list(map(int,nums))
for (s,f),g in data.items():
 rounds=range(5 if s=='fixture' else 6)
 print(s,f)
 for a in [0,1,2,4,8,15,16]:
  if any((r,a) not in g or (r,0) not in g for r in rounds):continue
  print(f'  {a:2}',*(f'{statistics.median(g[r,a][i]/g[r,0][i] for r in rounds):.3f}' for i in range(4)), '|',*(statistics.median(g[r,a][i] for r in rounds) for i in range(4)))
