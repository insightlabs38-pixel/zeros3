#!/usr/bin/env python3
import argparse, hashlib, json,struct
from pathlib import Path
from bench89 import data,frames,PACK,RECORD
from recipes89 import deflate,encode,decode,uv

def main():
 p=argparse.ArgumentParser()
 p.add_argument("--input",type=Path,required=True)
 p.add_argument("--freeze",type=Path,required=True)
 p.add_argument("--source",type=Path,required=True)
 p.add_argument("--out",type=Path,required=True)
 a=p.parse_args()
 a.out.mkdir(parents=True,exist_ok=True)
 mode,mins=json.loads(a.freeze.read_text())["config"]
 print("family frames selected_frame_count native_baseline_bytes native_recipe_bytes vector_sha256")
 for n,dt in data(a.input,"hold",a.source):
  chunks=list(frames(dt))
  rows=bytearray(struct.pack("<I",len(chunks)));old=PACK+RECORD*len(chunks);new=old;use=0
  for b in chunks:
   bl=deflate(b)
   if len(b)<=len(bl):bl=b;base_type=0
   else:base_type=1
   recipe=encode(b,mode,mins);rzip=deflate(recipe)
   assert decode(recipe)==b
   # One carrier byte. Charge exact decoded recipe size as a varint if compressed.
   raw_cost=len(recipe)+1
   zip_cost=len(rzip)+1+len(uv(len(recipe)))
   if min(raw_cost,zip_cost)>=len(bl):
    rtype,rr,desc=0,b"",0;cost=len(bl)
   elif raw_cost<=zip_cost:
    rtype,rr,desc=1,recipe,len(recipe);cost=raw_cost;use+=1
   else:
    rtype,rr,desc=2,rzip,len(recipe);cost=zip_cost;use+=1
   old+=len(bl);new+=cost
   rows.extend(struct.pack("<IIBBII",len(b),len(bl),base_type,rtype,len(rr),desc))
   rows.extend(hashlib.sha256(b).digest());rows.extend(bl);rows.extend(rr)
  (a.out/f"{n}.bin").write_bytes(rows)
  print(n,len(chunks),use,old,new,hashlib.sha256(rows).hexdigest())
if __name__=="__main__":main()
