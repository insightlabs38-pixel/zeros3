from pathlib import Path
from bisect import bisect_right
import hashlib
import json
import statistics
import struct
root=Path(__file__).resolve().parent
pragma=bytes.fromhex("0aa16776657273696f6e02")
def var(data,o,hi):
 end=min(hi,o+10)
 out=0
 for i in range(o,end):
  x=data[i]
  out|=(x&127)<<(7*(i-o))
  if x<128:return out,i+1
 raise ValueError("CAR boundary not a terminating uvarint")
def scan(data):
 if data.startswith(pragma):
  p,n,ix=struct.unpack_from("<QQQ",data,27)
  assert 51<=p<=p+n<=len(data) and (ix==0 or p+n<=ix<=len(data))
  return p,p+n,ix
 return 0,len(data),0
rows=[]
for spec in (root/"manifest.txt").read_text().splitlines():
 sha,n,f=spec.split()
 raw=(root/"tmp"/f).read_bytes()
 assert len(raw)==int(n) and hashlib.sha1(b"blob "+n.encode()+b"\0"+raw).hexdigest()==sha
 begin,end,idx=scan(raw)
 h,o=var(raw,begin,end)
 o+=h
 starts=[]
 while o<end:
  starts.append(o)
  amount,next_=var(raw,o,end)
  assert amount and next_+amount<=end
  o=next_+amount
 assert o==end and starts
 probes=[starts[0]+i*(end-1-starts[0])//1000 for i in range(1001)]
 stats={}
 for step in (16,32,64,128,256):
  fences=starts[::step]
  old=[]
  new=[]
  for off in probes:
   i=bisect_right(starts,off)-1
   b=bisect_right(fences,off)-1
   new.append(i+1-step*b)
   old.append(i+1)
   assert 1<=new[-1]<=step
  stats[str(step)]=[8*len(fences),statistics.median(old),statistics.median(new),max(new)]
 rows.append(dict(name=f,sha=sha,bytes=len(raw),sections=len(starts),header=starts[0],payload_end=end,index_offset=idx,grid=stats))
print(json.dumps(rows,separators=(',',':')))
