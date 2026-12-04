from pathlib import Path
from statistics import median
from collections import defaultdict
import csv,sys
kind=sys.argv[1]
allrows=defaultdict(list)
if kind=='authority':
 for p in Path('logs').glob('*.authority'):
  arm=p.name.split('.')[0]
  lines=p.read_text().splitlines()
  assert 'PASS' in lines,p
  for s in lines:
   if 'AUTH,' not in s:continue
   rep,wire,cdc,ns,alloc,malloc=map(int,s.split('AUTH,')[-1].split(','))
   allrows[arm].append((wire,cdc,ns,alloc,malloc))
 assert set(allrows)=={'native-stock','native-authexp'} and set(map(len,allrows.values()))=={15}
 assert len({row[:2] for rows in allrows.values() for row in rows})==1
elif kind=='resident':
 for p in Path('logs').glob('*-second-exact.log'):
  arm=p.name.split('-')[0]; text=p.read_text()
  assert 'PASS' in text,p
  for s in text.splitlines():
   if 'LIVE,' not in s:continue
   size,heap=map(int,s.split('LIVE,')[-1].split(','))
   allrows[arm].append((size,heap))
else: raise ValueError(kind)
o=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
if kind=='authority':
 o.writerow('arm cells authority_bytes cdc_bytes median_ns median_client_and_servers_alloc median_total_allocations'.split())
 for arm,rows in sorted(allrows.items()):
  o.writerow([arm,len(rows),*(int(median(col)) for col in zip(*rows))])
else:
 o.writerow('arm rows measured_live_heap_B'.split())
 for arm,rows in sorted(allrows.items()):
  for row in rows:o.writerow((arm,*row))
