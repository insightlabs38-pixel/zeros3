from pathlib import Path
from statistics import median
from collections import defaultdict
import csv,re,sys
data=defaultdict(list)
suffix=sys.argv[1] if len(sys.argv)>1 else 'bench'
for p in Path('raw').glob('*.'+suffix):
 s=p.read_text()
 assert '\nPASS\n' in s,p
 tag=p.name.split('.')[0]
 for line in s.splitlines():
  if not line.startswith('BenchmarkMA25'):continue
  key,_,ns,_,mem,_,a,*_=line.split()
  key=re.sub(r'-\d+$','',key)
  data[tag,key].append((float(ns),float(mem),float(a)))
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow('tag benchmark repeats median_ns median_B median_alloc ns_delta_pct bytes_delta_pct alloc_count_delta_pct'.split())
for (tag,key),values in sorted(data.items()):
 ref='native-window' if suffix=='slow' else 'native-stock' if tag.startswith('native-') else 'stock'
 ref_vals=data[ref,key]
 if len(values)!=5 or len(ref_vals)!=5:continue
 v=list(map(median,zip(*values)))
 b=list(map(median,zip(*ref_vals)))
 out.writerow([tag,key,len(values),*v,*[round(100*(x/y-1),2) if y else 'NA' for x,y in zip(v,b)]])
