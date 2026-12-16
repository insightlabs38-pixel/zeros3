"""File evidence for relocated byte sequences, not a native matcher."""
from pathlib import Path
import json,sys
d=Path(sys.argv[1])
for ext in ('vortex','parquet'):
 a=(d/f'base.{ext}').read_bytes()
 for v in ('update-single','update-scattered','append-tail'):
  b=(d/f'{v}.{ext}').read_bytes()
  for k in (1024,4096,16384):
   stable=moved=0
   spans=[]
   for old in range(0,len(a)-k+1,k):
    piece=a[old:old+k]
    new=old if b[old:old+k]==piece else b.find(piece)
    if new<0:continue
    if new==old:stable+=k
    else:moved+=k
    spans.append((new,new+k))
   covered=0;end=0
   for i,j in sorted(spans):
    covered+=max(0,j-max(i,end));end=max(end,j)
   assert 0<=covered<=stable+moved<=len(a)
   print(json.dumps(dict(format=ext,variant=v,window=k,base=len(a),current=len(b),
             same_offset=stable,moved=moved,found_union=covered)))
