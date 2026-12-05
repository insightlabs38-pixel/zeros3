"""Pair logical native range traces, or actual CAS fetch accounting."""
from pathlib import Path
import sys,re,csv
def native(lines):
 for s in lines:
  m=re.search(r'LR29SEEK (\S+) (\S+) off=(\d+) n=(\d+) trace=\{(.*)\}',s)
  if m:
   yield ','.join(m.group(1,2,3,4)),dict((a,int(b)) for a,b in re.findall(r'(\w+):(\d+)',m[5]))
def ext4(lines):
 for s in lines:
  if ' MA41TRACE ' not in s:continue
  fields=dict(w.split('=',1) for w in s.split(' MA41TRACE ',1)[1].split())
  yield ','.join(fields.pop(k) for k in ('family','offset','n')), {k:int(v) for k,v in fields.items()}
mode,old,new=sys.argv[1:]
def read(p):
 lines=Path(p).read_text()
 assert re.search(r'^PASS$|^ok\s',lines,re.M),p
 matches=list((native if mode=='native' else ext4)(lines.splitlines()))
 assert matches and len(dict(matches))==len(matches),p
 return dict(matches)
a,b=map(read,(old,new))
assert a.keys()==b.keys()
cols=list(next(iter(a.values())))
w=csv.writer(sys.stdout)
w.writerow(['case',*[side+'_'+k for k in cols for side in ('stock','changed')]])
for key in a:
 if mode=='native':
  assert all(a[key][k]==b[key][k] for k in cols if k!='PlainBytes'),key
 w.writerow([key,*[x[key][k] for k in cols for x in (a,b)]])
