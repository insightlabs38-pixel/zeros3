import collections,math,random,statistics,sys,pathlib
w=pathlib.Path(sys.argv[1])
def pair(path,mark,keys,measure,arm='arm'):
 d=collections.defaultdict(dict)
 for line in path.read_text().splitlines():
  tok=mark+' '
  if tok not in line:continue
  txt=line.split(tok,1)[1]
  # selected logs have no multiword fields in relevant rows
  v=dict(x.split('=',1)for x in txt.split() if '=' in x)
  if not all(k in v for k in keys+[measure,arm]):continue
  d[tuple(v[k]for k in keys)][int(v[arm])]=int(v[measure])
 return {k:math.log(v[1]/max(1,v[0]))for k,v in d.items()if len(v)==2 and v[0]>0 and v[1]>0}
def aggregate(name,d,cellkeys):
 cells=collections.defaultdict(list)
 for k,v in d.items():cells[k[:cellkeys]].append(v)
 print(name,'cells',len(cells),'pairs',len(d))
 for k,v in sorted(cells.items()):
  print(' cell',*k,'n',len(v),'median',round(math.exp(statistics.median(v)),3),'wins',sum(x<0 for x in v))
 # Hierarchical bootstrap only as sensitivity within sampled family/cell distribution.
 rng=random.Random(20261225);allv=list(cells.values());stats=[]
 for _ in range(6000):
  z=[rng.choice(allv) for _ in allv]
  stats.append(statistics.median(statistics.median(rng.choices(v,k=len(v)))for v in z))
 stats.sort()
 overall=statistics.median(statistics.median(v)for v in allv)
 print(' group-median',round(math.exp(overall),3),'bootstrap-sensitivity',round(math.exp(stats[150]),3),round(math.exp(stats[5849]),3))
 return d
base=w/'clrowners1182-native'
aggregate('1182 same-binary exact owner comparison control (stock/stock source)',pair(base/'stock-panel.txt','owners1182',['file','mode','rot'],'cpu_ns'),2)
aggregate('1182 actual candidate direct phase',pair(base/'candidate-panel.txt','owners1182',['file','mode','rot'],'cpu_ns'),2)
base=w/'projadapt1196-native'
d=pair(base/'panel.txt','adapt1196',['rows','delay_ms','rot'],'wall_ns')
aggregate('1196 actual signed local no injected delay',{k:v for k,v in d.items()if k[1]=='0'},1)
aggregate('1196 actual signed local 16ms injected delay',{k:v for k,v in d.items()if k[1]=='16'},1)
