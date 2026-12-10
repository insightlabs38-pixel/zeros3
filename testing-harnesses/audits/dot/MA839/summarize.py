from pathlib import Path
from statistics import median
import re

raw=Path(__file__).parent/'raw'
for f in ("git-ofs","libarchive-ofs","git-ref","libarchive-ref","sha1-ofs","sha1-ref","sha256-ofs","sha256-ref"):
 tiny=f.startswith("sha")
 count=13 if tiny else 7
 vals={}
 ids=set()
 for r in range(count):
  for arm in ("base","ref"):
   text=(raw/f"{f}-{r}-{arm}.log").read_text()
   assert "\nPASS\n" in text
   head=r"MA839 TINY fixture=(\S+) ids=([a-f0-9]+) " if tiny else r"MA839 fixture=(\S+) rep=([a-f0-9]+) descs=\d+ "
   n,ident,*cols=re.search(head+r"cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)",text).groups()
   assert n==f
   ids.add(ident)
   vals[r,arm]=list(map(int,cols))
 assert len(ids)==1
 print(f,next(iter(ids)),count)
 for i,col in enumerate(("CPU us","wall us","allocated B","mallocs")):
  base=[vals[r,"base"][i] for r in range(count)]
  patch=[vals[r,"ref"][i] for r in range(count)]
  print(f"  {col:12} {median(base):12} {median(patch):12} {median(b/a for a,b in zip(base,patch)):.3f} {sum(b<a for a,b in zip(base,patch))}/{count}")
