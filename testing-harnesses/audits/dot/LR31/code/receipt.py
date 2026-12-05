import csv,re,statistics,sys
from pathlib import Path
files=sorted(Path(sys.argv[1]).glob('*.log'))
r=re.compile(r'^(Benchmark\S+)\s+\d+\s+(\S+) ns/op\s+(\S+) B/op\s+(\S+) allocs/op')
rows={}
for f in files:
    for line in f.read_text().splitlines():
        m=r.match(line)
        if m:
            k,ns,bs,al=m.groups()
            rows.setdefault(k,[]).append((float(ns),int(bs),int(al)))
w=csv.writer(sys.stdout)
w.writerow(['benchmark','samples','median_ns','median_B','median_allocs','min_ns','max_ns'])
for k,values in rows.items():
    a,b,c=zip(*values)
    w.writerow([k,len(a),statistics.median(a),statistics.median(b),statistics.median(c),min(a),max(a)])
