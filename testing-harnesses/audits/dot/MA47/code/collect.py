import csv,re,sys
from pathlib import Path
r=re.compile(r'^(Benchmark\S+)\s+(\d+)\s+(\S+) ns/op\s+(\S+) B/op\s+(\S+) allocs/op')
raw=Path(sys.argv[1]);w=csv.writer(sys.stdout)
w.writerow(['experiment','variant','run','benchmark','iterations','ns_per_op','B_per_op','allocs_per_op'])
for exp in ['screen','native','sort','sort-ablation','recheck','threep']:
 for f in sorted((raw/exp).rglob('*.log')):
  m=f.parent.name if f.parent.name!=exp else ''
  for line in f.read_text().splitlines():
   if g:=r.match(line):
    w.writerow([exp,m,f.stem,*g.groups()])
