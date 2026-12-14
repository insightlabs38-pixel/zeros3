#!/usr/bin/env python3
from pathlib import Path
import argparse
import collections
import hashlib
import json
import struct

PAGE=4096
def round_page(n):
 return (n+PAGE-1)//PAGE*PAGE
def pages(offset,length):
 if length<=0:
  raise ValueError("empty frame")
 return range(offset//PAGE,(offset+length-1)//PAGE+1)
def index(buf):
 if buf[:8]!=b"Z3CTY001":
  raise ValueError("fixture magic")
 n=struct.unpack_from("<I",buf,8)[0]
 head=16+41*n
 next_at=head
 last=""
 rows={}
 for i in range(n):
  row=12+i*41
  key=chr(buf[row])+bytes(buf[row+1:row+33]).hex()
  at,l=struct.unpack_from("<II",buf,row+33)
  if key<=last or at!=next_at or l<45 or at+l>len(buf):
   raise ValueError("fixture order, size, or extent changed")
  last=key;next_at=at+l;rows[key]=(at,l)
 if next_at!=len(buf):
  raise ValueError("uncovered fixture bytes")
 return head,rows
def replay(data,trace):
 head,rows=index(data)
 aligned={}
 off=head
 for k,(_,n) in rows.items():
  if (n>PAGE and off%PAGE!=0) or (n<=PAGE and off%PAGE+n>PAGE):
   off=round_page(off)
  aligned[k]=(off,n);off+=n
 schemes={"loose":{k:(0,n) for k,(_,n) in rows.items()},"exact":rows,"aligned":aligned}
 result={"fixture_sha256":hashlib.sha256(data).hexdigest(),"index_bytes":head,
         "measured_inputs":len(rows),"allocated_estimate":{"loose":sum(round_page(n)for _,n in rows.values()),
         "exact":round_page(len(data)),"aligned":round_page(off)},"trace_passes":[]}
 for block in trace:
  gets=[(kind+k)for op,kind,k,*_ in block["events"] if op=="get"]
  seen=collections.Counter()
  row={"scope":block["scope"],"gets":len(gets),"covered":sum(k in rows for k in gets),"raw_frame_bytes":sum(rows[k][1]for k in gets if k in rows),"layout":{}}
  for mode,m in schemes.items():
   distinct=set();repeated=0
   for k in gets:
    if k in m:
     p=pages(*m[k]);repeated+=len(p)
     distinct.update((k if mode=="loose" else "pack",i)for i in p)
   assert repeated>=len(distinct)
   row["layout"][mode]={"touches":repeated,"distinct":len(distinct)}
  result["trace_passes"].append(row)
 return result
if __name__=="__main__":
 p=argparse.ArgumentParser();p.add_argument("f",type=Path);p.add_argument("trace",type=Path);a=p.parse_args()
 assert list(pages(4090,32))==[0,1]
 assert list(pages(4096,4096))==[1]
 print(json.dumps(replay(a.f.read_bytes(),json.loads(a.trace.read_text())),indent=2))
