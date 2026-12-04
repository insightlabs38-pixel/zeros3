#!/usr/bin/env python3
import pathlib,re,statistics,csv,sys
p=pathlib.Path(sys.argv[1] if len(sys.argv)>1 else 'raw')
for prefix in ('prefix','native','paired','publish'):
 f=p/(prefix+'.tsv')
 with f.open('w') as out:
  rows=[]
  for log in sorted(p.glob(prefix+'*.log')):
   data={}
   for l in log.read_text().splitlines():
    m=re.match(r'^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(.*)',l)
    if not m:continue
    name=re.sub(r'-\d+$','',m[1])
    x=dict((unit,float(val)) for val,unit in re.findall(r'([\d.]+)\s+([\w/.-]+)',m[3]))
    data.setdefault(name,[]).append((float(m[2]),x.get('B/op',0),x.get('allocs/op',0),x.get('journal-B',0),x.get('v4-B',0)))
   for name,a in data.items():
    rows.append((log.stem,name,len(a),*[round(statistics.median(c),2) for c in zip(*a)]))
  wr=csv.writer(out,delimiter='\t',lineterminator='\n')
  wr.writerow(('arm','case','samples','median_ns','median_B','median_allocs','journal_bytes','v4_bytes'))
  wr.writerows(rows)
