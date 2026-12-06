#!/usr/bin/env python3
"""Holdout extent sensitivity, no parameter refitting."""
import argparse,json,zlib
from pathlib import Path
from bench89 import PACK,RECORD,data,zbyte
from recipes89 import encode,decode,deflate,uv

def main():
 q=argparse.ArgumentParser();q.add_argument("--input",type=Path,required=True);q.add_argument("--source",type=Path,required=True);q.add_argument("--freeze",type=Path,required=True);a=q.parse_args()
 mode,k=json.loads(a.freeze.read_text())["config"]
 print("family extent frames native_base native_recipe strong_base strong_recipe")
 for name,b in data(a.input,"hold",a.source):
  if name.startswith("control"):continue
  for width in (4096,16384,65536):
   rec=[b[i:i+width] for i in range(0,len(b),width)]
   physical=PACK+RECORD*len(rec)
   native,recn,strong,recs=([physical]*4)
   for raw in rec:
    p=encode(raw,mode,k)
    z=deflate(p)
    assert decode(zlib.decompress(z,-15))==raw
    n=min(len(raw),len(deflate(raw)))
    s=min(n,zbyte(raw))
    cand=min(len(p)+1,len(z)+1+len(uv(len(p))))
    cands=min(cand,zbyte(p)+1+len(uv(len(p))))
    native+=n;recn+=min(n,cand);strong+=s;recs+=min(s,cands)
   print(name,width,len(rec),native,recn,strong,recs)
if __name__=="__main__":main()
