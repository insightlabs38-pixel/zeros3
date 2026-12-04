from pathlib import Path
from statistics import median
from collections import defaultdict
import csv,re,sys
s=Path(sys.argv[1]).read_text()
assert '\nPASS\n' in s
b=defaultdict(dict)
for line in s.splitlines():
 m=re.search(r'\bACCESS,(.*)$',line)
 if m:
  fam,n,a,r,fd,logical,phys,rd,reads,ns=m[1].split(',')
  b[fam,a][int(r)]=list(map(int,(n,fd,logical,phys,rd,reads,ns)))
w=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
w.writerow('family arm rows retained_fds logical_B allocated_B query_body_B page_reads median_query_ns paired_ns_delta_pct'.split())
for (fam,a),reps in sorted(b.items()):
 assert len(reps)==5
 old=b[fam,'native-memory' if a.endswith('memory') or a.endswith('view') else 'native-files']
 values=[reps[r] for r in sorted(reps)]
 ratio=median(100*(reps[r][-1]/old[r][-1]-1) for r in reps)
 w.writerow([fam,a,*[int(median(z)) for z in zip(*values)],round(ratio,2)])
