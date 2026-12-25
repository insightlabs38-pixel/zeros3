import re,statistics,sys,pathlib
for p in sys.argv[1:]:
 d={}
 for l in open(p):
  m=re.search(r'profile=(\S+) arm=(\d) round=(\d+) clients=(\d+) unique=(\d+) cpu=(\S+) wall=(\S+) allocation=(\d+)',l)
  if not m:continue
  name,a,r,c,b,cpu,wall,alloc=m.groups()
  def ms(s):
   u=re.fullmatch(r'(\d+(?:\.\d+)?)(ns|µs|ms|s)',s);return float(u[1])*{'ns':1e-6,'µs':1e-3,'ms':1,'s':1000}[u[2]]
  d.setdefault((name,a),[]).append((int(b),ms(cpu),ms(wall),int(alloc)))
 print(pathlib.Path(p).name)
 for name in dict.fromkeys(n for n,a in d):
  print(name,*([tuple(round(statistics.median(c),4) for c in zip(*d[name,a])) for a in ['0','1']]))
