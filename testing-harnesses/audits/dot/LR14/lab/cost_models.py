from pathlib import Path
from collections import defaultdict
import csv
import statistics
w=csv.writer(__import__('sys').stdout,lineterminator='\n',delimiter='\t')
w.writerow('family arm RTT_ms link_Mbps scenarios median_delta_ms worst_delta_ms faster_cases tie_cases'.split())
f=defaultdict(list)
for row in csv.DictReader(Path('holdout-waves.tsv').open(),delimiter='\t'):
 if row['changed']=='0':
  assert row['old_body']==row['new_body'] and row['old_waves']==row['new_waves']
  continue
 dw=int(row['new_waves'])-int(row['old_waves'])
 db=int(row['new_body'])-int(row['old_body'])
 f[row['family'],row['arm']].append((dw,db))
for (family,arm), cases in sorted(f.items()):
 for rtt in (0.5,1,5,25,75):
  for rate in (1,10,100,1000):
   ds=[dw*rtt+db*8/(rate*1000) for dw,db in cases]
   w.writerow([family,arm,rtt,rate,len(ds),round(statistics.median(ds),6),round(max(ds),6),sum(x<0 for x in ds),sum(x==0 for x in ds)])
