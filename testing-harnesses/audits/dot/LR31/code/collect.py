import csv,re,sys
from pathlib import Path
raw=Path(sys.argv[1])
w=csv.writer(sys.stdout)
w.writerow(['experiment','mode','trial','benchmark','iterations','ns_per_op','B_per_op','allocs_per_op'])
pattern=re.compile(r'^(Benchmark\S+)\s+(\d+)\s+(\S+) ns/op\s+(\S+) B/op\s+(\S+) allocs/op')
for experiment,glob in [('probe','bench/*.log'),('native','nativebench/*/*.log'),('pressure','pressure/*.log'),('cursor','cursor/*/*.log')]:
  for f in sorted(raw.glob(glob)):
    mode=f.parent.name if experiment in ('native','cursor') else ''
    for line in f.read_text().splitlines():
      m=pattern.match(line)
      if m: w.writerow([experiment,mode,f.stem,*m.groups()])
