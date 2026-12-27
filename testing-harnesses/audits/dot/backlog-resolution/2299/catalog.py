import sys,json,hashlib
from pathlib import Path
# Frozen same exact parser reference. Import only definitions, no repeated measurements.
ns={}
source=Path(sys.argv[1]).read_text()
exec(source[:source.index('for p in sorted(Path(sys.argv[1])')],ns)
out=[]
for name in sys.argv[2:]:
 p=Path(name)
 fields,ratios,blocks,rawfiles,headers,fs=ns['parse'](p)
 for fn,b in rawfiles.items():
  ranges=[]
  for (lev,i),(file,start,end,stop,hd) in headers.items():
   if file!=fn:continue
   for f,field in enumerate(fields):
    chunk=blocks[(lev,i,f)]['raw'];off=end+f*len(chunk)
    assert b[off:off+len(chunk)]==chunk
    ranges.append({'level':lev,'box':i,'field':field,'offset':off,'length':len(chunk),'sha':hashlib.sha256(chunk).hexdigest()})
  out.append({'archive':p.name,'archive_sha':hashlib.sha256(p.read_bytes()).hexdigest(),'member':fn,'bytes':len(b),'sha':hashlib.sha256(b).hexdigest(),'ranges':sorted(ranges,key=lambda r:r['offset'])})
print(json.dumps(out,sort_keys=True))
