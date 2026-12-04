import csv,re,sys,statistics
from collections import defaultdict
data=defaultdict(list)
for file in sys.argv[1:]:
 t=open(file).read()
 assert '\nPASS\n' in t,file
 for s in t.splitlines():
  if not s.startswith('BenchmarkLR14'):continue
  key,_,ns,_,space,_,alloc,*_=s.split()
  item=re.sub(r'-\d+$','',key).split('/')
  if item[0]=='BenchmarkLR14WarmGzip':item.append('gzip-reused')
  data[int(item[1]),item[2]].append((float(ns),float(space),float(alloc)))
out=csv.writer(sys.stdout,lineterminator='\n',delimiter='\t')
out.writerow('edit_count arm repetitions median_ns median_B median_alloc minimum_ns maximum_ns'.split())
for (count,mode),v in sorted(data.items()):
 assert len(v)==5
 out.writerow([count,mode,len(v),*(round(statistics.median(col),2) for col in zip(*v)),min(row[0] for row in v),max(row[0] for row in v)])
