from pathlib import Path
import csv, re,statistics,sys
p=Path(sys.argv[1])
k=re.compile(r'^(Benchmark\S+?)-\d+\s+\d+\s+(\S+) ns/op.*?\s(\d+) B/op\s+(\d+) allocs/op',re.M)
d={v:[{case: list(map(float,row)) for case,*row in k.findall((p/f'{i}.{v}.log').read_text())} for i in range(1,4)] for v in ('stock','full')}
o=csv.writer(sys.stdout,lineterminator='\n')
o.writerow(['operation','metric','stock_median','full_median','median_paired_change_pct','pairs_improved'])
for c in sorted(d['stock'][0]):
 for j,metric in enumerate(('ns/op','B/op','allocs/op')):
  a=[x[c][j] for x in d['stock']];b=[x[c][j] for x in d['full']]
  q=[100*(y/x-1) for x,y in zip(a,b)]
  o.writerow([c,metric,statistics.median(a),statistics.median(b),round(statistics.median(q),4),sum(x<0 for x in q)])
