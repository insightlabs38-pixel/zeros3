import json,struct,sys
from pathlib import Path
p=Path(sys.argv[1]);f=p.open('rb');n=struct.unpack('<Q',f.read(8))[0];h=json.loads(f.read(n));tot={x:[0,0] for x in (256,512,4096,65536)};full=0
for k,v in h.items():
 if k=='__metadata__' or len(v['shape'])<2:continue
 assert v['dtype']=='BF16'
 rows,cols=v['shape'][-2:];n=rows*cols;length=n*2;full+=length
 ps=set((i*(n-1)//511)*2 for i in range(512)) if n>=512 else set()
 ps|=set((i*(rows-1)//47*cols+j*(cols-1)//47)*2 for i in range(48) for j in range(48)) if rows>=48 and cols>=48 else set()
 for b in tot:
  blocks={x//b for x in ps};tot[b][0]+=sum(min(b,length-x*b) for x in blocks);tot[b][1]+=len(blocks)
print('one model float tensor logical full',full,'sample gather byte, calls',tot)
