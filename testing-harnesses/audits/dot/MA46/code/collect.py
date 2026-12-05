from pathlib import Path
import csv,re,sys
p=Path(sys.argv[1]);w=csv.writer(sys.stdout)
w.writerow(['experiment','variant','trial','benchmark','iterations','ns_per_op','B_per_op','allocs_per_op'])
rx=re.compile(r'^(Benchmark\S+)\s+(\d+)\s+(\S+) ns/op\s+(\S+) B/op\s+(\S+) allocs/op')
for trial in ['screen','extended','native','verify']:
 for f in sorted((p/trial).glob('*/*.log')):
  for line in f.read_text().splitlines():
   if m:=rx.match(line):
    w.writerow([trial,f.parent.name,f.stem,*m.groups()])
