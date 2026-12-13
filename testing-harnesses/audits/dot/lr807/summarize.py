import json,re,statistics,sys
from pathlib import Path
rows={}
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'LR807 n=' not in line: continue
 x=dict(re.findall(r'(\w+)=([\w-]+)',line))
 lane=(int(x['n']),int(x['q']))
 rows.setdefault(lane,{}).setdefault(int(x['pair']),{})[x['arm']]=x
out=[]
for (n,q),pairs in sorted(rows.items()):
 assert len(pairs)==7
 lanes={}
 for arm in ('binary','fence8','fence12'):
  ratios=[];base=[];memory=[];sig=set()
  for pair in pairs.values():
   a,b=pair[arm],pair['map']
   assert a['exact']==b['exact']
   sig.add(a['exact'])
   ratios.append(int(a['cpu'])/int(b['cpu']))
   base.append(int(b['cpu']))
   memory.append((int(a['alloc']),int(b['alloc'])))
  assert len(sig)==1
  lanes[arm] = {'cpu_median':round(statistics.median(ratios),4),'cpu_range':[round(min(ratios),4),round(max(ratios),4)],'wins':sum(x<1 for x in ratios),'alloc_bytes_candidate':statistics.median(a for a,b in memory),'alloc_bytes_stock':statistics.median(b for a,b in memory),'stock_cpu_ns':statistics.median(base)}
 out.append({'keys':n,'queries':q,'alternatives':lanes,'exact':sig.pop()})
assert len(out)==6
print(json.dumps(out,indent=2))
