from pathlib import Path
from statistics import median
from collections import defaultdict
import csv,re,sys
s=Path(sys.argv[1]).read_text()
assert '\nPASS\n' in s
rows=[]
for line in s.splitlines():
 k=re.search(r'\bGEOMETRY,(.*)$',line)
 if k:rows.append(k[1].split(','))
assert len(rows)==18
out=csv.writer(sys.stdout,lineterminator='\n',delimiter='\t')
out.writerow('family seeds native_pages_min native_pages_max logical_paid_delta_median_pct physical_4k_best_saving_pct physical_4k_median_saving_pct physical_4k_worst_saving_pct physical_16k_median_saving_pct'.split())
f=defaultdict(list)
for a,*nums in rows:
 f[a].append(list(map(int,nums)))
for a,x in sorted(f.items()):
 d4=[100*(1-pack/whole) for _,_,_,_,_,whole,pack,_,_ in x]
 d16=[100*(1-pack/whole) for _,_,_,_,_,_,_,whole,pack in x]
 log=[100*(pack/whole-1) for _,_,_,whole,pack,_,_,_,_ in x]
 out.writerow([a,len(x),min(z[2] for z in x),max(z[2] for z in x),round(median(log),3),round(max(d4),3),round(median(d4),3),round(min(d4),3),round(median(d16),3)])
