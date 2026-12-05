from pathlib import Path
import csv,re,sys
r=re.compile(r'^(Benchmark\S+)\s+(\d+)\s+(\S+) ns/op\s+(\S+) B/op\s+(\S+) allocs/op')
root=Path(sys.argv[1]);w=csv.writer(sys.stdout)
w.writerow(['experiment','variant','run','benchmark','iterations','ns_per_op','B_per_op','allocs_per_op'])
for case in ('screen','cursor','digest','near','hint','hint-control'):
 for p in sorted((root/case).glob('*/*.log')):
  for line in p.read_text().splitlines():
   if m:=r.match(line):
    w.writerow([case,p.parent.name,p.stem,*m.groups()])
