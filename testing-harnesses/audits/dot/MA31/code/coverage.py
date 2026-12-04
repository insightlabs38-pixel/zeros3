#!/usr/bin/env python3
"""Reconcile reviewed declaration contents across exact Git pins."""
import csv,subprocess,sys,tempfile
from pathlib import Path
repo,ledger,current,tool=sys.argv[1:]
repo,tool=map(Path,(repo,tool))
tool=tool.resolve()
def inventory(source):
 data=subprocess.check_output([str(tool),str(source)],text=True)
 return [ (int(x['start']),int(x['end']),x['symbol'],x['sha256'])
         for x in csv.DictReader(data.splitlines(),delimiter='\t') ]
current_feature={r[2]:r for r in inventory(current)}
latest={}
for x in csv.DictReader(open(ledger),delimiter='\t'):
 if x['status'] in ('REVIEWED','RECHECKED','REVIEWED_NO_FINDING') and x['path']=='zeros3.go' and x['unit'].lstrip('MA').isdecimal():
  latest[x['unit']]=x
cols=('unit','old_pin','old_start','old_end','new_start','new_end','declaration','old_sha256','new_sha256','status','reason')
wr=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
wr.writerow(cols)
reviewed_symbols=set()
with tempfile.TemporaryDirectory(prefix='reconcile-',dir='variants') as d:
 pins={}
 for u,x in sorted(latest.items(),key=lambda q:int(q[0][2:])):
  sha=x['source_sha']
  if sha not in pins:
   p=Path(d)/f'{sha}.go'
   p.write_bytes(subprocess.check_output(['git','-C',str(repo),'show',f'{sha}:zeros3.go']))
   pins[sha]=inventory(p)
  s,t=map(int,(x['start_line'],x['end_line']))
  for a,b,name,digest in pins[sha]:
   if not (s<=a<=b<=t) or name in reviewed_symbols: continue
   reviewed_symbols.add(name)
   row=current_feature.get(name)
   if row and digest==row[3]: continue
   reason='changed declaration body; not line drift' if row else 'old declaration symbol absent at new pin; inspect migration before classifying'
   wr.writerow((u,sha,a,b,*(row[:2] if row else (0,0)),name,digest,row[3] if row else '', 'STALE',reason))
