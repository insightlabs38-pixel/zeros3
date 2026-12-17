#!/usr/bin/env python3
"""Compare exact function bodies across two already pinned source files."""
import argparse
import hashlib
import json
from pathlib import Path

TARGETS=(
 "func (s *Store) carryLivePacksOnce(",
 "func (s *Store) stagePackWithin(",
 "func (s *Store) remoteOffload(",
 "func repackStore(",
 "func (s *Store) casReadH(",
 "func (s *Store) loadManifestBytesV(",
 "func (s *Store) manifestCreatedAt(",
 "func (c *packFDCache) put(",
 "func (h *packHandles) open(",
 "func (cfg syncClientConfig) signAndDoOnce(",
 "func (cfg syncClientConfig) signAndDoBody(",
)

def find(src, key):
 k=src.find(key)
 if k<0:return None
 if src.count(key)!=1: raise ValueError(key)
 z=src.index("\n}",k)+2
 return hashlib.sha256(src[k:z].encode()).hexdigest()

def main():
 p=argparse.ArgumentParser()
 p.add_argument("old",type=Path)
 p.add_argument("new",type=Path)
 arg=p.parse_args()
 old,new=(x.read_text() for x in (arg.old,arg.new))
 out=[]
 for k in TARGETS:
  a,b=find(old,k),find(new,k)
  if b is None: raise ValueError(k)
  out.append({"function":k,"prior_sha256":a,"current_sha256":b,"same":a==b})
 print(json.dumps(out,indent=2))

if __name__=="__main__":main()
