from collections import OrderedDict, defaultdict
from pathlib import Path
import sys
rows=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
 if "LR549 row " not in line: continue
 a=dict(x.split("=",1) for x in line.split("LR549 row ")[1].split())
 rows[a['lane']].extend(x.split(":")[0] for x in a["trace"].split(",") if not x.endswith(":h"))
for lane,trace in sorted(rows.items()):
 for cap in (128,256,512,1024):
  for mode in ("lru","second"):
   resident=OrderedDict();ghost=OrderedDict();hits=0;inserts=0
   for x in trace:
    if x in resident:
     hits+=1;resident.move_to_end(x);continue
    if mode=="second" and x not in ghost:
     ghost[x]=None
     if len(ghost)>cap*2:ghost.popitem(last=False)
     continue
    ghost.pop(x,None)
    resident[x]=None;inserts+=1
    if len(resident)>cap:resident.popitem(last=False)
   print(lane,"entries",cap,mode,"baseline_misses",len(trace),"modeled_hits",hits,"entries_inserted",inserts)
