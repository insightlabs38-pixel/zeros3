"""Collect passing native receipts for the exact race-tested fixture subset."""
from pathlib import Path
import sys
race,out,*ordinary=map(Path,sys.argv[1:])
def read(x):
    l=x.read_text().splitlines()
    if not l or l[-1]!="PASS":
        raise ValueError(x)
    return [s for s in l if "native\t" in s]
def key(l):
    return l.split("native\t",1)[1].split("\t",1)[0]
r=read(race)
names={key(s) for s in r}
answer=[s for f in ordinary for s in read(f) if key(s) in names]
if len(answer)!=len(r):
    raise ValueError((len(answer),len(r),names))
out.write_text("\n".join(answer+["PASS"])+"\n")
