#!/usr/bin/env python3
"""Post-holdout stronger reference check; never change the chosen recipe."""
from pathlib import Path
import argparse,subprocess,json
from bench89 import data,frames,PACK,RECORD
from recipes89 import deflate,encode,decode,uv

def drive(b,tool,level):
 if tool=="zstd":
  enc=["zstd","-q",f"-{level}","--no-check","-c"];dec=["zstd","-q","-d","-c"]
 else:
  enc=["xz",f"-{level}","--check=none","-c"];dec=["xz","-d","-c"]
 z=subprocess.run(enc,input=b,capture_output=True,check=True).stdout
 assert subprocess.run(dec,input=z,capture_output=True,check=True).stdout==b
 return len(z)

def main():
 a=argparse.ArgumentParser()
 a.add_argument("--input",type=Path,required=True);a.add_argument("--freeze",type=Path,required=True)
 a.add_argument("--source",type=Path,required=True)
 a=a.parse_args()
 mode,k=json.loads(a.freeze.read_text())["config"]
 print("family n best_extra_reference_bytes native_recipe_or_strong_bytes both_outer_codec_recipe_bytes")
 for name,b in data(a.input,"hold",a.source):
  if name.startswith("control"):continue
  f=list(frames(b));over=PACK+RECORD*len(f)
  ref=0; alt=0; two=0
  for chunk in f:
   recipe=encode(chunk,mode,k)
   assert decode(recipe)==chunk
   base=min(len(chunk),len(deflate(chunk)),drive(chunk,"zstd",6),drive(chunk,"zstd",19),drive(chunk,"xz",6))
   native=min(len(recipe)+1,len(deflate(recipe))+1+len(uv(len(recipe))))
   strongest=min(native,drive(recipe,"zstd",19)+1+len(uv(len(recipe))),drive(recipe,"xz",6)+1+len(uv(len(recipe))))
   ref+=base;alt+=min(base,native);two+=min(base,strongest)
  print(name,len(f),over+ref,over+alt,over+two)
if __name__=="__main__": main()
