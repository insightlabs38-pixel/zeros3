from pathlib import Path
import re,statistics,csv,sys
suffix=sys.argv[1]; ref=sys.argv[2]; arm=sys.argv[3]
r={}
for p in Path('raw').glob('*.'+suffix):
 name,rep,_=p.name.split('.')
 if name not in (ref,arm):continue
 st=p.read_text()
 assert '\nPASS\n' in st,p
 for l in st.splitlines():
  if not l.startswith('BenchmarkMA25'):continue
  bench,_,ns,_,space,_,alloc,*_=l.split()
  b=re.sub(r'-\d+$','',bench)
  r[name,b,int(rep)]=tuple(map(float,(ns,space,alloc)))
o=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
o.writerow('bench pairs time_delta_pct allocation_B_delta_pct alloc_count_delta_pct'.split())
for b in sorted({x[1] for x in r}):
 rows=[(r[ref,b,j],r[arm,b,j]) for j in range(1,6)]
 out=[]
 for k in range(3):
  v=[100*(y[k]/x[k]-1) for x,y in rows if x[k]!=0]
  out.append(round(statistics.median(v),2) if v else 'NA')
 o.writerow([b,5,*out])
