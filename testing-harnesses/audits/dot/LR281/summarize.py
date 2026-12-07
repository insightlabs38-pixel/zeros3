#!/usr/bin/env python3
from pathlib import Path
import sys, statistics
rows={}; cpu={}
for f in sorted(Path(sys.argv[1]).glob('pin-*.log')):
 pin=f.stem.split('-')[-1]
 for line in f.read_text().splitlines():
  if ' LR281 ' not in line: continue
  d=dict(x.split('=',1) for x in line.split(' LR281 ',1)[1].split())
  fam=d['family']; rows.setdefault(fam,[])
  if 'digest' in d: rows[fam].append(d)
  else: cpu.setdefault((fam,pin,int(d['kind'])),[]).append(float(d['cpuNS']))
print('family\toriginalBytes\tcompactBytes\tnativePostings\tuniqueHashes\texactCompared\tCPU\tbaseNS\tcompactNS\taliasNS\tdigest')
for fam, gs in rows.items():
 assert len(gs)==2 and gs[0]==gs[1], (fam,gs)
 g=gs[0]
 for pin in sorted({k[1] for k in cpu if k[0]==fam}):
  a=[cpu[fam,pin,i] for i in range(3)]
  assert all(len(q)==6 for q in a)
  print(fam,g['oldPlaneB'],g['compactPlaneB'],g['nativeN'],g['hashGroups'],g['exact'],pin,*(round(statistics.median(q),3) for q in a),g['digest'],sep='\t')
assert len(rows)==4
