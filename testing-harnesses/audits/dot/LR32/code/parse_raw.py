from pathlib import Path
import csv,statistics,sys
raw=Path(sys.argv[1])
w=csv.writer(sys.stdout)
w.writerow(['experiment','variant','trial','benchmark','iterations','metric','value'])
for test in ['probe','spool','spool-control','native','capped']:
 for f in sorted((raw/test).rglob('*.log')):
  mode=f.parent.name if f.parent.name!=test else ''
  for line in f.read_text().splitlines():
   v=line.split()
   if v and v[0].startswith('Benchmark'):
    for i in range(2,len(v)-1,2):
     try:w.writerow([test,mode,f.stem,v[0],int(v[1]),v[i+1],float(v[i])])
     except ValueError:continue
