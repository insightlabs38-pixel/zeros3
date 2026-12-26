"""Conditional cohort economics from actual 1641 measured native physical arms.
Dimensionless sensitivity, not cloud prices or actual remote wire / CPU time.
"""
import re,sys,collections
from pathlib import Path
arm={}
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'native_files=' in l:
  d=dict(re.findall(r'(\w+)=([^\s]+)',l))
  arm[d['arm']]={k:int(d[k]) for k in ('initial_alloc','settled_alloc','maintenance_ns','ingest_ns')}
for family,count in [('alpine',2),('alpine',5),('source-tar',2),('source-tar',3)]:
 stem=f'{family}-{count}';raw=arm[stem+'-raw'];new=arm[stem+'-ref']
 saved=raw['settled_alloc']-new['settled_alloc'];delta=(new['maintenance_ns']+new['ingest_ns']-raw['maintenance_ns']-raw['ingest_ns'])/1e9
 gib=saved/(1<<30);extra=max(0,new['initial_alloc']-raw['initial_alloc'])
 print('family',stem,'saved_bytes',saved,'extra_transient_bytes',extra,'compute_wall_delta_s',round(delta,6),'break_even_storage_gib_month_per_wall_second',round(gib/delta,6))
 for months in [0.25,1,3,12]:
  for cost_ratio in [.0001,.001,.01]:
   # unit: cost of one GiB-month. Ratio is wall-second cost / GiB-month cost.
   available=gib*months-cost_ratio*delta
   if available<=0: maxreads=[0]*3
   else:maxreads=[int(available/(cost_ratio*overhead)) for overhead in [.002,.02,.2]]
   print('scenario',months,cost_ratio,'net_before_reads',round(available,7),'max_extra_reads_at_wall_2_20_200ms',*maxreads)
 if stem+'-mixed' in arm:
  m=arm[stem+'-mixed']; print('mixed','settled_alloc',m['settled_alloc'],'extra_vs_all_recipe',m['settled_alloc']-new['settled_alloc'],'transient_vs_raw',m['initial_alloc']-raw['initial_alloc'])
