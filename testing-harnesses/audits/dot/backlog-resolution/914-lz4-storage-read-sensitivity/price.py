#!/usr/bin/env python3
"""Sensitivity from exact native unit 909 receipts. Prices are illustrative, not provider quotes."""
import collections, csv, re, statistics
from pathlib import Path
p=Path(__file__).resolve().parent
data=collections.defaultdict(list);packs={}
for line in (p/'run909-receipt.txt').read_text().splitlines():
 m=re.search(r'archive909 family=(\w+) mode=(\d+) records=\d+ compressed=\d+ packbytes=(\d+)',line)
 if m:packs[m[1],int(m[2])]=int(m[3])
 m=re.search(r'range909 family=(\w+) version=(\d+) range=(\d+) rep=(\d+) mode=(\d+) request=(\d+) stored=(\d+) readats=(\d+) winbytes=(\d+) alloc=(\d+) cpu=([\d.]+)(ms|µs|s)',line)
 if m:
  f,v,r,i,mo,req,b,c,w,a,t,u=m.groups()
  data[f,int(r),int(mo),int(v),int(i)]=(int(b),float(t)*{'ms':.001,'µs':1e-6,'s':1}[u])
# Each observation retains paired version/repetition. For full queries price full canonical replay; otherwise exact indexed range.
profiles=['4KiB middle','64KiB boundary','4KiB tail','full']
with (p/'paired-cost.tsv').open('w') as f:
 out=csv.writer(f,delimiter='\t');out.writerow(('family','range','storage_saved_bytes','median_extra_cpu_s','median_extra_stored_read_bytes','cpu_positive_pairs','read_positive_pairs'))
 delta={}
 for fam in ('go','elf'):
  saved=packs[fam,0]-packs[fam,1]
  for r in range(4):
   mode=0 if r==3 else 1
   d=[(data[fam,r,mode,v,i][0]-data[fam,r,2,v,i][0],data[fam,r,mode,v,i][1]-data[fam,r,2,v,i][1]) for v in range(3) for i in range(2)]
   b=statistics.median(x[0] for x in d);cpu=statistics.median(x[1] for x in d)
   delta[fam,r]=(saved,cpu,b)
   out.writerow((fam,profiles[r],saved,cpu,b,sum(x[1]>0 for x in d),sum(x[0]>0 for x in d)))
with (p/'sensitivity.tsv').open('w') as f:
 out=csv.writer(f,delimiter='\t');out.writerow(('family','range','illustrative_storage_dollars_per_GB_month','illustrative_cpu_dollars_per_core_hour','illustrative_extra_read_dollars_per_GB','monthly_savings','extra_read_cost','break_even_queries_per_three_version_family_month'))
 for (fam,r),(saved,cpu,b) in delta.items():
  for storage in (.01,.025,.1):
   for compute in (.025,.075,.15):
    for read in (0,.01,.1):
     savings=saved/1e9*storage;extra=cpu/3600*compute+b/1e9*read
     out.writerow((fam,profiles[r],storage,compute,read,f'{savings:.12g}',f'{extra:.12g}',f'{savings/extra:.6g}' if extra>0 else 'no crossover under this linear model'))
